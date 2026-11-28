package main

import (
	"strings"
	"testing"
)

func TestAssembleValidateAcrossSeeds(t *testing.T) {
	seeds := []int64{1, 2, 3, 7, 42, 99, 1000, 31337, 20261128}
	for _, seed := range seeds {
		b := assembleBuilding(4, seed)
		if issues := validate(b); len(issues) != 0 {
			msgs := make([]string, len(issues))
			for i, is := range issues {
				msgs[i] = is.String()
			}
			t.Fatalf("seed %d 校验失败: %s", seed, strings.Join(msgs, "; "))
		}
	}
}

func TestWindowNeverCrossesSlab(t *testing.T) {
	b := assembleBuilding(6, 555)
	for _, w := range []*Wall{b.Front, b.Side} {
		for _, m := range w.Modules {
			for _, win := range m.Windows {
				for _, slab := range b.SlabBands {
					if rectsOverlap(win, slab) {
						t.Fatalf("%s 窗洞与楼板相交: win=%v slab=%v", m.ID, win, slab)
					}
				}
			}
		}
	}
}

func TestV2RejectsWindowThroughSlab(t *testing.T) {
	b := assembleBuilding(2, 7)
	// 人为制造一个穿过 F1 楼板的窗洞，V2 必须报出
	bad := b.Front.Modules[0]
	slab := b.SlabBands[0]
	bad.Windows = []Rect{{
		X1: bad.Origin + 0.2,
		Z1: slab.Z1 - 0.1,
		X2: bad.Origin + 1.0,
		Z2: slab.Z2 + 0.1,
	}}
	issues := validate(b)
	found := false
	for _, is := range issues {
		if is.Rule == "V2-窗口穿楼板" {
			found = true
		}
	}
	if !found {
		t.Fatal("V2 未拦截穿楼板窗洞")
	}
}

func TestGridCoverageAndAlignment(t *testing.T) {
	b := assembleBuilding(3, 88)
	for _, w := range []*Wall{b.Front, b.Side} {
		filled := make([][]bool, w.Bays)
		for i := range filled {
			filled[i] = make([]bool, b.Floors*2)
		}
		for _, m := range w.Modules {
			if !gridAligned(m.Origin) || !gridAligned(m.Z) {
				t.Fatalf("%s 未对齐基础网格", m.ID)
			}
			filled[m.Bay][m.Row] = true
			if m.H == floorH {
				filled[m.Bay][m.Row+1] = true
			}
		}
		for bay := range filled {
			for row, ok := range filled[bay] {
				if !ok {
					t.Fatalf("%s 网格空缺 bay=%d row=%d", w.Name, bay, row)
				}
			}
		}
	}
}

func TestCornerAndTransitions(t *testing.T) {
	b := assembleBuilding(4, 20261128)
	for _, w := range []*Wall{b.Front, b.Side} {
		for _, m := range w.Modules {
			if m.Bay == 0 && m.Kind != KindCorner {
				t.Fatalf("%s 转角开间出现非 CR 模块", m.ID)
			}
			if m.Bay == 1 && m.H == halfH {
				t.Fatalf("%s 转角相邻开间出现半高模块", m.ID)
			}
		}
		if len(w.Transitions) == 0 {
			t.Fatalf("%s 未生成任何过渡件", w.Name)
		}
		for _, tr := range w.Transitions {
			if near(tr.Z, float64(int(tr.Z/floorH)+1)*floorH) {
				t.Fatalf("%s 过渡件错误地放在整层楼板标高", tr.ID)
			}
		}
	}
}

func TestSeedReproducibility(t *testing.T) {
	b1 := assembleBuilding(4, 4242)
	b2 := assembleBuilding(4, 4242)
	b3 := assembleBuilding(4, 4243)

	sigSeq := func(b *Building) string {
		var sb strings.Builder
		for _, w := range []*Wall{b.Front, b.Side} {
			for _, m := range w.Modules {
				sb.WriteString(m.Sig)
			}
		}
		return sb.String()
	}
	if sigSeq(b1) != sigSeq(b2) {
		t.Fatal("相同种子未复现同一拼装结果")
	}
	if sigSeq(b1) == sigSeq(b3) {
		t.Fatal("不同种子产生了完全相同的拼装")
	}
}
