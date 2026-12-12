//go:build f28lab

package main

// F28 planner (research prototype): pure functions from a calibration (zeros3.calibration/v0), workload facts
// and a profile to a legal plan. Frozen with the evaluation rules (testing-harnesses/audits/F28/FROZEN.md)
// before any held-out run. Prices and profiles are the frozen ones; nothing here reads the held-out sets.

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

// Prices (frozen): $0.04 per CPU-hour, $0.08 per GiB-month of allocated bytes.
const (
	f28CPUPerS     = 0.04 / 3600
	f28GiBMonth    = 0.08
	f28GiB         = float64(1 << 30)
	f28MaxGain     = 0.9 // no pack saves more than this; a threshold above it means "off"
	f28RangeRecord = 64 << 10
)

// f28Profile is a workload class: reads per GiB-day of retained data, horizon, and a tail constraint
// (compressed 4 KiB range p99 at most P99Factor times raw; 0 = none).
type f28Profile struct {
	Name         string
	OpsPerGiBDay float64
	Days         float64
	P99Factor    float64
}

var f28Profiles = map[string]f28Profile{
	"storage":  {"storage", 100, 365, 0},
	"balanced": {"balanced", 1e5, 90, 0},
	"latency":  {"latency", 1e7, 30, 1.5},
}

func f28LoadCalib(path string) (*f28Calib, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c f28Calib
	return &c, json.Unmarshal(b, &c)
}

func (c *f28Calib) fit(name, class string) *f28Fit {
	for i := range c.Fits {
		if c.Fits[i].Name == name && (class == "" || c.Fits[i].Class == class) {
			return &c.Fits[i]
		}
	}
	return nil
}

func (c *f28Calib) dist(name string) *f28Dist {
	for i := range c.Dists {
		if c.Dists[i].Name == name {
			return &c.Dists[i]
		}
	}
	return nil
}

// f28RawDecision is the planner's admission rule for online recompression of fully raw packs.
// A pack of saving fraction g pays back when storage saved over the horizon exceeds the encode CPU plus the
// extra decode CPU its reads incur: g > theta* = (c*enc + c*dread*R) / (s*H), all per stored byte, where
// enc is the calibrated DEFLATE slope (text class, conservative: slowest compressible class is binary),
// dread the calibrated inflate cost of the record a 4 KiB range decodes (one CDC chunk) and R the
// profile's range reads per stored byte over the horizon. The tail rule turns it off when the predicted
// compressed range p99 exceeds the profile's factor times the raw p99 (cold pread p99 plus the warm GET).
type f28RawDecision struct {
	Profile      string  `json:"profile"`
	Theta        float64 `json:"theta"`
	Off          bool    `json:"off"`
	Reason       string  `json:"reason"`
	EncNSB       float64 `json:"enc_ns_per_byte"`
	DreadUS      float64 `json:"extra_decode_us_per_range"`
	PredP99Ratio float64 `json:"pred_p99_ratio"`
}

func f28PlanRaw(c *f28Calib, prof f28Profile) f28RawDecision {
	d := f28RawDecision{Profile: prof.Name}
	enc := 0.0
	for _, cls := range []string{"text", "binary", "log"} {
		if f := c.fit("deflate_encode", cls); f != nil {
			enc = math.Max(enc, f.SlopeNSB)
		}
	}
	infl := 0.0
	for _, cls := range []string{"text", "binary", "log"} {
		if f := c.fit("inflate", cls); f != nil {
			infl = math.Max(infl, f.SlopeNSB)
		}
	}
	rec := float64(f28RangeRecord)
	if f := c.fit("cdc", "text"); f != nil && f.Ratio > 0 {
		rec = f.Ratio // mean chunk bytes: the record a range read decodes
	}
	d.EncNSB, d.DreadUS = enc, infl*rec/1e3
	readsPerByte := prof.OpsPerGiBDay * prof.Days / f28GiB
	cost := f28CPUPerS * (enc*1e-9 + d.DreadUS*1e-6*readsPerByte)
	benefitPerGain := f28GiBMonth * prof.Days / 30 / f28GiB
	d.Theta = cost / benefitPerGain
	if prof.P99Factor > 0 {
		raw := 0.0
		if g := c.dist("store_get_4KiB_warm"); g != nil {
			raw += g.P99US
		}
		if p := c.dist("pread4k_cold_own_fadvise"); p != nil {
			raw += p.P99US
		}
		if raw > 0 {
			d.PredP99Ratio = (raw + d.DreadUS) / raw
			if d.PredP99Ratio > prof.P99Factor {
				d.Off, d.Reason = true, "tail"
				return d
			}
		}
	}
	if d.Theta >= f28MaxGain {
		d.Off, d.Reason = true, "no payback"
		return d
	}
	d.Theta = math.Max(d.Theta, 0.02) // never rewrite packs whose sampled saving is noise
	d.Reason = "payback"
	return d
}

// f28PlanWorkers: maintenance workers from CPU capacity (cgroup quota, else GOMAXPROCS) minus the observed
// foreground CPU, clamped to [1, min(8, effective scaling workers)].
func f28PlanWorkers(c *f28Calib, gomaxprocs int, quota, fgCPU float64) (int, string) {
	capCPU := float64(gomaxprocs)
	if quota > 0 && quota < capCPU {
		capCPU = quota
	}
	eff := 8
	for _, s := range c.Scale {
		if s.Name == "deflate_encode_text" && s.Effect > 0 {
			eff = s.Effect
		}
	}
	w := int(math.Floor(capCPU - fgCPU))
	return max(1, min(w, 8, eff)), "capacity minus observed foreground"
}

// f28PlanCacheSplit: the whole budget to the chunk cache when chunks are read compressed (decode avoided per
// hit is the calibrated inflate of a record), the manifest cache otherwise; calibration has no evidence of
// manifest-cache value beyond a warm GET, so it gets what the chunk cache cannot use (here: nothing).
func f28PlanCacheSplit(c *f28Calib, budgetMiB int, compressed bool) (chunk, manifest int) {
	if compressed {
		return budgetMiB, 0
	}
	// Raw records: a hit saves a page-cache pread and a copy; still the larger saving per byte held.
	return budgetMiB, 0
}

// TestF28Plan prints the plan for each profile from F28_CALIB: the "zeros3 plan" sketch.
func TestF28Plan(t *testing.T) {
	path := os.Getenv("F28_CALIB")
	if path == "" {
		t.Skip("set F28_CALIB")
	}
	c, err := f28LoadCalib(path)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]any{"calibration": path, "host": c.Host}
	for _, n := range []string{"storage", "balanced", "latency"} {
		out[n] = f28PlanRaw(c, f28Profiles[n])
	}
	w, why := f28PlanWorkers(c, int(c.Host["gomaxprocs"].(float64)), c.Host["cgroup_cpu_quota"].(float64), 0)
	out["maintenance_workers_idle"], out["workers_rule"] = w, why
	b, _ := json.MarshalIndent(out, "", " ")
	t.Logf("%s", b)
	if p := os.Getenv("F28_PLAN_OUT"); p != "" {
		os.WriteFile(p, b, 0o644)
	}
}
