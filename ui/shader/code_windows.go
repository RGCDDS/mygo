package shader

import (
	"math"

	"github.com/egoist/mygo/internal/gpu/d3d11"
	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/internal/shader"
	"github.com/egoist/mygo/internal/shaderir"
	"github.com/egoist/mygo/internal/shaderir/hlsl"
)

// code gives fx p's code for the Direct3D renderer, as an effect's, with
// the uniforms in the cbuffer of register b2 and the images in registers
// t6 to t9, after the renderer's own, and returns where the uniforms'
// lanes lie in the cbuffer and its size. It starts compiling the code,
// which takes Direct3D's compiler from a tenth of a second to more than
// one, on a goroutine of its own, which the renderers of all windows then
// share, with a cache on disk for the next launches. What the shader
// reads of a quad of those one draw draws (DrawInstances) comes from the
// instance drawing it, in the slots of an effect's parameters
// (gpu.Builder).
func code(p *shaderir.Program, fx *scene.Effect) ([]int, int) {
	fx.HLSL.Source = hlsl.Fragment(p, "shaderFragment", 2, 6, shader.InstanceUniform) + `
float4 effect(float2 p, Effect e) {
	// p4.z is 1 for a mask glyph, its positions from the box's corner in
	// p4.xy, and 2 for a quad of those one draw draws.
	bool many = e.p4.z > 1.5;
	float4 none = float4(0, 0, 0, 0);
	shaderInstance[0] = many ? e.p0 : none;
	shaderInstance[1] = many ? e.p1 : none;
	shaderInstance[2] = many ? e.p2 : none;
	shaderInstance[3] = many ? e.p3 : none;
	shaderInstance[4] = many ? float4(e.p4.w, e.p4.xy, 1) : none;
	return shaderFragment(float4(p, 0, 1), (p - (e.p4.z > 0.5 && !many ? e.p4.xy : e.rect.xy)) / U2);
}
`
	d3d11.PrecompileEffect(fx.HLSL.Source)
	return hlsl.UniformLanes(p)
}

// waitCode returns once the code code started compiling is, and the driver
// has made its own of it.
func waitCode(s *Shader) {
	d3d11.WaitEffect(s.fx.HLSL.Source)
	if s.kind != fragment {
		return // drawn with content, there is none of here
	}
	if s.backdrop {
		// A backdrop shader compiles its GPU pixel shader on its first draw
		// too; warm it on a small backdrop scene of its own rather than
		// leaving it to the first window frame (which stalls 0.15–0.45 s).
		d3d11.WarmDriver(backdropWarmScene(s))
		return
	}
	const side = 8
	words := make([]uint32, s.words)
	words[scaleWord-2], words[scaleWord-1], words[scaleWord] = math.Float32bits(side), math.Float32bits(side), math.Float32bits(1)
	d3d11.WarmDriver(&scene.Scene{Width: side, Height: side, Ops: []scene.Op{{Kind: scene.OpEffect, Rect: scene.Rect{W: side, H: side}}},
		Effects: []scene.EffectOp{{Effect: s.fx, Uniforms: words}}})
}

// backdropWarmScene is a small offscreen scene of s reading its backdrop,
// with the bridge's words set as Painter.EffectBackdrop sets them at scale
// 1 and an opaque fill beneath so readBackdrop has pixels to copy.
func backdropWarmScene(s *Shader) *scene.Scene {
	const side = 8
	const blur = float32(2)
	r := scene.Rect{W: side, H: side}
	sc := &scene.Scene{Width: side, Height: side, Clear: scene.Color{R: 250, G: 250, B: 250, A: 255},
		Ops: []scene.Op{{Kind: scene.OpFill, Rect: r, Color: scene.Color{R: 128, G: 128, B: 128, A: 255}}}}
	bk := sc.BackdropOf(r, blur, side, side)
	tw, th := bk.Size()
	words := make([]uint32, s.words)
	f := func(i int, v float32) { words[i] = math.Float32bits(v) }
	f(2*shader.BackdropImage, float32(tw))
	f(2*shader.BackdropImage+1, float32(th))
	f(scaleWord-2, r.W)
	f(scaleWord-1, r.H)
	f(scaleWord, 1)
	f(row0Word, 1)
	f(row1Word+1, 1)
	f(areaWord, float32(bk.Area.Min.X))
	f(areaWord+1, float32(bk.Area.Min.Y))
	f(areaWord+2, float32(bk.Down))
	sc.Ops = append(sc.Ops, scene.Op{Kind: scene.OpEffect, Rect: r, Start: int32(len(sc.Effects))})
	sc.Effects = append(sc.Effects, scene.EffectOp{Effect: s.fx, Uniforms: words, Blur: blur})
	return sc
}
