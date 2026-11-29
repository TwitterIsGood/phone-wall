package main

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestTextPacket(t *testing.T) {
	text := "hi 中"
	p := textPacket(text)
	if len(p) != 5+len(text) {
		t.Fatalf("size = %d, want %d", len(p), 5+len(text))
	}
	if p[0] != 1 {
		t.Fatalf("type = %d, want 1 (inject-text)", p[0])
	}
	if n := binary.BigEndian.Uint32(p[1:]); n != uint32(len(text)) {
		t.Fatalf("length = %d, want %d", n, len(text))
	}
	if !bytes.Equal(p[5:], []byte(text)) {
		t.Fatalf("payload = %q", p[5:])
	}
}

func TestClipboardPacket(t *testing.T) {
	text := "粘贴 “x”—y"
	p := clipboardPacket(text, true)
	if len(p) != 14+len(text) {
		t.Fatalf("size = %d, want %d", len(p), 14+len(text))
	}
	if p[0] != 9 {
		t.Fatalf("type = %d, want 9 (set-clipboard)", p[0])
	}
	if seq := binary.BigEndian.Uint64(p[1:]); seq != 0 {
		t.Fatalf("sequence = %d, want 0 (no ack)", seq)
	}
	if p[9] != 1 {
		t.Fatalf("paste flag = %d, want 1", p[9])
	}
	if n := binary.BigEndian.Uint32(p[10:]); n != uint32(len(text)) {
		t.Fatalf("length = %d, want %d", n, len(text))
	}
	if !bytes.Equal(p[14:], []byte(text)) {
		t.Fatalf("payload = %q", p[14:])
	}
	if q := clipboardPacket("x", false); q[9] != 0 {
		t.Fatalf("paste flag = %d, want 0", q[9])
	}
}

func TestScrcpyTypeable(t *testing.T) {
	for _, s := range []string{"", "hello", "line\nbreak", "tab\there", "~ !@#$%^&*()"} {
		if !scrcpyTypeable(s) {
			t.Errorf("%q should be typeable", s)
		}
	}
	// Curly quotes and dashes are common in pasted prose and are not in the
	// virtual KeyCharacterMap, so they must take the clipboard path.
	for _, s := range []string{"中文", "’", "—", "😀", "\x00"} {
		if scrcpyTypeable(s) {
			t.Errorf("%q should not be typeable", s)
		}
	}
}
