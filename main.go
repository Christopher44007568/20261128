package main

import (
	"fmt"
	"log"
)

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	p := DefaultBloomParams()

	// 1. Single light, bloom on/off.
	single := SceneSingleLight(640, 360)
	res := ApplyBloom(single, p)
	must(SavePNG(res.Composited, "out/single_light_bloom.png"))
	off := ApplyBloom(single, BloomParams{Enabled: false})
	must(SavePNG(off.Composited, "out/single_light_nobloom.png"))

	// 2. Row of lamps.
	row := SceneLightRow(960, 360)
	rowRes := ApplyBloom(row, p)
	must(SavePNG(rowRes.Composited, "out/light_row_bloom.png"))
	must(SavePNG(ApplyBloom(row, BloomParams{Enabled: false}).Composited,
		"out/light_row_nobloom.png"))

	// 3. Energy error map of the mip round trip.
	must(SaveHeatPNG(EnergyErrorMap(res.Mips, single.W, single.H),
		"out/energy_error.png"))

	// 4. Resolution independence: same scene at 2 sizes, halo radius
	//    measured in normalized units must match (checked in tests).
	lo := ApplyBloom(SceneSingleLight(320, 180), p)
	hi := ApplyBloom(SceneSingleLight(1280, 720), p)
	must(SavePNG(lo.Composited, "out/single_light_320.png"))
	must(SavePNG(hi.Composited, "out/single_light_1280.png"))

	// 5. Energy conservation report for the upsample chain.
	for level := 0; level+1 < len(res.Mips); level++ {
		loMip, hiMip := res.Mips[level], res.Mips[level+1]
		up := upsampleTent(hiMip, loMip.W, loMip.H)
		ratio := up.Energy() / hiMip.Energy()
		fmt.Printf("mip %d->%d upsample energy ratio: %.4f (area x%.1f)\n",
			level+1, level, ratio,
			float64(loMip.W*loMip.H)/float64(hiMip.W*hiMip.H))
	}
	fmt.Println("done: out/*.png")
}
