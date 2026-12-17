// t1run builds the root test binary once per source revision and runs its tests as isolated processes under CPU,
// memory and scratch budgets, longest tests first. A result is recorded against the identity of the exact binaries,
// mode, environment, tools and fixtures that produced it and is reused only for that identity; any source change
// produces a new binary hash and invalidates every earlier result.
//
//	go run ./harness/t1run -mode normal|race|authority|authority-race [flags]
//
// -strict is the qualification gate: every selected test must end PASS or a SKIP its exact skip-policy rule allows;
// FAIL, TIMEOUT, CANCELED, NOT RUN, infrastructure errors, an unexpected skip, an unacknowledged regression against
// -baseline or a flaky sequence (an earlier failure of a test that passes now, same identity) exit 1.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Statuses of a test in a run. Only pass and a policy-authorized skip satisfy qualification.
const (
	stPass     = "pass"
	stFail     = "fail"
	stSkip     = "skip"
	stTimeout  = "timeout"
	stCanceled = "canceled" // the run was interrupted before the test finished
	stNotRun   = "notrun"   // the run ended (ENOSPC stop, scheduling refused) before the test ran
	stInfra    = "infra"    // the runner could not launch the test process
)

type result struct {
	Test       string  `json:"test"`
	Status     string  `json:"status"`
	Seconds    float64 `json:"seconds"`
	MaxRSS     int64   `json:"max_rss_kib,omitempty"`
	CPU        float64 `json:"cpu_seconds,omitempty"`
	DiskMiB    int64   `json:"disk_mib,omitempty"`
	Start      float64 `json:"start,omitempty"` // seconds after the run began (timeline and utilization)
	Cached     bool    `json:"cached,omitempty"`
	Complete   bool    `json:"complete,omitempty"` // set only on a pass that ended a cleanly exiting process
	Identity   string  `json:"identity,omitempty"`
	Run        string  `json:"run,omitempty"` // the run that produced the result
	Attempts   int     `json:"attempts,omitempty"`
	Exit       string  `json:"process,omitempty"`
	SkipReason string  `json:"skip_reason,omitempty"`
	SkipRule   string  `json:"skip_rule,omitempty"` // policy line that allowed the skip
	Output     string  `json:"output,omitempty"`    // failures and skip reasons only
}

type costEntry struct {
	Seconds float64 `json:"s"`
	CPU     float64 `json:"cpu,omitempty"`
	RSSMiB  int64   `json:"rss_mib,omitempty"`
	DiskMiB int64   `json:"disk_mib,omitempty"`
}

type priorFailure struct {
	Test   string `json:"test"`
	Run    string `json:"run"`
	Status string `json:"status"`
	When   string `json:"when"`
	Why    string `json:"why,omitempty"`
}

type evidence struct {
	Schema          string         `json:"schema"`
	Command         string         `json:"command"`
	Mode            string         `json:"mode"`
	RunID           string         `json:"run_id"`
	Strict          bool           `json:"strict"`
	Scope           string         `json:"selection_scope"` // full | subset
	GoVer           string         `json:"go_version"`
	CPUs            int            `json:"cpus"`
	Jobs            int            `json:"jobs"`
	TestTimeout     string         `json:"test_timeout"`
	GitHead         string         `json:"git_head,omitempty"`
	GitTree         string         `json:"git_tree,omitempty"`
	GitDirty        int            `json:"git_dirty_files"`
	SrcHash         string         `json:"source_hash"`
	Fixtures        string         `json:"fixture_hash"`
	Inputs          string         `json:"inputs_hash"`
	InputsDesc      []string       `json:"inputs,omitempty"`
	EnvNames        []string       `json:"identity_env,omitempty"`
	BinHash         string         `json:"test_binary_sha256"`
	ProdBinHash     string         `json:"production_binary_sha256"`
	EnvHash         string         `json:"identity"`
	Inventory       int            `json:"inventory"`
	InventoryDigest string         `json:"inventory_digest"`
	SelectionDigest string         `json:"selection_digest"`
	Selected        int            `json:"selected"`
	Fresh           int            `json:"fresh"`
	Reused          int            `json:"reused"`
	ReusedFrom      map[string]int `json:"reused_from_runs,omitempty"`
	Passed          int            `json:"passed"`
	Statuses        map[string]int `json:"statuses"`
	Failed          []string       `json:"failed,omitempty"` // every test that makes the run fail, any reason
	Skipped         []string       `json:"skipped,omitempty"`
	UnexpectedSkip  []string       `json:"unexpected_skips,omitempty"`
	NotRun          []string       `json:"not_run,omitempty"`
	PriorFailures   []priorFailure `json:"prior_failures,omitempty"`
	Baseline        *baselineDiff  `json:"baseline,omitempty"`
	BaselineFile    string         `json:"baseline_file,omitempty"`
	AcksUsed        []string       `json:"acks_used,omitempty"`
	SkipPolicy      string         `json:"skip_policy,omitempty"`
	CostsUnknown    int            `json:"costs_unknown"`
	FastExcluded    int            `json:"fast_excluded,omitempty"`
	Interrupted     bool           `json:"interrupted,omitempty"`
	BuildSec        float64        `json:"build_seconds"`
	WallSec         float64        `json:"wall_seconds"`
	CPUSec          float64        `json:"test_cpu_seconds"`
	BusyCPUSec      float64        `json:"process_cpu_seconds"` // user+system CPU of the test processes, children included
	PeakRSSMiB      int64          `json:"peak_aggregate_rss_mib"`
	PeakScratchMiB  int64          `json:"peak_scratch_mib"`
	IdleSlotSec     float64        `json:"idle_slot_seconds"` // job slots left empty while tests were still queued
	TailIdleSec     float64        `json:"tail_idle_slot_seconds"`
	OrphansKilled   []string       `json:"orphans_killed,omitempty"`
	Exit            int            `json:"exit"`
	Results         []result       `json:"results,omitempty"`
	Started         string         `json:"started"`
	Finished        string         `json:"finished"`
	Notes           []string       `json:"notes,omitempty"`
}

