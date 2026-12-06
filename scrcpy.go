package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"math/rand"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/gorilla/websocket"
)

var (
	scrcpyJar     string
	scrcpyVersion string
)

// keycodes are Android key event codes understood by scrcpy's inject-keycode
// control message.
var keycodes = map[string]uint32{
	"back": 4, "home": 3, "recents": 187, "enter": 66, "wake": 224,
	"del": 67, "tab": 61, "esc": 111, "delete": 112,
	"left": 21, "right": 22, "up": 19, "down": 20,
	"khome": 122, "kend": 123, "pgup": 92, "pgdn": 93,
}

type session struct {
	dev     string
	video   net.Conn
	control net.Conn
	port    int
	cmd     *exec.Cmd
	exited  chan error
}

// resolveJar looks for scrcpy-server next to a scrcpy install, in the common
// Winget package layout, or in the working directory.
func resolveJar(explicit string) string {
	if explicit != "" {
		return explicit
	}
	if exe, err := exec.LookPath("scrcpy"); err == nil {
		p := filepath.Join(filepath.Dir(exe), "scrcpy-server")
		if fileExists(p) {
			return p
		}
	}
	if la := os.Getenv("LOCALAPPDATA"); la != "" {
		matches, _ := filepath.Glob(filepath.Join(la, "Microsoft", "WinGet", "Packages",
			"Genymobile.scrcpy*", "scrcpy-win64-*", "scrcpy-server"))
		if len(matches) > 0 {
			sort.Strings(matches)
			return matches[len(matches)-1]
		}
	}
	if fileExists("scrcpy-server") {
		return "scrcpy-server"
	}
	return ""
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func remoteJarPath() string {
	v := strings.TrimSpace(scrcpyVersion)
	if v == "" {
		v = "default"
	}
	return "/data/local/tmp/scrcpy-server-" + v + ".jar"
}

func ensureJar(dev string) error {
	if scrcpyJar == "" {
		scrcpyJar = resolveJar("")
	}
	if scrcpyJar == "" {
		return fmt.Errorf("scrcpy-server not found: install scrcpy, or pass --scrcpy-jar / SCRCPY_JAR")
	}
	if !fileExists(scrcpyJar) {
		return fmt.Errorf("scrcpy-server not found at %s", scrcpyJar)
	}
	remote := remoteJarPath()
	if out, err := adbOut(10*time.Second, adbFor(dev, "shell", "test -f "+remote+" && echo OK")...); err == nil && strings.TrimSpace(out) == "OK" {
		return nil
	}
	if _, err := adbOut(30*time.Second, adbFor(dev, "push", scrcpyJar, remote)...); err != nil {
		return fmt.Errorf("push scrcpy-server: %w", err)
	}
	return nil
}

func startSession(key, dev string, tile bool) (*session, error) {
	runAdb(dev, "input", "keyevent", "KEYCODE_WAKEUP")
	time.Sleep(200 * time.Millisecond)
	if err := ensureJar(dev); err != nil {
		return nil, err
	}
	getRealSize(key, dev)

	scid := fmt.Sprintf("%08x", rand.Int31())
	abstract := "localabstract:scrcpy_" + scid
	out, err := adbOut(15*time.Second, adbFor(dev, "forward", "tcp:0", abstract)...)
	if err != nil {
		return nil, fmt.Errorf("adb forward: %w", err)
	}
	port, err := strconv.Atoi(strings.TrimSpace(out))
	if err != nil {
		return nil, fmt.Errorf("bad forward port %q", out)
	}

	fps, bitrate, maxSize := "60", "24000000", "0"
	codecOpt := ""
	if tile {
		fps, bitrate, maxSize = "30", "12000000", "1440"
		codecOpt = " video_codec_options=i-frame-interval:int=2"
	}
	cmdStr := fmt.Sprintf("CLASSPATH=%s app_process / com.genymobile.scrcpy.Server %s scid=%s log_level=error video=true audio=false control=true cleanup=false tunnel_forward=true raw_stream=true stay_awake=true max_fps=%s max_size=%s video_bit_rate=%s%s",
		remoteJarPath(), scrcpyVersion, scid, fps, maxSize, bitrate, codecOpt)
	cmd := exec.Command(adbPath, adbFor(dev, "shell", cmdStr)...)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		removeForward(dev, port)
		return nil, err
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	select {
	case err := <-exited:
		removeForward(dev, port)
		return nil, fmt.Errorf("scrcpy server exited: %v", err)
	case <-time.After(1200 * time.Millisecond):
	}

	video, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 5*time.Second)
	if err != nil {
		cmd.Process.Kill()
		removeForward(dev, port)
		return nil, err
	}
	time.Sleep(100 * time.Millisecond)
	control, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 5*time.Second)
	if err != nil {
		video.Close()
		cmd.Process.Kill()
		removeForward(dev, port)
		return nil, err
	}
	return &session{dev: dev, video: video, control: control, port: port, cmd: cmd, exited: exited}, nil
}

