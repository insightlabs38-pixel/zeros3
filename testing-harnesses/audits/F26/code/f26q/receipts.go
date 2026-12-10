package main

// Sharded, resumable qualification of one immutable source tree. plan splits a selection into deterministic
// shards (longest-processing-time first by recorded cost); each shard runs anywhere as an ordinary strict t1run
// with -tests; receipt checks a shard's t1run evidence against the plan and writes a small durable receipt;
// aggregate accepts the receipts only if every shard is present exactly once, all ran the same source, mode and
// toolchain, and every test in the plan passed (or skipped under the policy), optionally adding tests whose
// passing evidence is carried from a complete base qualification by an impact analysis.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func digestOf(names []string) string {
	s := append([]string(nil), names...)
	sort.Strings(s)
	h := sha256.Sum256([]byte(strings.Join(s, "\n")))
	return hex.EncodeToString(h[:])
}

type shardPlan struct {
	Schema    string   `json:"schema"`
	Mode      string   `json:"mode"`
	Source    string   `json:"source"` // what is qualified: git tree or zeros3.go hash, recorded by the planner
	Selection string   `json:"selection_digest"`
	Tests     int      `json:"tests"`
	Shards    []shard  `json:"shards"`
	Unknown   []string `json:"unknown_cost,omitempty"`
}

type shard struct {
	Index  int      `json:"index"`
	Digest string   `json:"digest"`
	EstSec float64  `json:"est_seconds"`
	Names  []string `json:"tests"`
}

type costRec struct {
	S   float64 `json:"s"`
	CPU float64 `json:"cpu"`
}

func loadCosts(p string) map[string]costRec {
	m := map[string]costRec{}
	if p == "" {
		return m
	}
	b, err := os.ReadFile(p)
	if err != nil {
		die("%v", err)
	}
	if err := json.Unmarshal(b, &m); err != nil {
		var wrap struct {
			Tests map[string]costRec `json:"tests"`
		}
		if err2 := json.Unmarshal(b, &wrap); err2 != nil {
			die("%s: %v", p, err)
		}
		m = wrap.Tests
	}
	return m
}

// partition assigns tests to n shards by LPT on cost (CPU seconds when known, else wall); unknown tests cost the
// 90th percentile so they are not all piled on one shard. Deterministic for a given input.
func partition(tests []string, costs map[string]costRec, n int) ([]shard, []string) {
	type tc struct {
		name string
		c    float64
	}
	var known []float64
	for _, t := range tests {
		if c, ok := costs[t]; ok {
			known = append(known, max(c.CPU, c.S*0.25))
		}
	}
	sort.Float64s(known)
	p90 := 1.0
	if len(known) > 0 {
		p90 = known[len(known)*9/10]
	}
	var xs []tc
	var unknown []string
	for _, t := range tests {
		c, ok := costs[t]
		if !ok {
			unknown = append(unknown, t)
			xs = append(xs, tc{t, p90})
			continue
		}
		xs = append(xs, tc{t, max(c.CPU, c.S*0.25)}) // a sleepy test still holds a slot for part of its wall time
	}
	sort.Slice(xs, func(i, j int) bool {
		if xs[i].c != xs[j].c {
			return xs[i].c > xs[j].c
		}
		return xs[i].name < xs[j].name
	})
	sh := make([]shard, n)
	for i := range sh {
		sh[i].Index = i
	}
	for _, x := range xs {
		best := 0
		for i := 1; i < n; i++ {
			if sh[i].EstSec < sh[best].EstSec {
				best = i
			}
		}
		sh[best].Names = append(sh[best].Names, x.name)
		sh[best].EstSec += x.c
	}
	for i := range sh {
		sort.Strings(sh[i].Names)
		sh[i].Digest = digestOf(sh[i].Names)
	}
	return sh, unknown
}

func cmdPlan(args []string) {
	fs := flag.NewFlagSet("plan", flag.ExitOnError)
	testsF := fs.String("tests", "", "file of selected tests")
	costsF := fs.String("costs", "", "t1run cost database (JSON)")
	n := fs.Int("shards", 2, "number of shards")
	mode := fs.String("mode", "normal", "t1run mode")
	src := fs.String("source", "", "what is qualified: t1run's source_hash, or a clean git tree id (required)")
	out := fs.String("out", "", "output directory (plan.json, shard-N.txt)")
	fs.Parse(args)
	if *src == "" {
		die("plan: -source is required: a plan binds its receipts to one immutable source")
	}
	tests := readLines(*testsF)
	sh, unknown := partition(tests, loadCosts(*costsF), *n)
	p := shardPlan{Schema: "f26q-plan-1", Mode: *mode, Source: *src, Selection: digestOf(tests), Tests: len(tests), Shards: sh, Unknown: unknown}
	must2(os.MkdirAll(*out, 0o755))
	for _, s := range sh {
		writeLines(filepath.Join(*out, fmt.Sprintf("shard-%d.txt", s.Index)), s.Names)
	}
	writeJSON(filepath.Join(*out, "plan.json"), p)
	for _, s := range sh {
		fmt.Printf("shard %d: %d tests, est %.0f cpu-s\n", s.Index, len(s.Names), s.EstSec)
	}
}