var runStart time.Time

var (
	mode        = flag.String("mode", "normal", "normal | race | authority | authority-race")
	jobs        = flag.Int("jobs", 0, "concurrent test processes (default: CPUs)")
	memMiB      = flag.Int64("mem-mib", 0, "memory budget for concurrent tests (default: 70% of MemAvailable)")
	diskMiB     = flag.Int64("disk-mib", 0, "scratch-space budget for concurrent tests (default: free space minus a reserve)")
	runRe       = flag.String("run", "", "only top-level tests matching this regexp (a subset)")
	skipRe      = flag.String("skip", "", "skip top-level tests matching this regexp (a subset)")
	testsFile   = flag.String("tests", "", "file of exact test names to run (a subset); every name must exist in the binary")
	fast        = flag.Float64("fast", 0, "only tests whose recorded cost is at most this many seconds (unknown tests are included)")
	maxUnknown  = flag.Float64("max-unknown", 0.10, "with -fast: refuse when more than this fraction of the selection has no recorded cost (-1 disables)")
	fresh       = flag.Bool("fresh", false, "ignore cached results (failure history is kept)")
	cacheDir    = flag.String("cache", "", "cache directory (default $VALIDATE_LOG_DIR/t1 or /tmp/zeros3-validate/t1)")
	costsFile   = flag.String("costs", "", "measured per-test cost database (default z4/t1/costs-{normal,race}.json under testing-harnesses)")
	updCosts    = flag.Bool("update-costs", false, "rewrite the cost database from this run (only a full, complete selection without failures)")
	addCosts    = flag.Bool("add-costs", false, "add this run's measurements for selected tests the cost database lacks, never changing an entry (a complete normal or race run without failures or -env)")
	evOut       = flag.String("evidence", "", "write machine-readable evidence JSON here (also kept in the run directory)")
	testTO      = flag.Duration("test-timeout", 0, "per-process timeout (default 30m, 90m race)")
	verbose     = flag.Bool("v", false, "print each result")
	batchSec    = flag.Float64("batch", 1.0, "tests costing less than this are batched")
	batchMax    = flag.Float64("batch-max", 6.0, "maximum summed cost of a batch")
	extraEnv    = flag.String("env", "", "extra KEY=VAL,KEY=VAL for the tests (part of the identity)")
	rootFlag    = flag.String("root", "", "module directory holding zeros3.go and the tests (default: the enclosing repository)")
	measureDisk = flag.Bool("measure-disk", false, "sample each test's scratch usage (implied by -update-costs)")
	allowSkip   = flag.String("allow-skip", "", "legacy: regexp of tests that may skip; any other skip fails (not with -strict)")
	strict      = flag.Bool("strict", false, "qualification gate: exact skip policy, baseline and flake checks, every status accounted")
	policyFile  = flag.String("skip-policy", "", "skip policy TSV (default z4/t1/skip-policy.tsv with -strict)")
	baseFile    = flag.String("baseline", "", "predecessor per-test outcomes (evidence JSON or status/name lines)")
	ackFile     = flag.String("ack", "", "acknowledgements TSV: KIND<TAB>TEST<TAB>REASON (removed, pass-to-skip, prior-failure)")
	lockWait    = flag.Duration("lock-wait", -1, "how long to wait for another runner of the same identity (negative: forever)")
	summaryOut  = flag.String("summary", "", "write a per-test TSV (status, test, seconds, attempts, run, skip rule, skip reason): compact evidence and a baseline for the next qualification")
	needDisk    = flag.String("need-disk", "", "PATH=MIB: check that the filesystem of PATH has that much free space, then exit")
)

