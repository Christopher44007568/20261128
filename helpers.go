package main

import (
	"bytes"
	"fmt"
)

func requestsOf(lights []Light) []SlotRequest {
	reqs := make([]SlotRequest, len(lights))
	for i, l := range lights {
		reqs[i] = SlotRequest{LightID: l.ID, W: l.MapSize, H: l.MapSize}
	}
	return reqs
}

func renderFrame(scene []Triangle, lights []Light, a *Atlas) *Framebuffer {
	fb := NewFramebuffer(screenW, screenH)
	view := LookAt(Vec3{0, 16, 27}, Vec3{0, 1.5, 0}, Vec3{0, 1, 0})
	proj := Perspective(45, float32(screenW)/float32(screenH), 1, 120)
	RenderScene(fb, scene, lights, a, Mat4Mul(proj, view))
	return fb
}

func fbBytes(fb *Framebuffer) []byte {
	buf := new(bytes.Buffer)
	for _, c := range fb.Color {
		buf.WriteByte(byte(c.X * 255))
		buf.WriteByte(byte(c.Y * 255))
		buf.WriteByte(byte(c.Z * 255))
	}
	return buf.Bytes()
}

func reportSlots(a *Atlas) {
	for id := 1; id <= len(a.Slots); id++ {
		s, ok := a.Slots[id]
		if !ok {
			continue
		}
		if s.Fallback {
			fmt.Printf("light %d: fallback (no shadow)\n", id)
		} else {
			fmt.Printf("light %d: slot (%d,%d) %dx%d\n", id, s.X, s.Y, s.W, s.H)
		}
	}
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
