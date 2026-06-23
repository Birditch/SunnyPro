package engine

import (
	"testing"

	"github.com/qtgolang/SunnyNet/sunnynet"
)

// TestSunnyNewInstance is a runtime smoke test: it proves the renamed SunnyNet
// package both compiles and links (CGO) and that a capture instance can be
// constructed on this machine's toolchain.
func TestSunnyNewInstance(t *testing.T) {
	s := sunnynet.NewSunny()
	if s == nil {
		t.Fatal("sunnynet.NewSunny() returned nil")
	}
}