func must2(err error) {
	if err != nil {
		die("%v", err)
	}
}

// t1Evidence is the subset of t1run's evidence a receipt checks.
type t1Evidence struct {
	Schema      string   `json:"schema"`
	Mode        string   `json:"mode"`
	Strict      bool     `json:"strict"`
	GoVer       string   `json:"go_version"`
	GitTree     string   `json:"git_tree"`
	GitDirty    int      `json:"git_dirty_files"`
	SrcHash     string   `json:"source_hash"`
	Fixtures    string   `json:"fixture_hash"`
	Inputs      string   `json:"inputs_hash"`
	EnvNames    []string `json:"identity_env"`
	BinHash     string   `json:"test_binary_sha256"`
	ProdBinHash string   `json:"production_binary_sha256"`
	Identity    string   `json:"identity"`
	ScratchFS   string   `json:"scratch_fs"`
	Selected    int      `json:"selected"`
	Interrupted bool     `json:"interrupted"`
	Exit        int      `json:"exit"`
	Failed      []string `json:"failed"`
	NotRun      []string `json:"not_run"`
	Unexpected  []string `json:"unexpected_skips"`
	WallSec     float64  `json:"wall_seconds"`
	BusyCPU     float64  `json:"process_cpu_seconds"`
	Results     []struct {
		Test     string  `json:"test"`
		Status   string  `json:"status"`
		Seconds  float64 `json:"seconds"`
		CPU      float64 `json:"cpu_seconds"`
		Cached   bool    `json:"cached"`
		Complete bool    `json:"complete"`
		Identity string  `json:"identity"`
		SkipRule string  `json:"skip_rule"`
	} `json:"results"`
}

type receipt struct {
	Schema    string            `json:"schema"`
	Plan      string            `json:"plan_digest"` // sha256 of plan.json
	Shard     int               `json:"shard"`
	Digest    string            `json:"shard_digest"`
	Mode      string            `json:"mode"`
	Source    string            `json:"source_hash"` // t1run's source hash (root sources + toolchain)
	GitTree   string            `json:"git_tree,omitempty"`
	GoVer     string            `json:"go_version"`
	Fixtures  string            `json:"fixture_hash"`
	Inputs    string            `json:"inputs_hash"`
	EnvNames  []string          `json:"identity_env"`
	ScratchFS string            `json:"scratch_fs"`
	Identity  string            `json:"identity"` // machine-class identity (includes CPU count and binary hashes)
	Evidence  string            `json:"evidence_sha256"`
	Status    map[string]string `json:"status"` // test -> pass | skip(rule)
	Fresh     int               `json:"fresh"`
	Reused    int               `json:"reused"`
	WallSec   float64           `json:"wall_seconds"`
	CPUSec    float64           `json:"process_cpu_seconds"`
	When      string            `json:"when"`
}

