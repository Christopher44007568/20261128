package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"vtexcache/internal/vtex"
)

type audit struct {
	ParentFallbackBeforeArrival bool     `json:"parent_fallback_before_arrival"`
	FallbackAncestorOnly        bool     `json:"fallback_ancestor_only"`
	NoStalePageForNewUV         bool     `json:"no_stale_page_for_new_uv"`
	NewPagesExactAfterArrival   bool     `json:"new_pages_exact_after_arrival"`
	OnlyZeroRefEvictions        bool     `json:"only_zero_ref_evictions"`
	ResidentWithinCapacity      bool     `json:"resident_within_capacity"`
	RetiredLeavesEvicted        bool     `json:"retired_leaves_evicted"`
	Details                     []string `json:"details"`
}

func (a audit) Passed() bool {
	return a.ParentFallbackBeforeArrival &&
		a.FallbackAncestorOnly &&
		a.NoStalePageForNewUV &&
		a.NewPagesExactAfterArrival &&
		a.OnlyZeroRefEvictions &&
		a.ResidentWithinCapacity &&
		a.RetiredLeavesEvicted
}

func (a audit) Summary() string {
	passed := 0
	all := []bool{
		a.ParentFallbackBeforeArrival,
		a.FallbackAncestorOnly,
		a.NoStalePageForNewUV,
		a.NewPagesExactAfterArrival,
		a.OnlyZeroRefEvictions,
		a.ResidentWithinCapacity,
		a.RetiredLeavesEvicted,
	}
	for _, ok := range all {
		if ok {
			passed++
		}
	}
	return fmt.Sprintf("%d/%d checks pass", passed, len(all))
}

func buildAudit(
	tex vtex.Texture,
	cache *vtex.Cache,
	infos []vtex.SceneInfo,
	reports []vtex.FrameReport,
) audit {
	var result audit
	if len(infos) < 3 || len(reports) < 3 {
		result.Details = append(result.Details, "expected three frame reports")
		return result
	}

	result.ParentFallbackBeforeArrival = reports[1].FallbackCount() > 0 &&
		reports[1].MissCount() > 0 && reports[1].PendingBytes > 0
	result.FallbackAncestorOnly = true
	result.NoStalePageForNewUV = true

	oldLeaves := make(map[vtex.Key]bool)
	finalLeaves := make(map[vtex.Key]bool)
	for _, use := range infos[0].Pages {
		oldLeaves[use.Requested] = true
	}
	for _, use := range infos[2].Pages {
		finalLeaves[use.Requested] = true
	}
	for frame, info := range infos {
		current := make(map[vtex.Key]bool)
		for _, use := range info.Pages {
			current[use.Requested] = true
		}
		for _, use := range info.Pages {
			if use.Outcome == vtex.MissFallback {
				if !isAncestor(use.Requested, use.Used) {
					result.FallbackAncestorOnly = false
					result.Details = append(result.Details,
						fmt.Sprintf("frame %d fallback %s -> %s is not an ancestor",
							frame, use.Requested, use.Used))
				}
			}
			if use.Used.Mip == use.Requested.Mip && use.Used != use.Requested {
				result.NoStalePageForNewUV = false
				result.Details = append(result.Details,
					fmt.Sprintf("frame %d requested %s but sampled old same-mip page %s",
						frame, use.Requested, use.Used))
			}
			if frame > 0 && oldLeaves[use.Used] && !current[use.Used] {
				result.NoStalePageForNewUV = false
				result.Details = append(result.Details,
					fmt.Sprintf("frame %d sampled retired page %s for a new UV",
						frame, use.Used))
			}
		}
	}

	result.NewPagesExactAfterArrival = reports[2].HitCount() == len(reports[2].Requests) &&
		reports[2].FallbackCount() == 0 && reports[2].PendingBytes == 0
	result.OnlyZeroRefEvictions = true
	for _, eviction := range cache.Evictions() {
		if eviction.RefCount != 0 {
			result.OnlyZeroRefEvictions = false
			result.Details = append(result.Details,
				fmt.Sprintf("page %s evicted with %d refs", eviction.Key, eviction.RefCount))
		}
	}

	result.ResidentWithinCapacity = true
	for _, report := range reports {
		if report.ResidentBytes > cache.CapacityBytes() {
			result.ResidentWithinCapacity = false
			result.Details = append(result.Details,
				fmt.Sprintf("frame %d resident %d exceeds capacity %d",
					report.Frame, report.ResidentBytes, cache.CapacityBytes()))
		}
	}

	result.RetiredLeavesEvicted = true
	retired := 0
	for key := range oldLeaves {
		if finalLeaves[key] {
			continue
		}
		retired++
		hist := cache.History(key)
		if cache.IsResident(key) || hist.EvictCount == 0 {
			result.RetiredLeavesEvicted = false
			result.Details = append(result.Details,
				fmt.Sprintf("retired page %s resident=%t evict_count=%d",
					key, cache.IsResident(key), hist.EvictCount))
		}
	}
	result.Details = append(result.Details,
		fmt.Sprintf("retired leaves=%d evictions=%d page_size=%dKB",
			retired, len(cache.Evictions()), tex.PageBytes()/1024))
	return result
}

