package main

import (
	"bytes"
	"fmt"
	"log"
	"reflect"
)

const (
	atlasSize = 1024
	screenW   = 800
	screenH   = 600
)

func main() {
	scene := BuildScene()
	lights := BuildLights()

	// 1. Correct allocation: render full scene + atlas layout.
	atlas := NewAtlas(atlasSize, atlasSize)
	atlas.Allocate(requestsOf(lights))
	for _, l := range lights {
		l.RenderShadow(atlas, scene)
	}
	reportSlots(atlas)
	if atlas.ForeignWrites != 0 {
		log.Fatalf("unexpected foreign writes in clean atlas: %d", atlas.ForeignWrites)
	}
	must(SaveFramebuffer(renderFrame(scene, lights, atlas), "scene.png"))
	must(atlas.SaveLayout("atlas_layout.png", lights))
	fmt.Println("wrote scene.png, atlas_layout.png")

	// 2. Determinism: same lights -> same layout -> identical frame.
	atlas2 := NewAtlas(atlasSize, atlasSize)
	atlas2.Allocate(requestsOf(lights))
	if !reflect.DeepEqual(atlas.Slots, atlas2.Slots) {
		log.Fatal("slot layout is not deterministic")
	}
	for _, l := range lights {
		l.RenderShadow(atlas2, scene)
	}
	frameA := renderFrame(scene, lights, atlas)
	frameB := renderFrame(scene, lights, atlas2)
	if !bytes.Equal(fbBytes(frameA), fbBytes(frameB)) {
		log.Fatal("re-rendered frame differs")
	}
	fmt.Println("determinism check: identical layout and identical frame OK")

	// 3. Overflow: more lights than the atlas can hold.
	stress := NewAtlas(atlasSize, atlasSize)
	var reqs []SlotRequest
	for id := 1; id <= 20; id++ {
		reqs = append(reqs, SlotRequest{LightID: id, W: 256, H: 256})
	}
	stress.Allocate(reqs)
	fit, fallback := 0, 0
	for _, s := range stress.Slots {
		if s.Fallback {
			fallback++
		} else {
			fit++
		}
	}
	fmt.Printf("overflow test: 20x 256x256 requests -> %d slots placed, %d fallback (no shadow)\n", fit, fallback)

	// 4. Error injection: a buggy assignment overlaps two slots.
	errAtlas := NewAtlas(atlasSize, atlasSize)
	errAtlas.Allocate(requestsOf(lights))
	for _, l := range lights {
		l.RenderShadow(errAtlas, scene)
	}
	// Simulate an allocator bug: light 7 gets a slot shifted into light 1/2.
	base, _ := errAtlas.SlotOf(1)
	buggy := Slot{LightID: 7, X: base.X + 160, Y: base.Y, W: 256, H: 256}
	errAtlas.ForceSlot(buggy)
	for _, e := range errAtlas.CheckOverlaps() {
		fmt.Println("detected:", e)
	}
	stray := NewLight(7, Vec3{-4, 16, 18}, Vec3{1, 1, 1}, 256)
	stray.RenderShadow(errAtlas, scene)
	fmt.Printf("error demo: light 7 wrote %d texels into foreign slots\n", errAtlas.ForeignWrites)
	must(errAtlas.SaveLayout("atlas_error_layout.png", lights))
	must(errAtlas.SaveSlot(1, "error_shadow_cross.png"))
	must(SaveFramebuffer(renderFrame(scene, lights, errAtlas), "scene_error.png"))
	fmt.Println("wrote atlas_error_layout.png, error_shadow_cross.png, scene_error.png")
}
