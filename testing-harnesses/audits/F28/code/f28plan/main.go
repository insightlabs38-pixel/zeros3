// Command f28plan is the executable sketch of the proposed `zeros3 plan`: it reads a calibration
// (zeros3.calibration/v0, from TestF28Calibrate), workload facts (zeros3.workload/v0) and constraints, and
// prints a plan (zeros3.plan/v0) of legal actions with predicted costs and provenance. Standard library only.
//
//	go run . -calib ../../raw/calib/full-1.json -workload workload.example.json -profile balanced
//
// The rules are the frozen F28 planner rules (zeros3_f28plan_test.go); nothing here changes a store.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
)

type fit struct {
	Name, Class string
	SlopeNSB    float64 `json:"slope_ns_per_byte"`
	Ratio       float64
}
type dist struct {
	Name  string
	P99US float64 `json:"p99_us"`
	P50US float64 `json:"p50_us"`
}
type scale struct {
	Name   string
	Effect int `json:"effective_workers"`
}
type calib struct {
	Schema string         `json:"schema"`
	Host   map[string]any `json:"host"`
	Fits   []fit          `json:"fits"`
	Dists  []dist         `json:"dists"`
	Scale  []scale        `json:"scale"`
}

// Workload facts: what bounded observation of the store yields (metadata plus sampled bytes).
type workload struct {
	Schema         string  `json:"schema"`            // zeros3.workload/v0
	LogicalGiB     float64 `json:"logical_gib"`       // live logical bytes
	RawShare       float64 `json:"raw_share"`         // share of stored bytes in fully raw packs
	SampledSaving  float64 `json:"sampled_saving"`    // rawSampler's byte-weighted saving estimate
	RangeOpsPerDay float64 `json:"range_ops_per_day"` // observed small/range GETs
	WholeGiBPerDay float64 `json:"whole_gib_per_day"` // observed whole-object read volume
	ForegroundCPU  float64 `json:"foreground_cpu"`    // CPUs busy with requests (observed)
	HotSetMiB      float64 `json:"hot_set_mib"`       // decoded bytes of the hottest 90% of accesses (cache stats)
}

type constraints struct {
	MemoryMiB   int     `json:"cache_memory_mib"` // chunk + manifest budget
	TailFactor  float64 `json:"tail_factor"`      // range p99 bound vs raw (0: none)
	HorizonDays float64 `json:"horizon_days"`
}

type action struct {
	Name      string  `json:"name"`
	Value     any     `json:"value"`
	Scope     string  `json:"scope"` // online | reopen
	Apply     string  `json:"apply"` // the existing (or proposed) knob that carries the value
	Incumbent any     `json:"incumbent"`
	Why       string  `json:"why"`
	PredUSD   float64 `json:"predicted_usd_over_horizon,omitempty"`
}

type plan struct {
	Schema      string             `json:"schema"`
	Profile     string             `json:"profile"`
	Calibration string             `json:"calibration_sha256_12"`
	Hardware    map[string]any     `json:"hardware_facts"`
	Workload    workload           `json:"workload_facts"`
	Measured    map[string]float64 `json:"measured_costs"`
	Constraints constraints        `json:"constraints"`
	Actions     []action           `json:"actions"`
	Confidence  string             `json:"confidence"`
	Rollback    string             `json:"rollback"`
}

const cpuUSDPerS, gibMonthUSD, gib = 0.04 / 3600, 0.08, float64(1 << 30)

func (c *calib) slope(name string, classes ...string) (v float64) {
	for _, f := range c.Fits {
		for _, k := range classes {
			if f.Name == name && f.Class == k {
				v = math.Max(v, f.SlopeNSB)
			}
		}
	}
	return
}

func (c *calib) p99(name string) float64 {
	for _, d := range c.Dists {
		if d.Name == name {
			return d.P99US
		}
	}
	return 0
}