func isAncestor(requested, used vtex.Key) bool {
	for _, ancestor := range requested.Ancestors() {
		if ancestor == used {
			return true
		}
	}
	return false
}

type frameTelemetry struct {
	Frame             int                 `json:"frame"`
	Label             string              `json:"label"`
	Camera            cameraTelemetry     `json:"camera"`
	Requests          []string            `json:"requests"`
	Hits              []string            `json:"hits"`
	Misses            []string            `json:"misses"`
	Fallbacks         []fallbackTelemetry `json:"fallbacks"`
	Evictions         []string            `json:"evictions"`
	ResidentBytes     int                 `json:"resident_bytes"`
	PendingBytes      int                 `json:"pending_bytes"`
	ReferencedPages   int                 `json:"referenced_pages"`
	UnreferencedPages int                 `json:"unreferenced_pages"`
}

type cameraTelemetry struct {
	CenterU float64 `json:"center_u"`
	CenterV float64 `json:"center_v"`
	Width   float64 `json:"width"`
	Height  float64 `json:"height"`
	Name    string  `json:"name"`
}

type fallbackTelemetry struct {
	Requested string `json:"requested"`
	Used      string `json:"used"`
	Mip       int    `json:"mip"`
}

type residencyTelemetry struct {
	Frame int                 `json:"frame"`
	Label string              `json:"label"`
	Cells []residencyCellInfo `json:"cells"`
}

type residencyCellInfo struct {
	Key       string `json:"key"`
	State     string `json:"state"`
	Refs      int    `json:"refs"`
	Pinned    bool   `json:"pinned"`
	Loads     int    `json:"loads"`
	Evictions int    `json:"evictions"`
	LoadedAt  int    `json:"loaded_at_frame"`
	EvictedAt int    `json:"evicted_at_frame"`
}

type telemetryFile struct {
	Schema        int                  `json:"schema"`
	Texture       textureTelemetry     `json:"texture"`
	CapacityBytes int                  `json:"capacity_bytes"`
	PageBytes     int                  `json:"page_bytes"`
	Frames        []frameTelemetry     `json:"frames"`
	Residency     []residencyTelemetry `json:"residency"`
	Evictions     []evictionTelemetry  `json:"evictions"`
	Audit         audit                `json:"audit"`
}

type textureTelemetry struct {
	PagesX   int `json:"pages_x"`
	PagesY   int `json:"pages_y"`
	PageSize int `json:"page_size"`
	MaxMip   int `json:"max_mip"`
}

type evictionTelemetry struct {
	Frame          int    `json:"frame"`
	Key            string `json:"key"`
	Bytes          int    `json:"bytes"`
	RefCount       int    `json:"ref_count"`
	LastTouchFrame int    `json:"last_touch_frame"`
}

