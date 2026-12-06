package main

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os/exec"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// A tile session is shared by every viewer of the same device. It survives a
// page refresh (30 s idle grace) and keeps the latest GOP cached, so a new
// WebSocket receives a keyframe immediately instead of waiting for the encoder.
type outMsg struct {
	mt int
	b  []byte
}

type tileSub struct {
	ws     *websocket.Conn
	mu     sync.Mutex
	closed bool
	out    chan outMsg
	done   chan struct{}
}

func newTileSub(ws *websocket.Conn) *tileSub {
	s := &tileSub{
		ws:   ws,
		out:  make(chan outMsg, 32),
		done: make(chan struct{}),
	}
	go s.writer()
	return s
}

func (s *tileSub) writer() {
	for {
		select {
		case <-s.done:
			return
		case m := <-s.out:
			if !s.write(m) {
				return
			}
		}
	}
}

// write runs only on the writer goroutine, so it needs no lock; Close is safe
// to call concurrently with it.
func (s *tileSub) write(m outMsg) bool {
	_ = s.ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if err := s.ws.WriteMessage(m.mt, m.b); err != nil {
		s.close()
		return false
	}
	return true
}

// enqueue never blocks or takes a lock: a viewer that cannot keep up loses
// frames (the next keyframe repairs it) rather than stalling the pump for
// everybody else.
func (s *tileSub) enqueue(mt int, b []byte) {
	select {
	case <-s.done:
		return
	default:
	}
	select {
	case s.out <- outMsg{mt, b}:
	default:
	}
}

func (s *tileSub) sendBinary(b []byte) { s.enqueue(websocket.BinaryMessage, b) }
func (s *tileSub) sendText(b []byte)   { s.enqueue(websocket.TextMessage, b) }

func (s *tileSub) close() {
	s.mu.Lock()
	if !s.closed {
		s.closed = true
		close(s.done)
		_ = s.ws.Close()
	}
	s.mu.Unlock()
}

type tileSession struct {
	key, dev string
	once     sync.Once
	err      error

	mu      sync.Mutex
	subs    map[*tileSub]bool
	cache   []byte // SPS/PPS + latest IDR + following NALs
	sps     []byte
	pps     []byte
	closed  bool
	stopAt  *time.Timer
	ctrlMu  sync.Mutex
	video   net.Conn
	control net.Conn
	cmd     *exec.Cmd
	exited  chan error
	port    int
	stop    chan struct{}
}

var (
	tileMu       sync.Mutex
	tileSessions = map[string]*tileSession{}
)

func getTileSession(key, dev string) (*tileSession, error) {
	tileMu.Lock()
	ts := tileSessions[key]
	if ts == nil {
		ts = &tileSession{key: key, dev: dev, subs: map[*tileSub]bool{}, stop: make(chan struct{})}
		tileSessions[key] = ts
	}
	tileMu.Unlock()
	ts.once.Do(func() { ts.err = ts.start() })
	if ts.err != nil {
		tileMu.Lock()
		if tileSessions[key] == ts {
			delete(tileSessions, key)
		}
		tileMu.Unlock()
		return nil, ts.err
	}
	return ts, nil
}

func (ts *tileSession) start() error {
	s, err := startSession(ts.key, ts.dev, true)
	if err != nil {
		return err
	}
	ts.video = s.video
	ts.control = s.control
	ts.cmd = s.cmd
	ts.exited = s.exited
	ts.port = s.port
	go ts.videoPump()
	go ts.heartbeat()
	if ts.exited != nil {
		// The adb/scrcpy shell can die at any time (USB glitch, adb restart,
		// device reboot). Tear the session down eagerly so every viewer gets a
		// close event and reconnects instead of showing the last frame forever.
		go func() {
			<-ts.exited
			ts.shutdown()
		}()
	}
	return nil
}

// heartbeat keeps every subscriber's TCP path verified (browsers answer pings
// automatically) and gives the client an application-level sign of life. A
// device with a static screen legitimately sends no video for minutes, so the
// client cannot use "no frames" alone to detect a dead connection.
func (ts *tileSession) heartbeat() {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	hb := []byte(`{"hb":1}`)
	for {
		select {
		case <-ts.stop:
			return
		case <-t.C:
			ts.mu.Lock()
			subs := make([]*tileSub, 0, len(ts.subs))
			for sub := range ts.subs {
				subs = append(subs, sub)
			}
			ts.mu.Unlock()
			for _, sub := range subs {
				// Ping in the background: a viewer whose TCP buffer is full
				// would otherwise delay heartbeats for everyone else.
				go sub.ws.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second))
				sub.sendText(hb)
			}
		}
	}
}

