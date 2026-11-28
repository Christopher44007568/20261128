package main

import "time"

// BatchDetail records what one merged draw call contains.
type BatchDetail struct {
	Index     int   `json:"index"`
	Material  int   `json:"material"`
	Instances []int `json:"instances"`
	Triangles int   `json:"triangles"`
}

// CullReport documents inclusive frustum culling behavior.
type CullReport struct {
	InputCount        int   `json:"inputCount"`
	KeptCount         int   `json:"keptCount"`
	CulledCount       int   `json:"culledCount"`
	StrictCullKept    int   `json:"strictExclusiveCullKept"`
	StrictCullDropped int   `json:"strictExclusiveCullDropped"`
	EdgeObjectsKept   []int `json:"edgeObjectsKept"`
	CulledIDs         []int `json:"culledIds"`
}

// Report is the full machine-readable optimization evidence.
type Report struct {
	Version      string        `json:"version"`
	GeneratedAt  string        `json:"generatedAt"`
	Scene        SceneInfo     `json:"scene"`
	Before       FrameStats    `json:"before"`
	After        FrameStats    `json:"after"`
	Unsafe       *FrameStats   `json:"unsafe,omitempty"`
	Optimization OptInfo       `json:"optimization"`
	Batches      []BatchDetail `json:"batches"`
	Culling      CullReport    `json:"culling"`
}

// SceneInfo summarizes input scale.
type SceneInfo struct {
	Width     int `json:"width"`
	Height    int `json:"height"`
	Instances int `json:"instances"`
	Materials int `json:"materials"`
	Triangles int `json:"triangles"`
}

// OptInfo combines draw-call reduction and the visual-quality gate.
type OptInfo struct {
	DrawCallsBefore      int           `json:"drawCallsBefore"`
	DrawCallsAfter       int           `json:"drawCallsAfter"`
	DrawCallReduction    int           `json:"drawCallReduction"`
	DrawCallReductionPct float64       `json:"drawCallReductionPercent"`
	Accepted             bool          `json:"accepted"`
	Reasons              []string      `json:"reasons"`
	QualityPolicy        QualityPolicy `json:"qualityPolicy"`
	Quality              Quality       `json:"quality"`
	UnsafeQuality        *Quality      `json:"unsafeQuality,omitempty"`
}

func batchDetails(batches []Batch, meshes map[string]Mesh) []BatchDetail {
	details := make([]BatchDetail, 0, len(batches))
	for i, batch := range batches {
		ids := make([]int, 0, len(batch.Instances))
		tris := 0
		for _, inst := range batch.Instances {
			ids = append(ids, inst.ID)
			tris += len(meshes[inst.Mesh].Tris)
		}
		details = append(details, BatchDetail{
			Index: i, Material: batch.Material, Instances: ids, Triangles: tris,
		})
	}
	return details
}

func newReport(scene SceneInfo, before, after FrameStats, unsafeStats *FrameStats,
	q Quality, unsafeQ *Quality, policy QualityPolicy, accepted bool, reasons []string,
	batches []Batch, meshes map[string]Mesh, culling CullReport) Report {
	reduction := before.DrawCalls - after.DrawCalls
	pct := 0.0
	if before.DrawCalls > 0 {
		pct = float64(reduction) / float64(before.DrawCalls) * 100
	}
	return Report{
		Version:     "1.0.0",
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Scene:       scene,
		Before:      before,
		After:       after,
		Unsafe:      unsafeStats,
		Optimization: OptInfo{
			DrawCallsBefore:      before.DrawCalls,
			DrawCallsAfter:       after.DrawCalls,
			DrawCallReduction:    reduction,
			DrawCallReductionPct: pct,
			Accepted:             accepted,
			Reasons:              reasons,
			QualityPolicy:        policy,
			Quality:              q,
			UnsafeQuality:        unsafeQ,
		},
		Batches: batchDetails(batches, meshes),
		Culling: culling,
	}
}
