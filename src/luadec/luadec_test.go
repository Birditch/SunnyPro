package luadec

import "testing"

func TestExamplesLoad(t *testing.T) {
	e := New("../../scripts/lua")
	list := e.List()
	ok := 0
	for _, s := range list {
		if s.OK {
			ok++
		}
	}
	if ok < 1 {
		t.Fatalf("expected at least one valid example script, got list=%v", list)
	}
}

func TestXorRoundTrip(t *testing.T) {
	e := New("../../scripts/lua")
	plain := []byte("hello sunnypro")
	enc := make([]byte, len(plain))
	for i := range plain {
		enc[i] = plain[i] ^ 0x5A
	}
	out, err := e.Decrypt("example_xor.lua", Context{Direction: "down", Data: enc})
	if err != nil {
		t.Fatalf("decrypt error: %v", err)
	}
	if string(out) != string(plain) {
		t.Fatalf("xor decrypt mismatch: got %q want %q", out, plain)
	}
}