func main() {
	cp := flag.String("calib", "", "calibration JSON")
	wp := flag.String("workload", "", "workload facts JSON (optional)")
	prof := flag.String("profile", "balanced", "storage | balanced | latency")
	mem := flag.Int("memory-mib", 32, "chunk+manifest cache budget")
	flag.Parse()
	raw, err := os.ReadFile(*cp)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	var c calib
	if err := json.Unmarshal(raw, &c); err != nil || c.Schema != "zeros3.calibration/v0" {
		fmt.Fprintln(os.Stderr, "not a zeros3.calibration/v0 document")
		os.Exit(2)
	}
	profiles := map[string][3]float64{"storage": {100, 365, 0}, "balanced": {1e5, 90, 0}, "latency": {1e7, 30, 1.5}}
	pv, ok := profiles[*prof]
	if !ok {
		fmt.Fprintln(os.Stderr, "unknown profile")
		os.Exit(2)
	}
	w := workload{LogicalGiB: 1}
	if *wp != "" {
		b, _ := os.ReadFile(*wp)
		json.Unmarshal(b, &w)
		if w.LogicalGiB > 0 && w.RangeOpsPerDay > 0 {
			pv[0] = w.RangeOpsPerDay / w.LogicalGiB // observed reads replace the profile's default rate
		}
	}
	sum := sha256.Sum256(raw)
	p := plan{Schema: "zeros3.plan/v0", Profile: *prof, Calibration: fmt.Sprintf("%x", sum[:6]),
		Constraints: constraints{MemoryMiB: *mem, TailFactor: pv[2], HorizonDays: pv[1]},
		Rollback:    "every action is online or reopen-scoped and keeps the store format; the plan records the incumbent values to restore"}
	// Deferred compression admission (online maintenance).
	enc := c.slope("deflate_encode", "text", "binary", "log")
	infl := c.slope("inflate", "text", "binary", "log")
	rec := 64.0 * 1024
	for _, f := range c.Fits {
		if f.Name == "cdc" && f.Class == "text" && f.Ratio > 0 {
			rec = f.Ratio
		}
	}
	dread := infl * rec / 1e3
	theta := cpuUSDPerS * (enc*1e-9 + dread*1e-6*pv[0]*pv[1]/gib) / (gibMonthUSD * pv[1] / 30 / gib)
	a := action{Name: "maintenance.recompress_raw_min_benefit", Scope: "online", Apply: "serve -maintenance-raw-min-benefit (proposed patch); \"off\": -maintenance-recompress-raw=false", Incumbent: 0.25}
	rawP99 := c.p99("store_get_4KiB_warm") + c.p99("pread4k_cold_own_fadvise")
	switch {
	case pv[2] > 0 && rawP99 > 0 && (rawP99+dread)/rawP99 > pv[2]:
		a.Value, a.Why = "off", fmt.Sprintf("predicted range p99 %.1fx raw exceeds the %.1fx tail bound", (rawP99+dread)/rawP99, pv[2])
	case theta >= 0.9:
		a.Value, a.Why = "off", "no pack pays back its encode and read CPU within the horizon"
	default:
		theta = math.Max(theta, 0.02)
		a.Value, a.Why = math.Round(theta*1000)/1000, "storage saved over the horizon exceeds encode plus added decode CPU"
		if w.SampledSaving > 0 {
			g := w.SampledSaving * w.RawShare * w.LogicalGiB
			a.PredUSD = -g*gibMonthUSD*pv[1]/30 + cpuUSDPerS*enc*1e-9*w.RawShare*w.LogicalGiB*gib
		}
	}
	p.Actions = append(p.Actions, a)
	p.Hardware = map[string]any{}
	for _, k := range []string{"cpu_model", "num_cpu", "gomaxprocs", "cgroup_cpu_quota", "cgroup_mem_limit", "fs_type", "fs_dev", "kernel", "go", "exe_sha256_12"} {
		p.Hardware[k] = c.Host[k]
	}
	p.Workload = w
	p.Measured = map[string]float64{"deflate_encode_ns_per_byte_max": enc, "inflate_ns_per_byte_max": infl, "cdc_mean_record_bytes": rec,
		"added_decode_us_per_range": dread, "store_get_4KiB_p99_us": c.p99("store_get_4KiB_warm"), "pread_4KiB_cold_p99_us": c.p99("pread4k_cold_own_fadvise")}
	// Cache budget split: the chunk cache holds decoded records; F28 E2 found manifest-cache value small.
	p.Actions = append(p.Actions, action{Name: "cache.chunk_mib", Value: *mem, Scope: "reopen", Apply: "ZEROS3_CHUNK_CACHE_MIB", Incumbent: 32, Why: "decoded-record hits dominate; budget member of one process limit"},
		action{Name: "cache.manifest_mib", Value: 0, Scope: "reopen", Apply: "ZEROS3_MANIFEST_CACHE_MIB", Incumbent: 32, Why: "E2: under a 32 MiB budget, 32/0 beat 16/16 by 40-45% throughput on train and hold"})
	// Maintenance workers: CPU capacity (cgroup quota else GOMAXPROCS) minus observed foreground CPU.
	capCPU, _ := c.Host["gomaxprocs"].(float64)
	if q, _ := c.Host["cgroup_cpu_quota"].(float64); q > 0 && q < capCPU {
		capCPU = q
	}
	eff := 8
	for _, s := range c.Scale {
		if s.Name == "deflate_encode_text" && s.Effect > 0 {
			eff = s.Effect
		}
	}
	// F28 E3: worker count barely changed pass time (2.1-2.9 s for 1..8 workers) and could not keep GET p99 within
	// 3x under a CFS quota; E3x (exploratory, train only) found duty pacing could: quota 2 with one worker at 50%
	// duty met the SLO 3/3 at about 2x the pass time; quota 1 met it 1/3 even at 10% duty.
	head := capCPU - w.ForegroundCPU
	mw, duty, why := max(1, min(2, int(math.Floor(head)), eff)), 0, "headroom >= 2.5 CPUs: unpaced; more than two workers bought no pass time in E3"
	switch {
	case head < 1.5:
		mw, duty, why = 1, 10, "headroom < 1.5 CPUs: even 10% duty missed the tail bound in E3x at quota 1; prefer a quiet window"
	case head < 2.5:
		mw, duty, why = 1, 50, "headroom 1.5-2.5 CPUs: one worker at 50% duty kept GET p99 within 3x in E3x at quota 2"
	}
	p.Actions = append(p.Actions, action{Name: "maintenance.workers", Value: mw, Scope: "online", Apply: "serve -maintenance-workers", Incumbent: "GOMAXPROCS/2 (serve)", Why: why},
		action{Name: "maintenance.duty_percent", Value: duty, Scope: "online", Apply: "serve -maintenance-duty-percent", Incumbent: 0, Why: "CPU capacity (quota, else GOMAXPROCS) minus observed foreground CPU"})
	p.Confidence = "per-byte costs: CV<=5% across restarts; tail latencies: single-run p99 varies up to 40-80%, so tail bounds use medians of runs"
	out, _ := json.MarshalIndent(p, "", "  ")
	fmt.Println(string(out))
}
