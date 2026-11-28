package main

import (
	"fmt"
	"strings"
)

// buildReport 生成文本版拼装与校验报告
func buildReport(b *Building, issues []Issue) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "模块化立面随机拼装报告\n")
	fmt.Fprintf(&sb, "========================================\n")
	fmt.Fprintf(&sb, "随机种子: %d（同种子可完全复现）\n", b.Seed)
	fmt.Fprintf(&sb, "楼层数: %d  总高度: %.2fm  层高: %.2fm  楼板厚: %.2fm\n",
		b.Floors, b.TotalH, floorH, slabT)
	fmt.Fprintf(&sb, "基础网格: %.2fm  开间宽: %.2fm\n\n", gridUnit, bayW)

	writeWallReport(&sb, b.Front, b.Floors)
	writeWallReport(&sb, b.Side, b.Floors)

	fmt.Fprintf(&sb, "\n硬约束校验 (V1 网格 / V2 窗不穿楼板 / R1 R2 重复规则 / V4 转角)\n")
	fmt.Fprintf(&sb, "----------------------------------------\n")
	if len(issues) == 0 {
		fmt.Fprintf(&sb, "全部通过，无窗洞穿过楼板，无错位模块。\n")
	} else {
		for _, is := range issues {
			fmt.Fprintf(&sb, "异常: %s\n", is.String())
		}
	}

	fmt.Fprintf(&sb, "\n型号图例\n")
	fmt.Fprintf(&sb, "----------------------------------------\n")
	fmt.Fprintf(&sb, "FW/FN 全高窗模块(宽窗/窄窗) | FS/FR 全高实心(平板/肋板)\n")
	fmt.Fprintf(&sb, "HW/HN 半高窗模块 | HS/HR 半高实心 | CR 转角实体模块\n")
	fmt.Fprintf(&sb, "TR 高低差过渡件\n")
	return sb.String()
}

func writeWallReport(sb *strings.Builder, w *Wall, floors int) {
	fmt.Fprintf(sb, "%s（%d 开间 × %d 层，宽 %.2fm）\n",
		w.Label, w.Bays, floors, float64(w.Bays)*bayW)

	counts := map[string]int{}
	for _, m := range w.Modules {
		counts[m.Sig]++
	}
	parts := make([]string, 0, len(counts))
	for _, sig := range []string{"FW", "FN", "FS", "FR", "HW", "HN", "HS", "HR", "CR"} {
		if counts[sig] > 0 {
			parts = append(parts, fmt.Sprintf("%s×%d", sig, counts[sig]))
		}
	}
	fmt.Fprintf(sb, "模块统计: %s，合计 %d 件\n", strings.Join(parts, " / "), len(w.Modules))
	fmt.Fprintf(sb, "重复规则: 拒绝 %d 次，兜底 %d 次，过渡件 %d 件\n",
		w.Rejections, w.Fallbacks, len(w.Transitions))

	// 网格签名矩阵（每格一个型号，直观检查楼层线对齐）
	rows := floors * 2
	grid := make([][]string, w.Bays)
	for i := range grid {
		grid[i] = make([]string, rows)
	}
	for _, m := range w.Modules {
		grid[m.Bay][m.Row] = m.Sig
		if m.H == floorH {
			grid[m.Bay][m.Row+1] = m.Sig
		}
	}
	sb.WriteString("网格矩阵（行=半层，自下而上；列=开间，左为转角）:\n")
	for r := rows - 1; r >= 0; r-- {
		fmt.Fprintf(sb, "  R%02d |", r)
		for bay := 0; bay < w.Bays; bay++ {
			sig := grid[bay][r]
			if sig == "" {
				sig = " --"
			}
			fmt.Fprintf(sb, " %3s", sig)
		}
		sb.WriteString("\n")
	}

	if len(w.Transitions) > 0 {
		sb.WriteString("过渡件清单:\n")
		for _, tr := range w.Transitions {
			fmt.Fprintf(sb, "  %s @x=%.2fm z=%.2fm — %s\n", tr.ID, tr.SeamX, tr.Z, tr.Note)
		}
	}
	sb.WriteString("\n")
}
