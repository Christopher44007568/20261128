package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

func writeCSV(path string, res *Result) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()

	header := []string{"frame", "gen", "naive_flicker", "naive_ref_error",
		"naive_fallback_px", "naive_resident", "naive_loading",
		"cached_flicker", "cached_ref_error", "cached_fallback_px",
		"cached_resident", "cached_loading", "switch_flicker"}
	if err := w.Write(header); err != nil {
		return err
	}
	for _, m := range res.Metrics {
		row := []string{
			strconv.Itoa(m.Frame), strconv.Itoa(m.Gen),
			strconv.Itoa(m.NaiveFlicker), strconv.Itoa(m.NaiveRefError),
			strconv.Itoa(m.NaiveFallbackPx), strconv.Itoa(m.NaiveResident),
			strconv.Itoa(m.NaiveLoading),
			strconv.Itoa(m.CachedFlicker), strconv.Itoa(m.CachedRefError),
			strconv.Itoa(m.CachedFallbackPx), strconv.Itoa(m.CachedResident),
			strconv.Itoa(m.CachedLoading), strconv.Itoa(m.SwitchFlicker),
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	return nil
}

func writeSummary(path string, results []*Result) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	for _, res := range results {
		fmt.Fprintf(f, "## scenario: %s\n\n", res.Scenario)
		fmt.Fprintln(f, "Virtual shadow paging simulation")
		fmt.Fprintf(f, "frames=%d pool=%d levels=%d tile=%d world=%d view=%dpx\n\n",
			res.Frames, poolSlots, levels, tileBase, worldPx, viewPx)
		writeStrategyBlock(f, "naive (immediate release)", res.NaiveCounters, res, false)
		writeStrategyBlock(f, "cached (cache + conservative residency + fallback)", res.CachedCounters, res, true)
		writeAggregate(f, res)
		fmt.Fprintln(f, "\ncorrectness: stale light pages are keyed by generation and")
		fmt.Fprintln(f, "invalidated on switch, so cross-light reuse is structurally impossible;")
		fmt.Fprintln(f, "conservative coarse pages are strict coverage supersets of fine pages.")
		fmt.Fprintln(f)
	}
	return nil
}

func writeStrategyBlock(f *os.File, name string, c *Counters, res *Result, cached bool) {
	fmt.Fprintf(f, "%s\n", name)
	fmt.Fprintf(f, "  uploads=%d cache_hits=%d slot_evictions=%d content_evictions=%d\n",
		c.Uploads, c.CacheHits, c.SlotEvictions, c.ContentEvictions)
	fmt.Fprintf(f, "  immediate_releases=%d stale_reuse_blocked=%d alloc_stalls=%d\n",
		c.ImmediateReleases, c.StaleReuseBlocked, c.AllocStalls)
	fmt.Fprintf(f, "  fallback_samples=%d low_model_samples=%d fallback_by_level=%v\n",
		sumMap(c.FallbackByLevel)+c.LowModelSamples, c.LowModelSamples, c.FallbackByLevel)

	var peakF, meanF, peakE, meanE, peakFB, meanFB, switchF int
	n := len(res.Metrics)
	for _, m := range res.Metrics {
		if cached {
			peakF = maxInt(peakF, m.CachedFlicker)
			meanF += m.CachedFlicker
			peakE = maxInt(peakE, m.CachedRefError)
			meanE += m.CachedRefError
			peakFB = maxInt(peakFB, m.CachedFallbackPx)
			meanFB += m.CachedFallbackPx
		} else {
			peakF = maxInt(peakF, m.NaiveFlicker)
			meanF += m.NaiveFlicker
			peakE = maxInt(peakE, m.NaiveRefError)
			meanE += m.NaiveRefError
			peakFB = maxInt(peakFB, m.NaiveFallbackPx)
			meanFB += m.NaiveFallbackPx
		}
		switchF += m.SwitchFlicker
	}
	fmt.Fprintf(f, "  flicker_peak_px=%d flicker_mean=%.4f switch_flicker=%d\n",
		peakF, float64(meanF)/float64(n), switchF)
	fmt.Fprintf(f, "  ref_error_peak=%d ref_error_mean=%.2f fallback_peak_px=%d\n\n",
		peakE, float64(meanE)/float64(n), peakFB)
	fmt.Fprintf(f, "  fallback_mean_px=%.1f\n\n", float64(meanFB)/float64(n))
}

func writeAggregate(f *os.File, res *Result) {
	var nF, cF, nE, cE, nFB, cFB int
	for _, m := range res.Metrics {
		nF += m.NaiveFlicker
		cF += m.CachedFlicker
		nE += m.NaiveRefError
		cE += m.CachedRefError
		nFB += m.NaiveFallbackPx
		cFB += m.CachedFallbackPx
	}
	redF := pctReduction(nF, cF)
	redE := pctReduction(nE, cE)
	redFB := pctReduction(nFB, cFB)
	fmt.Fprintf(f, "reduction: flicker %.1f%%  ref_error %.1f%%  fallback_px %.1f%%\n\n",
		redF, redE, redFB)
}

func pctReduction(before, after int) float64 {
	if before == 0 {
		return 0
	}
	return 100 * float64(before-after) / float64(before)
}

func sumMap(m map[int]int) int {
	t := 0
	for _, v := range m {
		t += v
	}
	return t
}

func ensureDir(path string) error {
	return os.MkdirAll(path, 0o755)
}

func join(parts ...string) string { return filepath.Join(parts...) }
