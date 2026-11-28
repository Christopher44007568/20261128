package report

import (
	"bytes"
	"html/template"
	"io"
	"sort"

	"frustumdiag/internal/sim"
)

type htmlData struct {
	Params       sim.Params
	ObjectCount  int
	OverlaySVG   template.HTML
	PathSVG      template.HTML
	FrameSVG     template.HTML
	WorstFrame   int
	NaiveEvents  int
	ConsEvents   int
	ConsExtra    int
	NaiveAvgHole float64
	ConsAvgHole  float64
	NaivePeak    float64
	ConsPeak     float64
	TopErrors    []errorRow
}

type errorRow struct {
	Name       string
	Count      int
	FirstFrame int
	LastFrame  int
	Plane      string
}

// WriteHTML renders a standalone diagnostic page with inline SVG.
func WriteHTML(w io.Writer, r sim.Result) error {
	overlay := &bytes.Buffer{}
	if err := WriteOverlayChart(overlay, r); err != nil {
		return err
	}
	pathSVG := &bytes.Buffer{}
	if err := WritePathChart(pathSVG, r); err != nil {
		return err
	}
	worst := WorstNaiveFrame(r)
	frameSVG := &bytes.Buffer{}
	if err := WriteFrameView(frameSVG, r, worst); err != nil {
		return err
	}

	data := htmlData{
		Params:      r.Params,
		ObjectCount: len(r.Objects),
		OverlaySVG:  template.HTML(overlay.String()),
		PathSVG:     template.HTML(pathSVG.String()),
		FrameSVG:    template.HTML(frameSVG.String()),
		WorstFrame:  worst,
		TopErrors:   aggregateErrors(r),
	}
	for _, f := range r.Frames {
		data.NaiveEvents += f.Naive.FalseCulled
		data.ConsEvents += f.Conservative.FalseCulled
		data.ConsExtra += f.Conservative.ExtraKept
		data.NaiveAvgHole += f.Naive.HoleCoverage
		data.ConsAvgHole += f.Conservative.HoleCoverage
		data.NaivePeak = max(data.NaivePeak, f.Naive.HoleCoverage)
		data.ConsPeak = max(data.ConsPeak, f.Conservative.HoleCoverage)
	}
	n := float64(len(r.Frames))
	data.NaiveAvgHole /= n
	data.ConsAvgHole /= n

	tmpl := template.Must(template.New("report").Parse(htmlTemplate))
	return tmpl.Execute(w, data)
}

func aggregateErrors(r sim.Result) []errorRow {
	type acc struct {
		count, first, last int
		plane              string
	}
	rows := map[int]*acc{}
	for _, e := range r.Events {
		if e.Strategy != sim.Naive {
			continue
		}
		a := rows[e.ObjectID]
		if a == nil {
			a = &acc{first: e.Frame, last: e.Frame, plane: e.Plane}
			rows[e.ObjectID] = a
		}
		a.count++
		if e.Frame < a.first {
			a.first = e.Frame
		}
		if e.Frame > a.last {
			a.last = e.Frame
		}
	}
	out := make([]errorRow, 0, len(rows))
	for id, a := range rows {
		out = append(out, errorRow{
			Name:       r.Objects[id].Name,
			Count:      a.count,
			FirstFrame: a.first,
			LastFrame:  a.last,
			Plane:      a.plane,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].FirstFrame < out[j].FirstFrame
	})
	if len(out) > 25 {
		out = out[:25]
	}
	return out
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Frustum Culling Diagnostic</title>
<style>
body { background:#0d1117; color:#c9d1d9; font-family:Verdana, sans-serif; margin:24px; }
h1,h2 { color:#e6edf3; }
.cards { display:flex; gap:16px; flex-wrap:wrap; margin:16px 0; }
.card { background:#161b22; border:1px solid #30363d; border-radius:8px; padding:14px 18px; min-width:180px; }
.card .value { font-size:26px; font-weight:bold; }
.bad { color:#f85149; } .good { color:#3fb950; } .muted { color:#8b949e; }
svg { background:#0d1117; border:1px solid #30363d; border-radius:8px; max-width:100%; height:auto; }
table { border-collapse:collapse; width:100%; background:#161b22; }
th,td { border:1px solid #30363d; padding:6px 10px; text-align:left; font-size:13px; }
th { background:#21262d; }
.note { background:#161b22; border-left:4px solid #f85149; padding:10px 14px; margin:12px 0; }
</style>
</head>
<body>
<h1>Frustum Culling Diagnostic</h1>
<p class="muted">{{.Params.Frames}} frames · {{.ObjectCount}} candidate objects · {{.Params.GridCols}}x{{.Params.GridRows}} coverage grid · guard margin {{.Params.GuardMargin}}</p>
<div class="note">The naive center test hides more objects (lower cull count) but leaves screen holes. The conservative AABB test retains boundary boxes and eliminates those holes; total cull count alone is not a valid success metric.</div>
<div class="cards">
  <div class="card"><div class="muted">Naive false-cull events</div><div class="value bad">{{.NaiveEvents}}</div></div>
  <div class="card"><div class="muted">Naive avg / peak hole</div><div class="value bad">{{printf "%.3f" .NaiveAvgHole}} / {{printf "%.3f" .NaivePeak}}</div></div>
  <div class="card"><div class="muted">Conservative false-culls</div><div class="value good">{{.ConsEvents}}</div></div>
  <div class="card"><div class="muted">Conservative extra-retained (boundary)</div><div class="value">{{.ConsExtra}}</div></div>
  <div class="card"><div class="muted">Conservative avg / peak hole</div><div class="value good">{{printf "%.3f" .ConsAvgHole}} / {{printf "%.3f" .ConsPeak}}</div></div>
</div>
<h2>Per-frame overlay</h2>
{{.OverlaySVG}}
<h2>Camera path continuity</h2>
{{.PathSVG}}
<h2>Worst-frame screen coverage (frame {{.WorstFrame}})</h2>
{{.FrameSVG}}
<h2>Top error objects</h2>
<table>
<tr><th>Object</th><th>False-cull frames</th><th>First</th><th>Last</th><th>First violating plane</th></tr>
{{range .TopErrors}}
<tr><td>{{.Name}}</td><td>{{.Count}}</td><td>{{.FirstFrame}}</td><td>{{.LastFrame}}</td><td>{{.Plane}}</td></tr>
{{end}}
</table>
</body>
</html>`