func (s *session) close() {
	if s == nil {
		return
	}
	if s.video != nil {
		s.video.Close()
	}
	if s.control != nil {
		s.control.Close()
	}
	if s.cmd != nil && s.cmd.Process != nil {
		s.cmd.Process.Kill()
	}
	removeForward(s.dev, s.port)
}

// touchPacket is scrcpy's inject-touch control message (32 bytes).
// Layout: type, action, pointerId(u64), x(u32), y(u32), screenW(u16),
// screenH(u16), pressure(u16 fixed point), actionButton(u32), buttons(u32).
func touchPacket(action byte, x, y, sw, sh int) []byte {
	b := make([]byte, 32)
	b[0] = 2
	b[1] = action
	binary.BigEndian.PutUint64(b[2:], 1)
	binary.BigEndian.PutUint32(b[10:], uint32(x))
	binary.BigEndian.PutUint32(b[14:], uint32(y))
	binary.BigEndian.PutUint16(b[18:], uint16(sw))
	binary.BigEndian.PutUint16(b[20:], uint16(sh))
	pressure := uint16(0xFFFF)
	if action == 1 { // ACTION_UP
		pressure = 0
	}
	binary.BigEndian.PutUint16(b[22:], pressure)
	return b
}

// keyPacket is scrcpy's inject-keycode control message (14 bytes).
// Layout: type, action, keycode(u32), repeat(u32), metaState(u32).
func keyPacket(action byte, code uint32) []byte {
	b := make([]byte, 14)
	b[0] = 0
	b[1] = action
	binary.BigEndian.PutUint32(b[2:], code)
	return b
}

// textPacket is scrcpy's inject-text control message.
// Layout: type, length(u32), UTF-8 bytes.
func textPacket(text string) []byte {
	b := make([]byte, 5+len(text))
	b[0] = 1
	binary.BigEndian.PutUint32(b[1:], uint32(len(text)))
	copy(b[5:], text)
	return b
}

// clipboardPacket is scrcpy's set-clipboard control message.
// Layout: type, sequence(u64), paste(u8), length(u32), UTF-8 bytes.
//
// With paste=true the server also injects KEYCODE_PASTE. This is the same
// mechanism scrcpy uses for "paste computer clipboard to device": one control
// message instead of one key event per character, and it supports Unicode
// that inject-text cannot express through the virtual KeyCharacterMap.
func clipboardPacket(text string, paste bool) []byte {
	b := make([]byte, 14+len(text))
	b[0] = 9
	// sequence 0 means "no acknowledgement wanted"; the ack would arrive on
	// the control socket, which this server does not read.
	if paste {
		b[9] = 1
	}
	binary.BigEndian.PutUint32(b[10:], uint32(len(text)))
	copy(b[14:], text)
	return b
}

// Control messages are capped at 256 KiB, minus the 14-byte header.
const clipboardMax = (1 << 18) - 14

// scrcpyTypeable reports whether inject-text can express every rune. The
// server maps characters through KeyCharacterMap, so only plain ASCII (plus
// tab and newline) survives.
func scrcpyTypeable(text string) bool {
	for _, r := range text {
		if r > 0x7e || (r < 0x20 && r != '\n' && r != '\r' && r != '\t') {
			return false
		}
	}
	return true
}

const adbIMEClass = "com.android.adbkeyboard/.AdbIME"

// Querying the active IME costs one adb round-trip, which would otherwise be
// paid on every non-ASCII commit. Cache it briefly.
var (
	imeMu    sync.Mutex
	imeCache = map[string]imeState{}
)

type imeState struct {
	ime string
	at  time.Time
}

func cachedIME(dev string) string {
	imeMu.Lock()
	defer imeMu.Unlock()
	if st, ok := imeCache[dev]; ok && time.Since(st.at) < 15*time.Second {
		return st.ime
	}
	return ""
}

