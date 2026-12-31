//go:build windows

package shader

import (
	"testing"
	"time"

	"github.com/egoist/mygo/internal/shader"
)

func TestBackdropWarmDriver(t *testing.T) {
	s := MustCompile(`package main
func Fragment(dst vec4, pos vec2) vec4 {
	b := backdropSample(pos)
	return vec4(1-b.rgb, b.a)
}
`)
	if !s.backdrop {
		t.Fatal("expected a backdrop shader")
	}
	sc := backdropWarmScene(s)
	if sc.Width != 8 || sc.Height != 8 || len(sc.Effects) != 1 || len(sc.Ops) != 2 {
		t.Fatalf("unexpected warm scene: %+v", sc)
	}
	w := sc.Effects[0].Uniforms
	if len(w) != s.words || sc.Effects[0].Blur <= 0 {
		t.Fatalf("uniform words = %d, want %d; blur = %v", len(w), s.words, sc.Effects[0].Blur)
	}
	// Backdrop texture size and scale lanes must be set for the bridge.
	for _, lane := range []int{2*shader.BackdropImage, 2*shader.BackdropImage + 1, scaleWord - 2, scaleWord - 1, scaleWord} {
		if w[lane] == 0 {
			t.Fatalf("bridge lane %d is zero", lane)
		}
	}
	done := make(chan struct{})
	go func() {
		s.Wait() // compiles HLSL and runs WarmDriver on an offscreen D3D11 device
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("backdrop WarmDriver did not finish")
	}
}
