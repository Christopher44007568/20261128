package main

import "fmt"

// assembler 单面带网格状态的拼装器
type assembler struct {
	wall   string
	bays   int
	floors int
	r      *rng
	grid   [][]string // grid[bay][row] 型号签名
	mods   []*Module
	seq    int
	rej    int
	fb     int
}

func newAssembler(wall string, bays, floors int, r *rng) *assembler {
	g := make([][]string, bays)
	for i := range g {
		g[i] = make([]string, floors*2)
	}
	return &assembler{wall: wall, bays: bays, floors: floors, r: r, grid: g}
}

func isHalf(sig string) bool { return sig == "HW" || sig == "HS" }

// legal 重复规则：
// R1 同一半层标高处，相邻开间禁止三连相同型号；
// R2 同一开间垂直方向禁止三个楼层连续相同（按楼层型号判断，转角柱豁免）。
func (a *assembler) legal(bay, floor, row int, sig string, full bool) bool {
	if bay == 0 {
		return true // 转角柱为通高结构件，不参与重复规则
	}
	if bay >= 2 && a.grid[bay-1][row] == sig && a.grid[bay-2][row] == sig {
		return false
	}
	if full && floor >= 2 &&
		a.grid[bay][2*(floor-1)] == sig &&
		a.grid[bay][2*(floor-2)] == sig &&
		!isHalf(a.grid[bay][2*(floor-1)]) && !isHalf(a.grid[bay][2*(floor-2)]) {
		return false
	}
	return true
}

// pick 在候选模板中按重复规则选择，无法满足时兜底并计数
func (a *assembler) pick(bay, floor, row int, full bool, candidates []Tile) Tile {
	allowed := make([]Tile, 0, len(candidates))
	for _, t := range candidates {
		if a.legal(bay, floor, row, t.Sig, full) {
			allowed = append(allowed, t)
		} else {
			a.rej++
		}
	}
	if len(allowed) == 0 {
		a.fb++
		return candidates[a.r.intn(len(candidates))]
	}
	return allowed[a.r.intn(len(allowed))]
}

func (a *assembler) place(t Tile, bay, row int, z float64) {
	a.seq++
	x := float64(bay) * bayW
	m := instantiate(t, a.wall, bay, row, x, z, a.seq)
	a.mods = append(a.mods, m)
	a.grid[bay][row] = t.Sig
	if t.H == floorH {
		a.grid[bay][row+1] = t.Sig
	}
}

func (a *assembler) build() []*Module {
	for f := 0; f < a.floors; f++ {
		baseZ := float64(f) * floorH
		// 转角开间：每层一个全高实体转角模块
		a.place(tileCorner, 0, 2*f, baseZ)
		for b := 1; b < a.bays; b++ {
			split := b != 1 && a.r.chance(0.5) // 转角相邻开间强制全高
			if !split {
				t := a.pick(b, f, 2*f, true, fullTiles)
				a.place(t, b, 2*f, baseZ)
				continue
			}
			lo := a.pick(b, f, 2*f, false, halfTiles)
			a.place(lo, b, 2*f, baseZ)
			hi := a.pick(b, f, 2*f+1, false, halfTiles)
			a.place(hi, b, 2*f+1, baseZ+halfH)
		}
	}
	return a.mods
}

// detectTransitions 在半层标高处寻找相邻模块的高度差并配过渡件
func (a *assembler) detectTransitions() []Transition {
	var out []Transition
	n := 0
	for f := 0; f < a.floors; f++ {
		z := float64(f)*floorH + halfH
		for b := 0; b+1 < a.bays; b++ {
			leftHalf := isHalf(a.grid[b][2*f])
			rightHalf := isHalf(a.grid[b+1][2*f])
			if leftHalf == rightHalf {
				continue // 两侧接缝对齐，无需过渡件
			}
			n++
			note := fmt.Sprintf("F%d 半层缝 @%.2fm：%s 侧%s，%s 侧%s",
				f+1, z, sideName(leftHalf), jointText(leftHalf),
				sideName(rightHalf), jointText(rightHalf))
			out = append(out, Transition{
				ID:    fmt.Sprintf("%s-TR-%02d", a.wall, n),
				Wall:  a.wall,
				SeamX: float64(b+1) * bayW,
				Z:     z,
				Note:  note,
			})
		}
	}
	return out
}

func sideName(isHalf bool) string {
	if isHalf {
		return "左"
	}
	return "右"
}

func jointText(isHalf bool) string {
	if isHalf {
		return "为半高接缝"
	}
	return "为整板无接缝"
}

// assembleBuilding 拼装 L 形建筑：正面墙与侧面墙共用转角柱
func assembleBuilding(floors int, seed int64) *Building {
	r := newRNG(seed)
	front := buildWall("front", "正面墙", 7, floors, r)
	side := buildWall("side", "侧面墙", 5, floors, r)

	bands := make([]Rect, 0, floors)
	for f := 1; f <= floors; f++ {
		zc := float64(f) * floorH
		bands = append(bands, Rect{X1: 0, Z1: zc - slabT/2, X2: float64(front.Bays) * bayW, Z2: zc + slabT/2})
	}
	return &Building{
		Floors:    floors,
		Front:     front,
		Side:      side,
		Seed:      seed,
		TotalH:    float64(floors) * floorH,
		SlabBands: bands,
	}
}

func buildWall(name, label string, bays, floors int, r *rng) *Wall {
	a := newAssembler(name, bays, floors, r)
	mods := a.build()
	return &Wall{
		Name:        name,
		Label:       label,
		Bays:        bays,
		Modules:     mods,
		Transitions: a.detectTransitions(),
		Rejections:  a.rej,
		Fallbacks:   a.fb,
	}
}