func storeIME(dev, ime string) {
	imeMu.Lock()
	imeCache[dev] = imeState{ime: ime, at: time.Now()}
	imeMu.Unlock()
}

// injectText types text into a device. Short ASCII runs become key events on
// the scrcpy control channel (no adb round-trip). Pastes, long strings and
// anything with non-ASCII characters go through the device clipboard plus
// KEYCODE_PASTE over the same channel. Devices without a control channel fall
// back to ADBKeyboard for Unicode and `adb shell input text` for ASCII.
func injectText(dev string, control net.Conn, mu *sync.Mutex, text string, paste bool) {
	if text == "" {
		return
	}
	write := func(b []byte) {
		if mu != nil {
			mu.Lock()
		}
		_, _ = control.Write(b)
		if mu != nil {
			mu.Unlock()
		}
	}
	if control != nil {
		bulk := paste || !scrcpyTypeable(text) || utf8.RuneCountInString(text) > 80 || strings.ContainsAny(text, "\r\n")
		if bulk && len(text) <= clipboardMax {
			write(clipboardPacket(text, true))
			return
		}
		if scrcpyTypeable(text) {
			write(textPacket(text))
			return
		}
	}
	if scrcpyTypeable(text) {
		_, _ = adbOut(15*time.Second, adbFor(dev, "shell", "input", "text", shellQuote(strings.ReplaceAll(text, " ", "%s")))...)
		return
	}
	adbKeyboardText(dev, text)
}

// adbKeyboardText commits Unicode text through ADBKeyboard. The broadcast only
// has a receiver while AdbIME is the active input method, so switch to it when
// needed and restore the previous one afterwards.
func adbKeyboardText(dev, text string) {
	ime := cachedIME(dev)
	if ime == "" {
		out, _ := adbOut(6*time.Second, adbFor(dev, "shell", "settings", "get", "secure", "default_input_method")...)
		ime = strings.TrimSpace(out)
		if ime != "" {
			storeIME(dev, ime)
		}
	}
	restore := ""
	if !strings.Contains(ime, "adbkeyboard") {
		ims, err := adbOut(6*time.Second, adbFor(dev, "shell", "ime", "list", "-s")...)
		if err != nil || !strings.Contains(ims, adbIMEClass) {
			log.Printf("TEXT %s: ADBKeyboard is not installed; cannot type %q", dev, text)
			return
		}
		_, _ = adbOut(6*time.Second, adbFor(dev, "shell", "ime", "enable", adbIMEClass)...)
		if _, err := adbOut(6*time.Second, adbFor(dev, "shell", "ime", "set", adbIMEClass)...); err != nil {
			log.Printf("TEXT %s: ime set failed: %v", dev, err)
			return
		}
		storeIME(dev, adbIMEClass)
		restore = ime
		time.Sleep(400 * time.Millisecond)
	}
	if _, err := adbOut(15*time.Second, adbFor(dev, "shell", "am", "broadcast", "-a", "ADB_INPUT_TEXT", "--es", "msg", text)...); err != nil {
		log.Printf("TEXT %s: broadcast failed: %v", dev, err)
	}
	// am broadcast returns before the IME commits the text; give it a beat so
	// a following Backspace or key event cannot overtake it.
	time.Sleep(150 * time.Millisecond)
	if restore != "" {
		time.Sleep(150 * time.Millisecond)
		_, _ = adbOut(6*time.Second, adbFor(dev, "shell", "ime", "set", restore)...)
		storeIME(dev, restore)
	}
}

// streamScreenrecord is the fallback for devices that cannot start a modern
// scrcpy server. Video is capped at 30 fps by Android; input still goes through
// the HTTP endpoints.
func streamScreenrecord(dev string, ws *websocket.Conn, writeMu *sync.Mutex) {
	cmd := exec.Command(adbPath, adbFor(dev, "exec-out", "screenrecord",
		"--time-limit", "1800", "--output-format=h264", "--bit-rate", "12M", "-")...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return
	}
	if err := cmd.Start(); err != nil {
		return
	}
	defer func() {
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
	}()
	buf := make([]byte, 64<<10)
	for {
		n, err := stdout.Read(buf)
		if n > 0 {
			writeMu.Lock()
			_ = ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
			e := ws.WriteMessage(websocket.BinaryMessage, buf[:n])
			writeMu.Unlock()
			if e != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}