func writeTelemetry(
	outDir string,
	tex vtex.Texture,
	cache *vtex.Cache,
	infos []vtex.SceneInfo,
	reports []vtex.FrameReport,
	residency []vtex.ResidencyFrame,
	audit audit,
) error {
	payload := telemetryFile{
		Schema: 1,
		Texture: textureTelemetry{
			PagesX: tex.PagesX, PagesY: tex.PagesY,
			PageSize: tex.PageSize, MaxMip: vtex.MaxMip,
		},
		CapacityBytes: cache.CapacityBytes(),
		PageBytes:     tex.PageBytes(),
		Audit:         audit,
	}
	for i, report := range reports {
		info := infos[i]
		frame := frameTelemetry{
			Frame:             report.Frame,
			Label:             report.Label,
			Camera:            cameraTelemetry{info.Camera.CenterU, info.Camera.CenterV, info.Camera.Width, info.Camera.Height, info.Camera.Name},
			Requests:          keyStrings(report.Requests),
			Hits:              keyStrings(report.Hits),
			Misses:            keyStrings(report.Misses),
			Fallbacks:         make([]fallbackTelemetry, 0, len(report.Fallbacks)),
			Evictions:         keyStrings(report.Evictions),
			ResidentBytes:     report.ResidentBytes,
			PendingBytes:      report.PendingBytes,
			ReferencedPages:   report.ReferencedPages,
			UnreferencedPages: report.UnreferencedPages,
		}
		for _, fallback := range report.Fallbacks {
			frame.Fallbacks = append(frame.Fallbacks, fallbackTelemetry{
				Requested: fallback.Requested.String(),
				Used:      fallback.Used.String(),
				Mip:       fallback.Used.Mip,
			})
		}
		payload.Frames = append(payload.Frames, frame)
	}
	for _, snap := range residency {
		row := residencyTelemetry{Frame: snap.Frame, Label: snap.Label}
		for _, view := range snap.Views {
			row.Cells = append(row.Cells, residencyCellInfo{
				Key:       view.Key.String(),
				State:     string(view.State),
				Refs:      view.Refs,
				Pinned:    view.Pinned,
				Loads:     view.LoadCount,
				Evictions: view.EvictCount,
				LoadedAt:  view.LoadedFrame,
				EvictedAt: view.LastEvictedFrame,
			})
		}
		payload.Residency = append(payload.Residency, row)
	}
	for _, eviction := range cache.Evictions() {
		payload.Evictions = append(payload.Evictions, evictionTelemetry{
			Frame: eviction.Frame, Key: eviction.Key.String(), Bytes: eviction.Bytes,
			RefCount: eviction.RefCount, LastTouchFrame: eviction.LastTouchFrame,
		})
	}

	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, "telemetry.json"), append(raw, '\n'), 0o644); err != nil {
		return err
	}
	if err := writeEventsCSV(filepath.Join(outDir, "events.csv"), cache.Events()); err != nil {
		return err
	}
	return writeSamplesCSV(filepath.Join(outDir, "memory_samples.csv"), cache.Samples())
}

func writeEventsCSV(path string, events []vtex.Event) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	defer writer.Flush()
	if err := writer.Write([]string{
		"seq", "frame", "kind", "key", "detail", "resident_bytes", "pending_bytes",
	}); err != nil {
		return err
	}
	for _, event := range events {
		row := []string{
			strconv.Itoa(event.Seq), strconv.Itoa(event.Frame), event.Kind,
			event.Key.String(), event.Detail,
			strconv.Itoa(event.ResidentBytes), strconv.Itoa(event.PendingBytes),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	return writer.Error()
}

func writeSamplesCSV(path string, samples []vtex.Sample) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	defer writer.Flush()
	if err := writer.Write([]string{
		"seq", "frame", "label", "resident_bytes", "pending_bytes",
		"referenced_bytes", "unreferenced_bytes", "pinned_bytes",
		"resident_pages", "pending_pages",
	}); err != nil {
		return err
	}
	for _, sample := range samples {
		row := []string{
			strconv.Itoa(sample.Seq), strconv.Itoa(sample.Frame), sample.Label,
			strconv.Itoa(sample.ResidentBytes), strconv.Itoa(sample.PendingBytes),
			strconv.Itoa(sample.ReferencedBytes), strconv.Itoa(sample.UnreferencedBytes),
			strconv.Itoa(sample.PinnedBytes), strconv.Itoa(sample.ResidentPages),
			strconv.Itoa(sample.PendingPages),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	return writer.Error()
}

func keyStrings(keys []vtex.Key) []string {
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		out = append(out, key.String())
	}
	return out
}