func sha256File(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		die("%v", err)
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func cmdReceipt(args []string) {
	fs := flag.NewFlagSet("receipt", flag.ExitOnError)
	planF := fs.String("plan", "", "plan.json")
	idx := fs.Int("shard", -1, "shard index")
	evF := fs.String("evidence", "", "the shard's strict t1run evidence JSON")
	out := fs.String("out", "", "receipt JSON")
	fs.Parse(args)
	var p shardPlan
	b, err := os.ReadFile(*planF)
	must2(err)
	must2(json.Unmarshal(b, &p))
	if *idx < 0 || *idx >= len(p.Shards) {
		die("shard %d not in plan", *idx)
	}
	s := p.Shards[*idx]
	var ev t1Evidence
	b, err = os.ReadFile(*evF)
	must2(err)
	must2(json.Unmarshal(b, &ev))
	var problems []string
	if !ev.Strict {
		problems = append(problems, "evidence is not from a strict run")
	}
	if ev.Mode != p.Mode {
		problems = append(problems, fmt.Sprintf("mode %s, plan %s", ev.Mode, p.Mode))
	}
	if ev.Exit != 0 || ev.Interrupted || len(ev.Failed) > 0 || len(ev.NotRun) > 0 || len(ev.Unexpected) > 0 {
		problems = append(problems, fmt.Sprintf("run not green: exit %d interrupted %t failed %v notrun %v unexpected skips %v",
			ev.Exit, ev.Interrupted, few(ev.Failed), few(ev.NotRun), few(ev.Unexpected)))
	}
	switch {
	case p.Source == "":
		problems = append(problems, "plan names no source")
	case ev.SrcHash == p.Source:
	case ev.GitTree == p.Source && ev.GitDirty == 0:
	case ev.GitTree == p.Source:
		problems = append(problems, "work tree dirty: the git tree does not name what ran")
	default:
		problems = append(problems, fmt.Sprintf("evidence ran source %s (tree %s), plan qualifies %s", short(ev.SrcHash), short(ev.GitTree), short(p.Source)))
	}
	r := receipt{Schema: "f26q-receipt-1", Plan: sha256File(*planF), Shard: s.Index, Digest: s.Digest, Mode: ev.Mode,
		Source: ev.SrcHash, GitTree: ev.GitTree, GoVer: ev.GoVer, Fixtures: ev.Fixtures, Inputs: ev.Inputs, EnvNames: ev.EnvNames,
		ScratchFS: ev.ScratchFS, Identity: ev.Identity, Evidence: sha256File(*evF), Status: map[string]string{},
		WallSec: ev.WallSec, CPUSec: ev.BusyCPU, When: time.Now().UTC().Format(time.RFC3339)}
	var ran []string
	for _, x := range ev.Results {
		ran = append(ran, x.Test)
		switch {
		case x.Status == "pass" && x.Complete:
			r.Status[x.Test] = "pass"
		case x.Status == "skip" && x.SkipRule != "":
			r.Status[x.Test] = "skip(" + x.SkipRule + ")"
		default:
			problems = append(problems, fmt.Sprintf("%s: %s", x.Test, x.Status))
		}
		if x.Cached {
			r.Reused++
		} else {
			r.Fresh++
		}
	}
	if d := digestOf(ran); d != s.Digest {
		problems = append(problems, fmt.Sprintf("evidence ran %d tests (digest %s), shard lists %d (%s)", len(ran), short(d), len(s.Names), short(s.Digest)))
	}
	if len(problems) > 0 {
		die("receipt refused for shard %d:\n  %s", s.Index, strings.Join(problems, "\n  "))
	}
	writeJSON(*out, r)
	fmt.Printf("receipt shard %d: %d tests (%d fresh, %d reused), source %s\n", s.Index, len(r.Status), r.Fresh, r.Reused, short(r.Source))
}

type aggregateOut struct {
	Schema    string            `json:"schema"`
	Verdict   string            `json:"verdict"` // COMPLETE | INCOMPLETE | REFUSED
	Plan      string            `json:"plan_digest"`
	Mode      string            `json:"mode"`
	Source    string            `json:"source_hash"`
	GitTree   string            `json:"git_tree,omitempty"`
	Selection string            `json:"selection_digest"`
	Tests     int               `json:"tests"`
	Carried   int               `json:"carried,omitempty"`
	CarryFrom string            `json:"carried_from,omitempty"` // base aggregate sha256
	Impact    string            `json:"impact_sha256,omitempty"`
	Machines  []string          `json:"machine_identities"`
	Receipts  map[string]string `json:"receipts"` // shard -> receipt sha256
	Missing   []int             `json:"missing_shards,omitempty"`
	Problems  []string          `json:"problems,omitempty"`
	Status    map[string]string `json:"status"`
	CPUSec    float64           `json:"process_cpu_seconds"`
	MaxWall   float64           `json:"max_shard_wall_seconds"`
}

func cmdAggregate(args []string) {
	fs := flag.NewFlagSet("aggregate", flag.ExitOnError)
	planF := fs.String("plan", "", "plan.json")
	out := fs.String("out", "", "aggregate receipt JSON")
	base := fs.String("carry-base", "", "complete aggregate receipt of the base qualification (same mode)")
	imp := fs.String("carry-impact", "", "f26q impact JSON whose reused tests carry their base status")
	fs.Parse(args)
	var p shardPlan
	b, err := os.ReadFile(*planF)
	must2(err)
	must2(json.Unmarshal(b, &p))
	a := aggregateOut{Schema: "f26q-aggregate-1", Plan: sha256File(*planF), Mode: p.Mode, Selection: p.Selection,
		Receipts: map[string]string{}, Status: map[string]string{}}
	got := map[int]receipt{}
	for _, rf := range fs.Args() {
		var r receipt
		b, err := os.ReadFile(rf)
		must2(err)
		must2(json.Unmarshal(b, &r))
		switch {
		case r.Schema != "f26q-receipt-1":
			a.Problems = append(a.Problems, rf+": not a receipt")
			continue
		case r.Plan != a.Plan:
			a.Problems = append(a.Problems, rf+": receipt of another plan")
			continue
		}
		if prev, dup := got[r.Shard]; dup && prev.Evidence != r.Evidence {
			a.Problems = append(a.Problems, fmt.Sprintf("shard %d has two different receipts", r.Shard))
		}
		got[r.Shard] = r
		a.Receipts[fmt.Sprint(r.Shard)] = sha256File(rf)
	}
	var ref *receipt
	machines := map[string]bool{}
	for i := range p.Shards {
		r, ok := got[i]
		if !ok {
			a.Missing = append(a.Missing, i)
			continue
		}
		if ref == nil {
			rr := r
			ref = &rr
		}
		same := r.Source == ref.Source && r.Mode == ref.Mode && r.GoVer == ref.GoVer && r.Fixtures == ref.Fixtures &&
			r.Inputs == ref.Inputs && r.ScratchFS == ref.ScratchFS && strings.Join(r.EnvNames, ",") == strings.Join(ref.EnvNames, ",")
		if !same {
			a.Problems = append(a.Problems, fmt.Sprintf("shard %d ran other inputs than shard %d (source, mode, toolchain, fixtures, inputs, scratch fs or environment)", i, ref.Shard))
		}
		if r.Digest != p.Shards[i].Digest {
			a.Problems = append(a.Problems, fmt.Sprintf("shard %d receipt digest differs from the plan", i))
		}
		for t, st := range r.Status {
			a.Status[t] = st
		}
		machines[r.Identity] = true
		a.CPUSec += r.CPUSec
		a.MaxWall = max(a.MaxWall, r.WallSec)
	}
	if ref != nil {
		a.Source, a.GitTree = ref.Source, ref.GitTree
	}
	for m := range machines {
		a.Machines = append(a.Machines, m)
	}
	sort.Strings(a.Machines)
	if *base != "" || *imp != "" {
		carry(&a, *base, *imp)
	}
	a.Tests = len(a.Status)
	switch {
	case len(a.Problems) > 0:
		a.Verdict = "REFUSED"
	case len(a.Missing) > 0:
		a.Verdict = "INCOMPLETE"
	default:
		a.Verdict = "COMPLETE"
	}
	writeJSON(*out, a)
	fmt.Printf("aggregate %s: %d tests (%d carried), %d/%d shards, missing %v\n", a.Verdict, a.Tests, a.Carried, len(got), len(p.Shards), a.Missing)
	for _, pr := range a.Problems {
		fmt.Println("  problem:", pr)
	}
	if a.Verdict != "COMPLETE" {
		os.Exit(1)
	}
}

// carry adds the impact analysis's reused tests with their status in a complete base aggregate of the same mode.
// The impact analysis must have selected exactly the tests this plan ran.
func carry(a *aggregateOut, baseF, impF string) {
	if baseF == "" || impF == "" {
		a.Problems = append(a.Problems, "carrying needs both -carry-base and -carry-impact")
		return
	}
	var base aggregateOut
	b, err := os.ReadFile(baseF)
	must2(err)
	must2(json.Unmarshal(b, &base))
	var im impactResult
	b, err = os.ReadFile(impF)
	must2(err)
	must2(json.Unmarshal(b, &im))
	if base.Verdict != "COMPLETE" || base.Mode != a.Mode {
		a.Problems = append(a.Problems, fmt.Sprintf("base aggregate is %s in mode %s", base.Verdict, base.Mode))
		return
	}
	if digestOf(im.SelectedNames) != a.Selection {
		a.Problems = append(a.Problems, "the plan did not run exactly the impact selection")
		return
	}
	for _, t := range im.Unselected {
		st, ok := base.Status[t]
		if !ok {
			a.Problems = append(a.Problems, t+": carried but absent from the base qualification")
			continue
		}
		if _, ran := a.Status[t]; ran {
			continue
		}
		a.Status[t] = st + " (carried)"
		a.Carried++
	}
	a.CarryFrom = sha256File(baseF)
	a.Impact = sha256File(impF)
}

func short(s string) string {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}

// few names at most five tests and counts the rest, so a refusal stays readable.
func few(ts []string) string {
	if len(ts) <= 5 {
		return fmt.Sprint(ts)
	}
	return fmt.Sprintf("%v and %d more", ts[:5], len(ts)-5)
}
