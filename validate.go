package main

import "fmt"

// Issue 单条校验问题
type Issue struct {
	Wall    string
	Module  string
	Rule    string
	Message string
}

func (i Issue) String() string {
	if i.Module == "" {
		return fmt.Sprintf("[%s] %s: %s", i.Wall, i.Rule, i.Message)
	}
	return fmt.Sprintf("[%s] %s %s: %s", i.Wall, i.Module, i.Rule, i.Message)
}

const eps = 1e-9

func near(a, b float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < 1e-6
}

// validate 对整栋建筑执行硬约束校验
func validate(b *Building) []Issue {
	var issues []Issue
	issues = append(issues, validateWall(b.Front, b)...)
	issues = append(issues, validateWall(b.Side, b)...)
	return issues
}

func validateWall(w *Wall, b *Building) []Issue {
	var issues []Issue
	gridBays := make([][]string, w.Bays)
	for i := range gridBays {
		gridBays[i] = make([]string, b.Floors*2)
	}

	for _, m := range w.Modules {
		t := tileBySig(m.Sig)

		// V1 网格对齐：模块必须落在 0.30m 网格与半层/整层标高上
		if !gridAligned(m.Origin) || !gridAligned(m.Z) || !gridAligned(m.W) || !gridAligned(m.H) {
			issues = append(issues, issueOf(w.Name, m.ID, "V1-网格对齐",
				fmt.Sprintf("模块坐标偏离基础网格 (x=%.3f,z=%.3f,w=%.3f,h=%.3f)", m.Origin, m.Z, m.W, m.H)))
		}
		if !near(m.W, t.W) || !near(m.H, t.H) {
			issues = append(issues, issueOf(w.Name, m.ID, "V1-目录尺寸",
				fmt.Sprintf("实际 %.2fx%.2f 与目录 %s %.2fx%.2f 不符", m.W, m.H, t.Sig, t.W, t.H)))
		}
		if m.Bay == 0 && m.Kind != KindCorner {
			issues = append(issues, issueOf(w.Name, m.ID, "V4-转角规则", "转角开间必须使用实体转角模块 CR"))
		}
		if m.Bay == 1 && m.H == halfH {
			issues = append(issues, issueOf(w.Name, m.ID, "V4-转角规则", "转角相邻开间禁止使用半高模块"))
		}

		gridBays[m.Bay][m.Row] = m.Sig
		if m.H == floorH {
			gridBays[m.Bay][m.Row+1] = m.Sig
		}

		// V2 窗口绝对不得穿过楼板
		for _, win := range m.Windows {
			for _, slab := range b.SlabBands {
				if rectsOverlap(win, slab) {
					issues = append(issues, issueOf(w.Name, m.ID, "V2-窗口穿楼板",
						fmt.Sprintf("窗洞 z[%.2f,%.2f] 与楼板 z[%.2f,%.2f] 相交",
							win.Z1, win.Z2, slab.Z1, slab.Z2)))
				}
			}
		}
	}

	// V1 覆盖连续性：每个网格单元必须被恰好一个模块占据
	for bay := 0; bay < w.Bays; bay++ {
		for row := 0; row < b.Floors*2; row++ {
			if gridBays[bay][row] == "" {
				issues = append(issues, issueOf(w.Name, "", "V1-网格覆盖",
					fmt.Sprintf("开间 %d 行 %d 存在空缺", bay, row)))
			}
		}
	}

	// V3 重复规则校验（兜底若打破规则需如实报告）
	issues = append(issues, checkRepetition(w.Name, gridBays)...)
	return issues
}

func gridAligned(v float64) bool {
	return near(v/gridUnit, float64(int(v/gridUnit+0.5)))
}

func rectsOverlap(a, c Rect) bool {
	return a.X1 < c.X2-eps && a.X2 > c.X1+eps &&
		a.Z1 < c.Z2-eps && a.Z2 > c.Z1+eps
}

func checkRepetition(wall string, grid [][]string) []Issue {
	var issues []Issue
	bays, rows := len(grid), len(grid[0])
	for b := 0; b < bays; b++ {
		for r := 0; r < rows; r++ {
			sig := grid[b][r]
			// R1 水平三连（转角柱所在列豁免）
			if b > 0 && b >= 2 && grid[b-1][r] == sig && grid[b-2][r] == sig {
				issues = append(issues, issueOf(wall, "", "R1-水平三连",
					fmt.Sprintf("开间 %d 行 %d 出现三个连续 %s", b, r, sig)))
			}
		}
	}
	// R2 垂直三连：按楼层检查，仅约束整高模块；转角开间为通高结构件，豁免
	floors := rows / 2
	for b := 1; b < bays; b++ {
		for f := 2; f < floors; f++ {
			sig := grid[b][2*f]
			prev1, prev2 := grid[b][2*(f-1)], grid[b][2*(f-2)]
			if isHalf(sig) || isHalf(prev1) || isHalf(prev2) {
				continue
			}
			if sig == prev1 && sig == prev2 {
				issues = append(issues, issueOf(wall, "", "R2-垂直三连",
					fmt.Sprintf("开间 %d 楼层 F%d-F%d 出现三个连续 %s", b, f-1, f+1, sig)))
			}
		}
	}
	return issues
}

func issueOf(wall, module, rule, msg string) Issue {
	return Issue{Wall: wall, Module: module, Rule: rule, Message: msg}
}