func main() {
	flag.Parse()
	if *needDisk != "" {
		checkNeed(*needDisk)
		return
	}
	t0 := time.Now()
	runStart = t0
	if *rootFlag != "" {
		rootPath, _ = filepath.Abs(*rootFlag)
		rootOnce.Do(func() {})
	}
	root := rootDir()
	if _, err := os.Stat(filepath.Join(root, "zeros3.go")); err != nil {
		die("run from inside the repository")
	}
	thDir := filepath.Join(root, "testing-harnesses")
	race := strings.HasSuffix(*mode, "race")
	auth := strings.HasPrefix(*mode, "authority")
	switch *mode {
	case "normal", "race", "authority", "authority-race":
	default:
		die("unknown -mode " + *mode)
	}
	if *strict && *allowSkip != "" {
		die("-strict uses the exact skip policy; -allow-skip regexps are not accepted with it")
	}
	if *jobs <= 0 {
		*jobs = runtime.NumCPU()
	}
	if *memMiB <= 0 {
		*memMiB = memAvailMiB() * 7 / 10
	}
	if *cacheDir == "" {
		base := os.Getenv("VALIDATE_LOG_DIR")
		if base == "" {
			base = "/tmp/zeros3-validate"
		}
		*cacheDir = filepath.Join(base, "t1")
	}
	*cacheDir, _ = filepath.Abs(*cacheDir)
	if *testTO == 0 {
		*testTO = 30 * time.Minute
		if race {
			*testTO = 90 * time.Minute
		}
	}
	if *updCosts {
		*measureDisk = true
	}
	must(os.MkdirAll(filepath.Join(*cacheDir, "bin"), 0o755))
	rc := startRun(*cacheDir)
	orphans := sweepOrphans(*cacheDir, rc.id)
	for _, o := range orphans {
		fmt.Fprintln(os.Stderr, "t1run: killed leftover of a dead run:", o)
	}
	cleanStale(filepath.Join(*cacheDir, "tmp"))
	goVer := strings.TrimSpace(run(root, nil, "go", "version"))
	src := sourceHash(root, goVer)
	ev := &evidence{Schema: runnerVersion, Mode: *mode, RunID: rc.id, Strict: *strict, GoVer: goVer, CPUs: runtime.NumCPU(), Jobs: *jobs,
		TestTimeout: testTO.String(), SrcHash: src, Fixtures: fixtureHash(root), Started: t0.UTC().Format(time.RFC3339),
		Command: "t1run " + strings.Join(os.Args[1:], " "), Statuses: map[string]int{}, OrphansKilled: orphans}
	ev.GitHead = strings.TrimSpace(runOpt(root, "git", "rev-parse", "HEAD"))
	ev.GitTree = strings.TrimSpace(runOpt(root, "git", "rev-parse", "HEAD^{tree}"))
	ev.GitDirty = len(strings.Split(strings.TrimSpace(runOpt(root, "git", "status", "--porcelain")), "\n"))
	if strings.TrimSpace(runOpt(root, "git", "status", "--porcelain")) == "" {
		ev.GitDirty = 0
	}

	// One compile of the test executable and one of the production binary per build key; every test process that
	// needs the binary uses ZEROS3_TEST_BIN instead of invoking the compiler. A cached binary is reused only if its
	// content still has the SHA-256 recorded when it was built.
	bt := time.Now()
	tkey := buildKey(src, "test", raceTag(race))
	pkey := buildKey(src, "prod", "CGO_ENABLED=0")
	tbin := filepath.Join(*cacheDir, "bin", fmt.Sprintf("%s-%s.test", strings.TrimSuffix(*mode, "-race")+raceTag(race), tkey))
	pbin := filepath.Join(*cacheDir, "bin", "zeros3-"+pkey)
	var notes []string
	n, err := buildOnce(tbin, func(tmp string) error {
		args := []string{"test", "-c", "-o", tmp}
		if race {
			args = append(args, "-race")
		}
		return runErr(root, nil, "go", append(args, ".")...)
	})
	must(err)
	notes = append(notes, n...)
	n, err = buildOnce(pbin, func(tmp string) error {
		return runErr(root, []string{"CGO_ENABLED=0"}, "go", "build", "-o", tmp, "zeros3.go")
	})
	must(err)
	notes = append(notes, n...)
	ev.BuildSec = time.Since(bt).Seconds()
	ev.BinHash = fileHash(tbin)
	ev.ProdBinHash = fileHash(pbin)

	// Ambient cloud credentials never reach a test (as in validate.sh): a test that needs credentials sets its own,
	// and one that silently picked these up could act on a real account. -env can still pass one explicitly.
	var env, dropped []string
	for _, e := range os.Environ() {
		if k, _, _ := strings.Cut(e, "="); strings.HasPrefix(k, "AWS_") {
			dropped = append(dropped, k)
			continue
		}
		env = append(env, e)
	}
	if len(dropped) > 0 {
		notes = append(notes, "ambient credentials withheld from the tests: "+strings.Join(dropped, ","))
	}
	env = append(env, "ZEROS3_TEST_BIN="+pbin, "ZEROS3_BINCACHE="+filepath.Join(*cacheDir, "oldbin"))
	if auth {
		env = append(env, "ZEROS3_G1_RETIRE_ALL=1")
	}
	if *extraEnv != "" {
		env = append(env, strings.Split(*extraEnv, ",")...)
	}
	must(os.MkdirAll(filepath.Join(*cacheDir, "oldbin"), 0o755))
	envRefs, tools := sourceRefs(root)
	relEnv := relevantEnv(env, envRefs)
	ev.EnvNames = envNames(relEnv)
	ev.Inputs, ev.InputsDesc = inputsIdentity(relEnv, tools)
	ev.EnvHash = identityOf(ev.BinHash, ev.ProdBinHash, *mode, *extraEnv, goVer, ev.Fixtures, ev.Inputs, relEnv, testTO.String())
	// immutable fixture images are valid for exactly this test binary and environment
	env = append(env, "ZEROS3_FIXTURE_CACHE="+filepath.Join(*cacheDir, "fixtures", ev.EnvHash),
		"T1RUN_CACHE="+*cacheDir, "T1RUN_RUN="+rc.id)
	resDir := filepath.Join(*cacheDir, "results", ev.EnvHash)
	must(os.MkdirAll(resDir, 0o755))

	if *costsFile == "" {
		*costsFile = "z4/t1/costs-normal.json"
		if race {
			*costsFile = "z4/t1/costs-race.json"
		}
	}
	costsPath := *costsFile
	if !filepath.IsAbs(costsPath) {
		costsPath = filepath.Join(thDir, costsPath)
	}
	if *updCosts && strings.Contains(filepath.Base(costsPath), "race") != race {
		die("refusing to write " + costsPath + " from a " + *mode + " run: race and normal costs are never mixed")
	}
	if *addCosts && (*updCosts || *extraEnv != "" || strings.HasPrefix(*mode, "authority") || strings.Contains(filepath.Base(costsPath), "race") != race) {
		die("refusing -add-costs into " + costsPath + " from a " + *mode + " run: only a plain normal (or race) run adds to the matching database, without -update-costs or -env")
	}
	costs, err := loadCosts(costsPath)
	if err != nil {
		die(err.Error())
	}
	var policy *skipPolicy
	if *strict && *policyFile == "" {
		*policyFile = filepath.Join(thDir, "z4/t1/skip-policy.tsv")
	}
	if *policyFile != "" {
		if policy, err = loadSkipPolicy(*policyFile); err != nil {
			die("skip policy: " + err.Error())
		}
		ev.SkipPolicy = *policyFile + " sha256:" + fileHash(*policyFile)[:16]
	}
	acks := map[string]string{}
	if *ackFile != "" {
		if acks, err = loadAcks(*ackFile); err != nil {
			die("acknowledgements: " + err.Error())
		}
	}
	var base map[string]string
	if *baseFile != "" {
		if base, err = loadBaseline(*baseFile); err != nil {
			die("baseline: " + err.Error())
		}
		ev.BaselineFile = *baseFile + " sha256:" + fileHash(*baseFile)[:16]
	}

	tests, err := listTests(tbin, env, root)
	if err != nil {
		die(err.Error())
	}
	ev.Inventory = len(tests)
	ev.InventoryDigest = digest(tests)
	sel, scope, fastOut, unknown, err := selectTests(tests, costs)
	if err != nil {
		die(err.Error())
	}
	ev.Scope, ev.FastExcluded, ev.CostsUnknown = scope, fastOut, unknown
	if unknown > 0 {
		fmt.Fprintf(os.Stderr, "t1run: %d of %d selected tests have no recorded cost in %s (refresh: -update-costs on a full run)\n", unknown, len(sel), costsPath)
	}
	ev.Selected = len(sel)
	ev.SelectionDigest = digest(sel)

	lk, err := lockIdentity(resDir, rc.id, *lockWait)
	if err != nil {
		die(err.Error())
	}
	defer lk.Close()
	writeAtomic(filepath.Join(rc.dir, "run.json"), mustJSON(map[string]any{"run": rc.id, "pid": os.Getpid(), "identity": ev.EnvHash,
		"test_binary_sha256": ev.BinHash, "production_binary_sha256": ev.ProdBinHash, "mode": *mode, "selection_digest": ev.SelectionDigest,
		"selected": len(sel), "scope": scope, "command": ev.Command, "started": ev.Started}))

	var todo []string
	results := map[string]*result{}
	prior := map[string]priorFailure{}
	for _, t := range sel {
		if pf, ok := loadFailure(resDir, t, ev.EnvHash); ok {
			prior[t] = pf
		}
		if !*fresh {
			if r, ok := loadCached(resDir, t, ev.EnvHash); ok {
				results[t] = r
				continue
			}
		}
		todo = append(todo, t)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	sched := &scheduler{ctx: ctx, root: root, env: env, tbin: tbin, resDir: resDir, id: ev.EnvHash, rc: rc, costs: costs, results: results, race: race, memBudget: *memMiB}
	sched.diskBudget = diskBudget(*cacheDir)
	if err := sched.preflight(todo); err != nil {
		die(err.Error())
	}
	free0 := freeMiB(*cacheDir)
	stopSample := make(chan struct{})
	var sampled sync.WaitGroup
	sampled.Add(1)
	go func() { defer sampled.Done(); sched.sample(stopSample, free0) }()
	sched.run(todo)
	close(stopSample)
	sampled.Wait()
	ev.PeakRSSMiB, ev.PeakScratchMiB = sched.peakRSS>>10, sched.peakScratch
	ev.IdleSlotSec, ev.TailIdleSec = sched.idleQueued, sched.idleTail
	ev.Interrupted = ctx.Err() != nil
	ev.ReusedFrom = map[string]int{}
	gate(ev, tests, sel, results, policy, base, acks, prior)
	ev.Notes = append(ev.Notes, notes...)
	ev.Notes = append(ev.Notes, sched.notes...)
	ev.WallSec = time.Since(t0).Seconds()
	ev.Finished = time.Now().UTC().Format(time.RFC3339)
	if *updCosts {
		if why := costRefreshRefusal(ev, scope); why != "" {
			ev.Notes = append(ev.Notes, "costs not updated: "+why)
			fmt.Fprintln(os.Stderr, "t1run: costs not updated:", why)
		} else if err := saveCosts(costsPath, results, ev); err != nil {
			ev.Notes = append(ev.Notes, "costs not updated: "+err.Error())
			if ev.Exit == 0 {
				ev.Exit = 1
			}
		}
	}
	if *addCosts {
		if why := costRefreshRefusal(ev, "full"); why != "" {
			ev.Notes = append(ev.Notes, "costs not added: "+why)
			fmt.Fprintln(os.Stderr, "t1run: costs not added:", why)
		} else if n, err := addCostEntries(costsPath, results, ev); err != nil {
			ev.Notes = append(ev.Notes, "costs not added: "+err.Error())
			if ev.Exit == 0 {
				ev.Exit = 1
			}
		} else {
			ev.Notes = append(ev.Notes, fmt.Sprintf("%d cost entries added to %s (existing entries unchanged)", n, costsPath))
		}
	}
	b := mustJSON(ev)
	if err := writeAtomic(filepath.Join(rc.dir, "evidence.json"), b); err != nil {
		fmt.Fprintln(os.Stderr, "t1run: run evidence:", err)
	}
	if *summaryOut != "" {
		if err := writeAtomic(*summaryOut, summaryTSV(ev)); err != nil {
			fmt.Fprintln(os.Stderr, "t1run: summary:", err)
			if ev.Exit == 0 {
				ev.Exit = 2
			}
		}
	}
	if *evOut != "" {
		if err := writeAtomic(*evOut, b); err != nil {
			fmt.Fprintln(os.Stderr, "t1run: evidence:", err)
			if ev.Exit == 0 {
				ev.Exit = 2 // a qualification without its record is not a qualification
			}
		}
	}
	for _, t := range ev.Failed {
		r := results[t]
		if r == nil {
			fmt.Printf("--- REMOVED %s (in the baseline, absent from the binary)\n", t)
			continue
		}
		fmt.Printf("--- %s %s (%.1fs)\n%s\n", strings.ToUpper(r.Status), t, r.Seconds, tail(r.Output, 4000))
	}
	var st []string
	for _, k := range []string{stPass, stSkip, stFail, stTimeout, stCanceled, stNotRun, stInfra} {
		if ev.Statuses[k] > 0 {
			st = append(st, fmt.Sprintf("%d %s", ev.Statuses[k], k))
		}
	}
	fmt.Printf("t1run %s (%s, %s%s): %d selected of %d, %d fresh, %d reused: %s; %d unexpected skips, %d failing; build %.1fs wall %.1fs (test wall %.0fs, cpu %.0fs = %.0f%% of %d jobs, idle slots %.0fs, peak rss %d MiB, scratch %d MiB) bin=%s id=%s run=%s\n",
		*mode, scope, map[bool]string{true: "strict", false: "non-strict"}[*strict], map[bool]string{true: ", INTERRUPTED", false: ""}[ev.Interrupted],
		ev.Selected, ev.Inventory, ev.Fresh, ev.Reused, strings.Join(st, ", "), len(ev.UnexpectedSkip), len(ev.Failed), ev.BuildSec, ev.WallSec, ev.CPUSec, ev.BusyCPUSec,
		100*ev.BusyCPUSec/max(1, (ev.WallSec-ev.BuildSec)*float64(*jobs)), *jobs, ev.IdleSlotSec, ev.PeakRSSMiB, ev.PeakScratchMiB, ev.BinHash[:12], ev.EnvHash[:8], rc.id)
	for _, nt := range ev.Notes {
		fmt.Println("note:", nt)
	}
	os.Exit(ev.Exit)
}

// summaryTSV is one line per selected test, sorted by name, with a header naming the run and binaries.
func summaryTSV(ev *evidence) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "# t1run %s mode=%s scope=%s strict=%v run=%s identity=%s test_binary=%s production_binary=%s git=%s selection=%s exit=%d\n",
		ev.Schema, ev.Mode, ev.Scope, ev.Strict, ev.RunID, ev.EnvHash, ev.BinHash, ev.ProdBinHash, ev.GitHead, ev.SelectionDigest[:16], ev.Exit)
	fmt.Fprintln(&b, "# status\ttest\tseconds\tattempts\trun\tskip_rule\tskip_reason")
	rs := append([]result(nil), ev.Results...)
	sort.Slice(rs, func(i, j int) bool { return rs[i].Test < rs[j].Test })
	for _, r := range rs {
		fmt.Fprintf(&b, "%s\t%s\t%.2f\t%d\t%s\t%s\t%s\n", r.Status, r.Test, r.Seconds, r.Attempts, r.Run, r.SkipRule, strings.ReplaceAll(r.SkipReason, "\t", " "))
	}
	return b.Bytes()
}