func (ts *tileSession) addSub(ws *websocket.Conn) *tileSub {
	sub := newTileSub(ws)
	ts.mu.Lock()
	if ts.closed {
		ts.mu.Unlock()
		return nil
	}
	ts.subs[sub] = true
	if ts.stopAt != nil {
		ts.stopAt.Stop()
		ts.stopAt = nil
	}
	cache := append([]byte(nil), ts.cache...)
	ts.mu.Unlock()
	// Never write under ts.mu: a slow new viewer must not block the pump.
	if len(cache) > 0 {
		sub.sendBinary(cache)
	}
	return sub
}

func (ts *tileSession) removeSub(sub *tileSub) {
	sub.close() // stop its writer goroutine
	ts.mu.Lock()
	delete(ts.subs, sub)
	if len(ts.subs) == 0 && !ts.closed {
		ts.stopAt = time.AfterFunc(30*time.Second, ts.stopIfIdle)
	}
	ts.mu.Unlock()
}

func (ts *tileSession) stopIfIdle() {
	ts.mu.Lock()
	if ts.closed || len(ts.subs) > 0 {
		ts.mu.Unlock()
		return
	}
	ts.closed = true
	close(ts.stop)
	ts.mu.Unlock()
	ts.teardown()
}

// shutdown stops the session and closes every subscriber, so clients reconnect
// and get a fresh session instead of showing a frozen frame forever.
func (ts *tileSession) shutdown() {
	ts.mu.Lock()
	if ts.closed {
		ts.mu.Unlock()
		return
	}
	ts.closed = true
	close(ts.stop)
	subs := make([]*tileSub, 0, len(ts.subs))
	for sub := range ts.subs {
		subs = append(subs, sub)
	}
	ts.subs = map[*tileSub]bool{}
	ts.mu.Unlock()
	for _, sub := range subs {
		sub.close()
	}
	ts.teardown()
}

func (ts *tileSession) teardown() {
	if ts.video != nil {
		ts.video.Close()
	}
	if ts.control != nil {
		ts.control.Close()
	}
	if ts.cmd != nil && ts.cmd.Process != nil {
		ts.cmd.Process.Kill()
	}
	removeForward(ts.dev, ts.port)
	tileMu.Lock()
	if tileSessions[ts.key] == ts {
		delete(tileSessions, ts.key)
	}
	tileMu.Unlock()
}

func (ts *tileSession) isClosed() bool {
	select {
	case <-ts.stop:
		return true
	default:
		return false
	}
}

func nalHeader(b []byte) int {
	if len(b) >= 4 && b[0] == 0 && b[1] == 0 && b[2] == 0 && b[3] == 1 {
		return 4
	}
	if len(b) >= 3 && b[0] == 0 && b[1] == 0 && b[2] == 1 {
		return 3
	}
	return -1
}

// splitNALs returns complete Annex-B NAL units and the trailing (possibly
// incomplete) one.
func splitNALs(buf []byte) (nals [][]byte, rest []byte) {
	starts := make([]int, 0, 8)
	for i := 0; i+3 <= len(buf); i++ {
		if buf[i] == 0 && buf[i+1] == 0 && buf[i+2] == 1 {
			starts = append(starts, i)
			i += 2
			continue
		}
		if i+4 <= len(buf) && buf[i] == 0 && buf[i+1] == 0 && buf[i+2] == 0 && buf[i+3] == 1 {
			starts = append(starts, i)
			i += 3
		}
	}
	if len(starts) == 0 {
		if len(buf) > 4 {
			return nil, buf[len(buf)-4:]
		}
		return nil, buf
	}
	for j := 0; j+1 < len(starts); j++ {
		s, e := starts[j], starts[j+1]
		for e > s && buf[e-1] == 0 {
			e--
		}
		if e > s {
			nals = append(nals, buf[s:e])
		}
	}
	return nals, buf[starts[len(starts)-1]:]
}

