package cli

import (
	"fmt"
	"strings"

	"pfmtool/hdrcompare"
)

func renderReport(cases []Case, final hdrcompare.Report) string {
	var b strings.Builder
	b.WriteString("PFM HDR orientation/endianness recovery report\n")
	b.WriteString("Comparison uses raw float32 values and NaN positions; no clamp is applied.\n\n")
	for _, c := range cases {
		fmt.Fprintf(&b, "case %s\n", c.Name)
		fmt.Fprintf(&b, "  header little-endian=%-5v  chosen little-endian=%-5v  endiannessFlipped=%v (scores header=%.3f swapped=%.3f)\n",
			c.Diagnostics.HeaderLittleEndian, c.Diagnostics.ChosenLittleEndian,
			c.Diagnostics.EndiannessFlipped, c.Diagnostics.HeaderEndianScore,
			c.Diagnostics.SwappedEndianScore)
		fmt.Fprintf(&b, "  rowsFlipped=%v\n", c.Diagnostics.FlippedVertically)
		fmt.Fprintf(&b, "  naive(trust header) mismatchChannels=%d highlightsKept=%t nanPreserved=%t\n",
			c.NaiveReport.MismatchCount, c.NaiveReport.HighlightsKept, c.NaiveReport.NaNPreserved)
		fmt.Fprintf(&b, "  auto recovered        mismatchChannels=%d highlightsKept=%t nanPreserved=%t\n",
			c.AutoReport.MismatchCount, c.AutoReport.HighlightsKept, c.AutoReport.NaNPreserved)
		for _, m := range c.AutoReport.Mismatches {
			fmt.Fprintf(&b, "    mismatch (%d,%d)c%d want=%v got=%v\n", m.X, m.Y, m.Channel, m.Want, m.Got)
		}
		b.WriteByte('\n')
	}
	b.WriteString("final fixed PFM re-read verification\n")
	b.WriteString(final.String())
	b.WriteByte('\n')
	return b.String()
}