// selectTests applies -tests/-run/-skip/-fast and the unknown-cost guard. scope is "full" only without filters.
func selectTests(tests []string, costs map[string]costEntry) (sel []string, scope string, fastOut, unknown int, err error) {
	scope = "full"
	var rr, sr *regexp.Regexp
	if *runRe != "" {
		if rr, err = regexp.Compile(*runRe); err != nil {
			return nil, "", 0, 0, err
		}
		scope = "subset"
	}
	if *skipRe != "" {
		if sr, err = regexp.Compile(*skipRe); err != nil {
			return nil, "", 0, 0, err
		}
		scope = "subset"
	}
	var exact map[string]bool
	if *testsFile != "" {
		b, e := os.ReadFile(*testsFile)
		if e != nil {
			return nil, "", 0, 0, e
		}
		exact = map[string]bool{}
		have := map[string]bool{}
		for _, t := range tests {
			have[t] = true
		}
		var missing []string
		for _, l := range strings.Fields(string(b)) {
			if !have[l] {
				missing = append(missing, l)
			}
			exact[l] = true
		}
		if len(missing) > 0 {
			return nil, "", 0, 0, fmt.Errorf("-tests names absent from the test binary: %s", strings.Join(missing, ", "))
		}
		scope = "subset"
	}
	var pre []string
	for _, t := range tests {
		if exact != nil && !exact[t] || rr != nil && !rr.MatchString(t) || sr != nil && sr.MatchString(t) {
			continue
		}
		pre = append(pre, t)
	}
	for _, t := range pre {
		c, ok := costs[t]
		if !ok {
			unknown++
		}
		if ok && *fast > 0 && c.Seconds > *fast {
			fastOut++
			continue
		}
		sel = append(sel, t)
	}
	if *fast > 0 {
		scope = "subset"
		if *maxUnknown >= 0 && len(pre) > 0 && float64(unknown) > *maxUnknown*float64(len(pre)) {
			return nil, "", 0, 0, fmt.Errorf("%d of %d tests have no recorded cost (more than %.0f%%): -fast would run an unbounded selection; refresh the cost file with a full -update-costs run, or pass -max-unknown -1", unknown, len(pre), 100**maxUnknown)
		}
	}
	if len(sel) == 0 {
		return nil, "", 0, 0, fmt.Errorf("the selection matches no test")
	}
	return sel, scope, fastOut, unknown, nil
}