func (ts *tileSession) broadcast(nals [][]byte) {
	ts.mu.Lock()
	if ts.closed {
		ts.mu.Unlock()
		return
	}
	for _, nal := range nals {
		h := nalHeader(nal)
		if h < 0 || h >= len(nal) {
			continue
		}
		switch typ := nal[h] & 0x1f; typ {
		case 7:
			ts.sps = append([]byte(nil), nal...)
		case 8:
			ts.pps = append([]byte(nil), nal...)
		case 5:
			ts.cache = ts.cache[:0]
			ts.cache = append(ts.cache, ts.sps...)
			ts.cache = append(ts.cache, ts.pps...)
			ts.cache = append(ts.cache, nal...)
		default:
			if len(ts.cache) > 0 {
				ts.cache = append(ts.cache, nal...)
			}
		}
		if len(ts.cache) > 8<<20 {
			ts.cache = ts.cache[:0]
		}
	}
	subs := make([]*tileSub, 0, len(ts.subs))
	for sub := range ts.subs {
		subs = append(subs, sub)
	}
	ts.mu.Unlock()

	// Queue outside the lock. Copy each NAL once (the pump reuses its read
	// buffer, and queued messages must stay immutable) and share it read-only
	// across viewers; a slow viewer no longer freezes the pump.
	for _, nal := range nals {
		b := append([]byte(nil), nal...)
		for _, sub := range subs {
			sub.sendBinary(b)
		}
	}
}

func (ts *tileSession) videoPump() {
	var buf []byte
	tmp := make([]byte, 64<<10)
	for {
		if ts.isClosed() {
			return
		}
		ts.video.SetReadDeadline(time.Now().Add(250 * time.Millisecond))
		n, err := ts.video.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
			nals, rest := splitNALs(buf)
			buf = rest
			if len(nals) > 0 {
				ts.broadcast(nals)
			}
		}
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				// Do NOT flush the trailing partial NAL: broadcasting it
				// truncates the frame and every following byte arrives as a
				// bogus NAL, corrupting the stream. Keep buffering instead.
				if len(buf) > 8<<20 {
					buf = buf[len(buf)-64<<10:]
				}
				continue
			}
			ts.shutdown()
			return
		}
	}
}

func handleTileWS(w http.ResponseWriter, r *http.Request, key, dev string) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer ws.Close()
	// Detect half-open connections: the browser answers our pings, so a
	// missing pong past the deadline means the tab/network is gone.
	_ = ws.SetReadDeadline(time.Now().Add(60 * time.Second))
	ws.SetPongHandler(func(string) error {
		return ws.SetReadDeadline(time.Now().Add(60 * time.Second))
	})

	ts, serr := getTileSession(key, dev)
	if serr != nil {
		log.Printf("TILE %s session failed: %v (falling back to screenrecord)", key, serr)
		var wm sync.Mutex
		b, _ := json.Marshal(map[string]any{"mode": "screenrecord", "error": serr.Error()})
		wm.Lock()
		_ = ws.WriteMessage(websocket.TextMessage, b)
		wm.Unlock()
		streamScreenrecord(dev, ws, &wm)
		return
	}

	sub := ts.addSub(ws)
	if sub == nil {
		return
	}
	log.Printf("TILE %s subscribed", key)
	defer ts.removeSub(sub)
	ready, _ := json.Marshal(map[string]any{"ready": true})
	sub.sendText(ready)

	for {
		_, data, err := ws.ReadMessage()
		if err != nil {
			return
		}
		var m wsMsg
		if json.Unmarshal(data, &m) != nil {
			continue
		}
		switch m.A {
		case "down", "move", "up":
			// The tile stream is scaled by max_size; send frame coordinates
			// and let the scrcpy server map them to the display.
			x, y := int(m.X+0.5), int(m.Y+0.5)
			sw, sh := int(m.FW+0.5), int(m.FH+0.5)
			act := byte(0)
			if m.A == "move" {
				act = 2
			} else if m.A == "up" {
				act = 1
			}
			ts.ctrlMu.Lock()
			_, werr := ts.control.Write(touchPacket(act, x, y, sw, sh))
			ts.ctrlMu.Unlock()
			if werr != nil {
				log.Printf("TILE %s control write: %v", key, werr)
			}
		case "key":
			kc := m.KC
			if kc == 0 {
				kc = keycodes[m.K]
			}
			if kc != 0 {
				ts.ctrlMu.Lock()
				_, _ = ts.control.Write(keyPacket(0, kc))
				_, _ = ts.control.Write(keyPacket(1, kc))
				ts.ctrlMu.Unlock()
			}
		case "text":
			injectText(ts.dev, ts.control, &ts.ctrlMu, m.T, m.Paste)
		}
	}
}
