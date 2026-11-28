package main

import "fmt"

// Tile 目录中的模块模板（局部坐标，原点在模块左下角）
type Tile struct {
	Sig     string
	Kind    Kind
	W, H    float64
	Windows []Rect
}

var (
	tileFullWindow = Tile{
		Sig:     "FW",
		Kind:    KindWindow,
		W:       bayW,
		H:       floorH,
		Windows: []Rect{{X1: 0.20, Z1: 0.85, X2: 1.30, Z2: 2.45}},
	}
	tileFullWindowNarrow = Tile{
		Sig:     "FN",
		Kind:    KindWindow,
		W:       bayW,
		H:       floorH,
		Windows: []Rect{{X1: 0.45, Z1: 0.95, X2: 1.05, Z2: 2.35}},
	}
	tileFullSolid = Tile{
		Sig:  "FS",
		Kind: KindSolid,
		W:    bayW,
		H:    floorH,
	}
	tileFullSolidRib = Tile{
		Sig:  "FR",
		Kind: KindSolid,
		W:    bayW,
		H:    floorH,
	}
	tileHalfWindow = Tile{
		Sig:     "HW",
		Kind:    KindWindow,
		W:       bayW,
		H:       halfH,
		Windows: []Rect{{X1: 0.20, Z1: 0.35, X2: 1.30, Z2: 1.15}},
	}
	tileHalfWindowNarrow = Tile{
		Sig:     "HN",
		Kind:    KindWindow,
		W:       bayW,
		H:       halfH,
		Windows: []Rect{{X1: 0.45, Z1: 0.40, X2: 1.05, Z2: 1.10}},
	}
	tileHalfSolid = Tile{
		Sig:  "HS",
		Kind: KindSolid,
		W:    bayW,
		H:    halfH,
	}
	tileHalfSolidRib = Tile{
		Sig:  "HR",
		Kind: KindSolid,
		W:    bayW,
		H:    halfH,
	}
	tileCorner = Tile{
		Sig:  "CR",
		Kind: KindCorner,
		W:    bayW,
		H:    floorH,
	}

	fullTiles = []Tile{tileFullWindow, tileFullWindowNarrow, tileFullSolid, tileFullSolidRib}
	halfTiles = []Tile{tileHalfWindow, tileHalfWindowNarrow, tileHalfSolid, tileHalfSolidRib}
	allTiles  = []Tile{
		tileFullWindow, tileFullWindowNarrow, tileFullSolid, tileFullSolidRib,
		tileHalfWindow, tileHalfWindowNarrow, tileHalfSolid, tileHalfSolidRib, tileCorner,
	}
)

func tileBySig(sig string) Tile {
	for _, t := range allTiles {
		if t.Sig == sig {
			return t
		}
	}
	panic(fmt.Sprintf("unknown tile sig %q", sig))
}

// instantiate 把模板放到墙的绝对坐标上，窗洞同步转换
func instantiate(t Tile, wall string, bay, row int, x, z float64, seq int) *Module {
	m := &Module{
		ID:     fmt.Sprintf("%s-B%02d-R%02d-%s-%03d", wall, bay, row, t.Sig, seq),
		Wall:   wall,
		Bay:    bay,
		Row:    row,
		Origin: x,
		Z:      z,
		W:      t.W,
		H:      t.H,
		Kind:   t.Kind,
		Sig:    t.Sig,
	}
	for _, w := range t.Windows {
		m.Windows = append(m.Windows, Rect{
			X1: x + w.X1,
			Z1: z + w.Z1,
			X2: x + w.X2,
			Z2: z + w.Z2,
		})
	}
	return m
}