// gate turns per-test results into the verdict. Every selected test gets exactly one final status.
func gate(ev *evidence, inventory, sel []string, results map[string]*result, policy *skipPolicy, base map[string]string, acks map[string]string, prior map[string]priorFailure) {
	var ar *regexp.Regexp
	if *allowSkip != "" {
		ar = regexp.MustCompile(*allowSkip)
	}
	failing := map[string]bool{}
	fail := func(t, why string) {
		if !failing[t] {
			failing[t] = true
			ev.Failed = append(ev.Failed, t)
		}
		if why != "" {
			ev.Notes = append(ev.Notes, why)
		}
	}
	ack := func(kind, t string) bool {
		if r, ok := acks[kind+" "+t]; ok {
			ev.AcksUsed = append(ev.AcksUsed, kind+" "+t+": "+r)
			return true
		}
		return false
	}
	seen := map[string]bool{}
	for _, t := range sel {
		if seen[t] {
			die("duplicate test in the selection: " + t)
		}
		seen[t] = true
		r := results[t]
		if r == nil {
			st := stNotRun
			if ev.Interrupted {
				st = stCanceled
			}
			ev.NotRun = append(ev.NotRun, t)
			r = &result{Test: t, Status: st, Output: "not run (the run was cancelled or ended first)"}
			results[t] = r
		}
		if r.Status == stSkip && r.SkipReason == "" {
			r.SkipReason = skipReason(r.Output)
		}
		ev.Statuses[r.Status]++
		switch r.Status {
		case stPass:
			ev.Passed++
		case stSkip:
			ev.Skipped = append(ev.Skipped, t)
			switch {
			case policy != nil:
				if rule, why := policy.allows(*mode, t, r.Output); rule != nil {
					r.SkipRule = fmt.Sprintf("%s:%d", filepath.Base(policy.path), rule.Line)
				} else {
					ev.UnexpectedSkip = append(ev.UnexpectedSkip, t)
					fail(t, "unexpected skip of "+t+": "+why+" (printed: "+r.SkipReason+")")
				}
			case ar != nil:
				if !ar.MatchString(t) {
					ev.UnexpectedSkip = append(ev.UnexpectedSkip, t)
					fail(t, "skipped but not allowed: "+t)
				}
			case *strict:
				ev.UnexpectedSkip = append(ev.UnexpectedSkip, t)
				fail(t, "skip without a policy: "+t)
			}
		default:
			fail(t, "")
		}
		if pf, ok := prior[t]; ok && (r.Status == stPass || r.Status == stSkip) {
			ev.PriorFailures = append(ev.PriorFailures, pf)
			if *strict && !ack("prior-failure", t) {
				fail(t, fmt.Sprintf("%s %s now but ended %s in run %s for the same identity: investigate, then acknowledge (prior-failure) or fix", t, strings.ToUpper(r.Status), strings.ToUpper(pf.Status), pf.Run))
			}
		}
		ev.Results = append(ev.Results, *r)
		if r.Cached {
			ev.Reused++
			ev.ReusedFrom[r.Run]++
		} else {
			ev.Fresh++
			ev.CPUSec += r.Seconds
			ev.BusyCPUSec += r.CPU
		}
	}
	if base != nil {
		d := compareBaseline(base, inventory, results)
		if ev.Scope != "full" { // a subset says nothing about removed or added tests
			d.Removed, d.Added = nil, nil
		}
		ev.Baseline = &d
		for _, t := range d.Removed {
			if !ack("removed", t) {
				ev.Notes = append(ev.Notes, "test removed since the baseline: "+t)
				if *strict {
					ev.Failed = append(ev.Failed, t)
				}
			}
		}
		for _, t := range d.PassToSkip {
			if !ack("pass-to-skip", t) {
				fail(t, "PASS in the baseline, SKIP now: "+t)
			}
		}
	}
	sort.Strings(ev.UnexpectedSkip)
	switch {
	case ev.Interrupted:
		ev.Exit = 130
	case len(ev.Failed) > 0:
		ev.Exit = 1
	}
}

// costRefreshRefusal says why this run may not rewrite the cost database ("" = it may).
func costRefreshRefusal(ev *evidence, scope string) string {
	switch {
	case scope != "full":
		return "the selection is a subset; a partial refresh would drop or misstate other tests"
	case ev.Interrupted || len(ev.NotRun) > 0:
		return "the run is incomplete"
	case ev.Statuses[stFail]+ev.Statuses[stTimeout]+ev.Statuses[stInfra] > 0:
		return "the run has failures"
	}
	return ""
}

func raceTag(r bool) string {
	if r {
		return "-race"
	}
	return ""
}

var rootOnce sync.Once
var rootPath string

func rootDir() string {
	rootOnce.Do(func() {
		wd, _ := os.Getwd()
		for d := wd; ; d = filepath.Dir(d) {
			if _, err := os.Stat(filepath.Join(d, "zeros3.go")); err == nil {
				rootPath = d
				return
			}
			if d == "/" {
				rootPath = wd
				return
			}
		}
	})
	return rootPath
}

// listTests returns the top-level tests, fuzz targets and examples of the binary, validated: every name is a Go test
// identifier and none repeats, so an exact-match selection can address each one alone.
func listTests(bin string, env []string, root string) ([]string, error) {
	cmd := exec.Command(bin, "-test.list", ".*")
	cmd.Dir = root
	cmd.Env = env
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("listing tests: %v %s", err, tail(stderr.String(), 2000))
	}
	var ts []string
	seen := map[string]bool{}
	for _, l := range strings.Fields(string(out)) {
		if strings.HasPrefix(l, "Benchmark") {
			continue
		}
		if !testName.MatchString(l) {
			return nil, fmt.Errorf("listing tests: unexpected entry %q", l)
		}
		if seen[l] {
			return nil, fmt.Errorf("listing tests: %s listed twice", l)
		}
		seen[l] = true
		ts = append(ts, l)
	}
	sort.Strings(ts)
	return ts, nil
}

// loadCosts reads the cost database. A missing file is an empty database; a malformed one is an error, never
// silently empty (that would make every test "unknown" and -fast unbounded).
func loadCosts(p string) (map[string]costEntry, error) {
	m := map[string]costEntry{}
	b, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("cost database %s is malformed: %v", p, err)
	}
	for t, c := range m {
		if !testName.MatchString(t) || c.Seconds < 0 || math.IsNaN(c.Seconds) || math.IsInf(c.Seconds, 0) || c.CPU < 0 || c.RSSMiB < 0 || c.DiskMiB < 0 {
			return nil, fmt.Errorf("cost database %s: invalid entry %q %+v", p, t, c)
		}
	}
	return m, nil
}

func costOf(r *result) costEntry {
	return costEntry{Seconds: float64(int(r.Seconds*100+0.5)) / 100, CPU: float64(int(r.CPU*100+0.5)) / 100, RSSMiB: r.MaxRSS / 1024, DiskMiB: r.DiskMiB}
}

// addCostEntries adds the measurements of tests the database lacks (tests added since the last full refresh) and
// leaves every existing entry as it is; the sidecar lists each addition with the run and binary it came from.
func addCostEntries(p string, res map[string]*result, ev *evidence) (int, error) {
	m, err := loadCosts(p)
	if err != nil {
		return 0, err
	}
	var added []string
	for t, r := range res {
		if _, ok := m[t]; !ok {
			m[t] = costOf(r)
			added = append(added, t)
		}
	}
	if len(added) == 0 {
		return 0, nil
	}
	b, _ := json.MarshalIndent(m, "", " ")
	if err := writeAtomic(p, append(b, '\n')); err != nil {
		return 0, err
	}
	mp := strings.TrimSuffix(p, ".json") + ".meta.json"
	meta := map[string]any{}
	if mb, err := os.ReadFile(mp); err == nil {
		if err := json.Unmarshal(mb, &meta); err != nil {
			return 0, fmt.Errorf("cost sidecar %s is malformed: %v", mp, err)
		}
	}
	adds, _ := meta["additions"].([]any)
	meta["additions"] = append(adds, map[string]any{"entries": len(added), "run": ev.RunID, "test_binary_sha256": ev.BinHash,
		"git_head": ev.GitHead, "go_version": ev.GoVer, "cpus": ev.CPUs, "jobs": ev.Jobs, "measured": ev.Started})
	meta["entries"] = len(m)
	mb, _ := json.MarshalIndent(meta, "", " ")
	return len(added), writeAtomic(mp, append(mb, '\n'))
}

// saveCosts writes the database atomically, with a sidecar naming the run and binary it was measured from.
func saveCosts(p string, res map[string]*result, ev *evidence) error {
	m := map[string]costEntry{}
	for t, r := range res {
		m[t] = costOf(r)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(m, "", " ")
	if err := writeAtomic(p, append(b, '\n')); err != nil {
		return err
	}
	meta := map[string]any{"entries": len(m), "mode": ev.Mode, "run": ev.RunID, "test_binary_sha256": ev.BinHash, "git_head": ev.GitHead,
		"go_version": ev.GoVer, "cpus": ev.CPUs, "jobs": ev.Jobs, "measured": ev.Started, "fresh": ev.Fresh, "reused_same_identity": ev.Reused}
	mb, _ := json.MarshalIndent(meta, "", " ")
	return writeAtomic(strings.TrimSuffix(p, ".json")+".meta.json", append(mb, '\n'))
}

func mustJSON(v any) []byte {
	b, err := json.MarshalIndent(v, "", " ")
	must(err)
	return b
}

func memAvailMiB() int64 {
	b, _ := os.ReadFile("/proc/meminfo")
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "MemAvailable:") {
			f := strings.Fields(l)
			kb, _ := strconv.ParseInt(f[1], 10, 64)
			return kb / 1024
		}
	}
	return 4096
}

func runCmd(dir string, env []string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return out.String(), fmt.Errorf("%s %v: %v\n%s", name, args, err, errb.String())
	}
	return out.String(), nil
}

func run(dir string, env []string, name string, args ...string) string {
	out, err := runCmd(dir, env, name, args...)
	must(err)
	return out
}

func runErr(dir string, env []string, name string, args ...string) error {
	_, err := runCmd(dir, env, name, args...)
	return err
}

// runOpt is for identity metadata that may legitimately be unavailable (no git checkout).
func runOpt(dir string, name string, args ...string) string {
	out, _ := runCmd(dir, nil, name, args...)
	return out
}

// tail keeps the head and the end of long output: the cause of a crash is at the start of its dump.
func tail(s string, n int) string {
	if len(s) > n {
		return s[:n/2] + "\n...[output truncated]...\n" + s[len(s)-n/2:]
	}
	return s
}

func must(err error) {
	if err != nil {
		die(err.Error())
	}
}

func die(m string) {
	fmt.Fprintln(os.Stderr, "t1run:", m)
	os.Exit(2)
}
