package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Q1 failure injection: stale and foreign receipts, changed inputs, the strict gate (skip policy, baseline, flaky
// sequences), interruption and resumption, a killed runner and its orphans, concurrent runners, exact selection,
// unwritable evidence and invalid cost data. Each case uses its own copy of the fixture module and its own cache.

type fix struct {
	dir, cache string
}

func newFix(t *testing.T) *fix {
	t.Helper()
	setup(t)
	d := t.TempDir()
	f := &fix{dir: filepath.Join(d, "fix"), cache: filepath.Join(d, "cache")}
	os.MkdirAll(filepath.Join(f.dir, "testdata"), 0o755)
	os.WriteFile(filepath.Join(f.dir, "go.mod"), []byte("module negfix\n\ngo 1.21\n"), 0o644)
	os.WriteFile(filepath.Join(f.dir, "zeros3.go"), []byte("package main\n\nfunc main() {}\n"), 0o644)
	os.WriteFile(filepath.Join(f.dir, "neg_test.go"), []byte(fixTests), 0o644)
	os.WriteFile(filepath.Join(f.dir, "testdata", "input.txt"), []byte("v1\n"), 0o644)
	return f
}

func (f *fix) run(t *testing.T, env []string, args ...string) runResult {
	t.Helper()
	evf := filepath.Join(t.TempDir(), "ev.json")
	a := append([]string{"-root", f.dir, "-cache", f.cache, "-costs", "/nonexistent", "-evidence", evf, "-jobs", "2"}, args...)
	cmd := exec.Command(toolBin, a...)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	r := runResult{out: string(out)}
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		r.code = ee.ExitCode()
	}
	if b, err := os.ReadFile(evf); err == nil {
		json.Unmarshal(b, &r.ev)
	}
	return r
}

func (f *fix) file(t *testing.T, name, body string) string {
	p := filepath.Join(t.TempDir(), name)
	os.WriteFile(p, []byte(body), 0o644)
	return p
}

func TestStaleReceiptsAreNeverReused(t *testing.T) {
	f := newFix(t)
	if r := f.run(t, nil, "-run", "^TestNegFixMode$"); r.code != 0 || r.ev.Fresh != 1 {
		t.Fatalf("first run: %d\n%s", r.code, r.out)
	}
	if r := f.run(t, nil, "-run", "^TestNegFixMode$"); r.ev.Reused != 1 {
		t.Fatalf("identical rerun not reused:\n%s", r.out)
	}
	// a variable the sources read (not ZEROS3_*) is part of the identity: the old runner reused the pass here
	if r := f.run(t, []string{"NEGFIX_MODE=bad"}, "-run", "^TestNegFixMode$"); r.code == 0 || r.ev.Reused != 0 {
		t.Fatalf("changed source-read environment reused a pass:\n%s", r.out)
	}
	// a changed fixture file
	os.WriteFile(filepath.Join(f.dir, "testdata", "input.txt"), []byte("v2\n"), 0o644)
	if r := f.run(t, nil, "-run", "^TestNegFixMode$"); r.ev.Reused != 0 || r.ev.Fresh != 1 {
		t.Fatalf("changed fixture reused:\n%s", r.out)
	}
	// a different binary: the receipt of the old one is copied into the new identity's directory under the new name
	old := f.run(t, nil, "-run", "^TestNegFixMode$")
	src := filepath.Join(f.cache, "results", old.ev.EnvHash, "TestNegFixMode.json")
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(f.dir, "extra_test.go"), []byte("package main\n\nimport \"testing\"\n\nfunc TestAdded(t *testing.T) {}\n"), 0o644)
	nr := f.run(t, nil, "-run", "^TestNegFixMode$")
	if nr.ev.BinHash == old.ev.BinHash || nr.ev.Reused != 0 {
		t.Fatalf("new binary reused old results (bin %s vs %s)", nr.ev.BinHash[:12], old.ev.BinHash[:12])
	}
	os.WriteFile(filepath.Join(f.cache, "results", nr.ev.EnvHash, "TestNegFixMode.json"), b, 0o644)
	if r := f.run(t, nil, "-run", "^TestNegFixMode$"); r.ev.Reused != 0 {
		t.Fatalf("a receipt of another binary was accepted:\n%s", r.out)
	}
	// receipts that are not complete passes of this run lineage: skip, missing run id, failure
	for _, mut := range []func(m map[string]any){
		func(m map[string]any) { m["status"] = "skip" },
		func(m map[string]any) { delete(m, "run") },
		func(m map[string]any) { m["complete"] = false },
		func(m map[string]any) { m["test"] = "TestOK" },
	} {
		cur := f.run(t, nil, "-run", "^TestNegFixMode$")
		p := filepath.Join(f.cache, "results", cur.ev.EnvHash, "TestNegFixMode.json")
		var m map[string]any
		json.Unmarshal(mustRead(p), &m)
		mut(m)
		nb, _ := json.Marshal(m)
		os.WriteFile(p, nb, 0o644)
		if r := f.run(t, nil, "-run", "^TestNegFixMode$"); r.ev.Reused != 0 {
			t.Fatalf("mutated receipt %s accepted", nb)
		}
	}
}

func TestCorruptCachedBinaryIsRebuilt(t *testing.T) {
	f := newFix(t)
	r := f.run(t, nil, "-run", "^TestOK$")
	bins, _ := filepath.Glob(filepath.Join(f.cache, "bin", "normal-*.test"))
	if len(bins) != 1 {
		t.Fatalf("bins %v", bins)
	}
	os.WriteFile(bins[0], []byte("#!/bin/sh\necho PASS\n"), 0o755)
	r2 := f.run(t, nil, "-run", "^TestOK$")
	if r2.code != 0 || r2.ev.BinHash != r.ev.BinHash || !strings.Contains(r2.out, "did not match its recorded SHA-256") {
		t.Fatalf("tampered binary not rebuilt: %s vs %s\n%s", r2.ev.BinHash, r.ev.BinHash, r2.out)
	}
}

func TestStrictSkipPolicy(t *testing.T) {
	f := newFix(t)
	good := f.file(t, "p.tsv", "normal\tTestGated\tlab fixture absent\tZEROS3_NEG_FIXTURE\n")
	cases := []struct {
		name   string
		args   []string
		env    []string
		code   int
		unexp  int
		reason string
	}{
		{"strict without a rule", []string{"-strict", "-skip-policy", f.file(t, "e.tsv", "# none\n")}, nil, 1, 1, ""},
		{"exact rule", []string{"-strict", "-skip-policy", good}, nil, 0, 0, ""},
		{"rule for another mode", []string{"-strict", "-skip-policy", f.file(t, "m.tsv", "race\tTestGated\tlab fixture absent\tx\n")}, nil, 1, 1, ""},
		{"rule with another reason", []string{"-strict", "-skip-policy", f.file(t, "r.tsv", "*\tTestGated\tdisabled for now\tx\n")}, nil, 1, 1, ""},
		{"fixture present: the test runs and passes", []string{"-strict", "-skip-policy", good}, []string{"ZEROS3_NEG_FIXTURE=1"}, 0, 0, ""},
		{"regexp in the policy is refused", []string{"-strict", "-skip-policy", f.file(t, "x.tsv", "*\tTest.*\tx\tx\n")}, nil, 2, 0, ""},
		{"blanket allow-skip refused under strict", []string{"-strict", "-skip-policy", good, "-allow-skip", ".*"}, nil, 2, 0, ""},
		{"non-strict reports the skip", nil, nil, 0, 0, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := f.run(t, c.env, append([]string{"-run", "^(TestGated|TestOK)$"}, c.args...)...)
			if r.code != c.code || len(r.ev.UnexpectedSkip) != c.unexp {
				t.Fatalf("exit %d unexpected %v, want %d/%d\n%s", r.code, r.ev.UnexpectedSkip, c.code, c.unexp, r.out)
			}
		})
	}
	r := f.run(t, nil, "-run", "^(TestGated|TestOK)$", "-strict", "-skip-policy", good)
	for _, x := range r.ev.Results {
		if x.Test == "TestGated" && (x.SkipReason != "ZEROS3_NEG_FIXTURE not set: lab fixture absent" || x.SkipRule != "p.tsv:1") {
			t.Fatalf("skip evidence %+v", x)
		}
	}
}

func TestStrictBaselineAndAcks(t *testing.T) {
	f := newFix(t)
	pol := f.file(t, "p.tsv", "normal\tTestGated\tlab fixture absent\tZEROS3_NEG_FIXTURE\n")
	base := f.file(t, "base.txt", "--- PASS: TestOK 0.01\n--- PASS: TestGated 0.01\n--- PASS: TestRemovedLongAgo 0.2\n")
	r := f.run(t, nil, "-run", "^(TestGated|TestOK)$", "-strict", "-skip-policy", pol, "-baseline", base)
	if r.code != 1 || r.ev.Baseline == nil || len(r.ev.Baseline.PassToSkip) != 1 || len(r.ev.Baseline.Removed) != 0 {
		t.Fatalf("PASS->SKIP must fail a strict subset run (removed is not judged on a subset): %d %+v\n%s", r.code, r.ev.Baseline, r.out)
	}
	ack := f.file(t, "ack.tsv", "pass-to-skip\tTestGated\tfixture moved to the lab lane\n")
	if r := f.run(t, nil, "-run", "^(TestGated|TestOK)$", "-strict", "-skip-policy", pol, "-baseline", base, "-ack", ack); r.code != 0 || len(r.ev.AcksUsed) != 1 {
		t.Fatalf("acknowledged PASS->SKIP: %d\n%s", r.code, r.out)
	}
	// a full run judges removed tests; the other failing fixtures are excluded by environment-free means: a policy
	// cannot help them, so this run fails for them too; only the removed test's accounting is checked here
	full := f.run(t, []string{"ZEROS3_NEG_FIXTURE=1"}, "-strict", "-skip-policy", pol, "-baseline", base, "-test-timeout", "3s")
	if full.ev.Scope != "full" || full.ev.Baseline == nil || len(full.ev.Baseline.Removed) != 1 || !contains(full.ev.Failed, "TestRemovedLongAgo") {
		t.Fatalf("removed test not reported: %+v failed %v", full.ev.Baseline, full.ev.Failed)
	}
}

func TestFlakySequenceIsNotGreen(t *testing.T) {
	f := newFix(t)
	flag := filepath.Join(t.TempDir(), "flaky")
	os.WriteFile(flag, nil, 0o644)
	env := []string{"T1_NEG_FLAKY=" + flag}
	pol := f.file(t, "p.tsv", "# none\n")
	if r := f.run(t, env, "-run", "^TestFlaky$", "-strict", "-skip-policy", pol); r.code != 1 {
		t.Fatalf("failing run exit %d", r.code)
	}
	os.Remove(flag)
	r := f.run(t, env, "-run", "^TestFlaky$", "-strict", "-skip-policy", pol)
	if r.code != 1 || len(r.ev.PriorFailures) != 1 || r.ev.Statuses["pass"] != 1 {
		t.Fatalf("FAIL then PASS accepted by the strict gate: %d %+v\n%s", r.code, r.ev.PriorFailures, r.out)
	}
	// -fresh does not erase the history
	if r := f.run(t, env, "-run", "^TestFlaky$", "-strict", "-skip-policy", pol, "-fresh"); r.code != 1 {
		t.Fatalf("-fresh erased the failure history")
	}
	ack := f.file(t, "ack.tsv", "prior-failure\tTestFlaky\tinjected by the test fixture flag file\n")
	if r := f.run(t, env, "-run", "^TestFlaky$", "-strict", "-skip-policy", pol, "-ack", ack); r.code != 0 {
		t.Fatalf("acknowledged prior failure: %d\n%s", r.code, r.out)
	}
	// non-strict runs report it without failing
	if r := f.run(t, env, "-run", "^TestFlaky$"); r.code != 0 || len(r.ev.PriorFailures) != 1 {
		t.Fatalf("non-strict: %d %+v", r.code, r.ev.PriorFailures)
	}
}

func TestStatusesAreDistinct(t *testing.T) {
	f := newFix(t)
	r := f.run(t, nil, "-run", "^(TestHang|TestOK)$", "-test-timeout", "2s", "-batch", "0")
	if r.code != 1 || r.ev.Statuses["timeout"] != 1 || r.ev.Statuses["pass"] != 1 {
		t.Fatalf("timeout: %d %v\n%s", r.code, r.ev.Statuses, r.out)
	}
	r = f.run(t, nil, "-run", "^TestFail$")
	if r.ev.Statuses["fail"] != 1 {
		t.Fatalf("fail: %v", r.ev.Statuses)
	}
}

func TestExactSelectionAndExamples(t *testing.T) {
	f := newFix(t)
	log := filepath.Join(t.TempDir(), "log")
	tests := f.file(t, "tests.txt", "TestA\nTestÜber\nExample_hello\n")
	r := f.run(t, []string{"T1_NEG_LOG=" + log}, "-tests", tests)
	if r.code != 0 || r.ev.Selected != 3 || r.ev.Statuses["pass"] != 3 || r.ev.Scope != "subset" {
		t.Fatalf("exact selection: %d %+v\n%s", r.code, r.ev.Statuses, r.out)
	}
	ran := strings.Fields(string(mustRead(log)))
	if contains(ran, "TestAB") || !contains(ran, "TestA") || !contains(ran, "TestÜber") {
		t.Fatalf("selection TestA overlapped or missed: %v", ran)
	}
	if r := f.run(t, nil, "-tests", f.file(t, "bad.txt", "TestA\nTestNoSuch\n")); r.code != 2 {
		t.Fatalf("absent name accepted: %d", r.code)
	}
	full := f.run(t, nil, "-run", "^Example")
	if full.ev.Selected != 1 || full.ev.Statuses["pass"] != 1 {
		t.Fatalf("examples are not in the inventory: %+v", full.ev)
	}
}

func TestInterruptAndResume(t *testing.T) {
	f := newFix(t)
	log := filepath.Join(t.TempDir(), "log")
	env := []string{"T1_NEG_LOG=" + log}
	tests := f.file(t, "tests.txt", "TestLong1\nTestLong2\nTestLong3\nTestLong4\n")
	evf := filepath.Join(t.TempDir(), "ev.json")
	cmd := exec.Command(toolBin, "-root", f.dir, "-cache", f.cache, "-costs", "/nonexistent", "-evidence", evf, "-jobs", "1", "-batch", "0", "-tests", tests)
	cmd.Env = append(os.Environ(), env...)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// one job, equal (unknown) costs: the tests run in name order; interrupt while the third runs
	for i := 0; i < 300 && !strings.Contains(string(mustRead(log)), "TestLong3"); i++ {
		time.Sleep(100 * time.Millisecond)
	}
	cmd.Process.Signal(syscall.SIGTERM)
	err := cmd.Wait()
	if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 130 {
		t.Fatalf("interrupted exit %v", err)
	}
	var ev evidence
	json.Unmarshal(mustRead(evf), &ev)
	done := ev.Statuses["pass"]
	if !ev.Interrupted || done != 2 || ev.Statuses["canceled"] != 2 {
		t.Fatalf("interrupted evidence %+v", ev.Statuses)
	}
	first := strings.Count(string(mustRead(log)), "\n")
	// resume: only what did not finish runs again
	r := f.run(t, env, "-tests", tests, "-jobs", "1")
	if r.code != 0 || r.ev.Reused != done || r.ev.Fresh != 4-done {
		t.Fatalf("resume reused %d fresh %d, want %d/%d\n%s", r.ev.Reused, r.ev.Fresh, done, 4-done, r.out)
	}
	lines := strings.Split(strings.TrimSpace(string(mustRead(log))), "\n")
	if len(lines)-first != 4-done {
		t.Fatalf("resume ran %d tests, want %d: %v", len(lines)-first, 4-done, lines)
	}
	for k, n := range r.ev.ReusedFrom {
		if k != ev.RunID || n != done {
			t.Fatalf("reused results attributed to %s x%d, want run %s", k, n, ev.RunID)
		}
	}
	// the interrupted run's journal survived and names every finished attempt
	j := mustRead(filepath.Join(f.cache, "runs", ev.RunID, "attempts.jsonl"))
	if strings.Count(string(j), "\n") < done {
		t.Fatalf("journal %s", j)
	}
}

func TestKilledRunnerOrphansAreSweptOnly(t *testing.T) {
	f := newFix(t)
	pidf := filepath.Join(t.TempDir(), "pid")
	// an unrelated process carrying a marker of another cache, and one carrying no marker: both must survive
	other := exec.Command("sleep", "120")
	other.Env = append(os.Environ(), "T1RUN_CACHE=/elsewhere", "T1RUN_RUN=x")
	plain := exec.Command("sleep", "120")
	for _, c := range []*exec.Cmd{other, plain} {
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		defer c.Process.Kill()
	}
	cmd := exec.Command(toolBin, "-root", f.dir, "-cache", f.cache, "-costs", "/nonexistent", "-fresh", "-run", "^TestSpawn$")
	cmd.Env = append(os.Environ(), "T1_NEG_PID="+pidf)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var pid int
	for i := 0; i < 150 && pid == 0; i++ {
		time.Sleep(200 * time.Millisecond)
		pid = atoi(string(mustRead(pidf)))
	}
	if pid == 0 {
		t.Fatal("test did not start its helper")
	}
	cmd.Process.Kill() // SIGKILL: no cleanup runs in the runner
	cmd.Wait()
	time.Sleep(300 * time.Millisecond)
	if !aliveProc(pid) {
		t.Fatal("the helper died with the runner: this case needs a surviving orphan")
	}
	// the next runner of the same cache removes it
	r := f.run(t, nil, "-run", "^TestOK$")
	time.Sleep(200 * time.Millisecond)
	if aliveProc(pid) {
		syscall.Kill(pid, syscall.SIGKILL)
		t.Fatalf("orphan of the killed run survived the next run\n%s", r.out)
	}
	if len(r.ev.OrphansKilled) == 0 {
		t.Fatal("orphan removal not recorded")
	}
	for _, c := range []*exec.Cmd{other, plain} {
		if !aliveProc(c.Process.Pid) {
			t.Fatal("an unrelated process was killed")
		}
	}
}

func aliveProc(pid int) bool {
	st, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	return err == nil && !strings.Contains(string(st), ") Z ")
}

func TestSameIdentityRunnersSerialize(t *testing.T) {
	f := newFix(t)
	log := filepath.Join(t.TempDir(), "log")
	env := []string{"T1_NEG_LOG=" + log}
	tests := f.file(t, "tests.txt", "TestLong1\nTestLong2\n")
	f.run(t, nil, "-run", "^TestOK$") // build once
	a := exec.Command(toolBin, "-root", f.dir, "-cache", f.cache, "-costs", "/nonexistent", "-jobs", "1", "-batch", "0", "-tests", tests)
	a.Env = append(os.Environ(), env...)
	a.Start()
	for i := 0; i < 100 && len(mustRead(log)) == 0; i++ {
		time.Sleep(100 * time.Millisecond)
	}
	if r := f.run(t, env, "-tests", tests, "-lock-wait", "0s"); r.code != 2 || !strings.Contains(r.out, "another runner holds this identity") {
		t.Fatalf("second runner did not refuse: %d\n%s", r.code, r.out)
	}
	r := f.run(t, env, "-tests", tests) // waits, then reuses everything the first published
	a.Wait()
	if r.code != 0 || r.ev.Reused != 2 || r.ev.Fresh != 0 {
		t.Fatalf("waiting runner: %d reused %d fresh %d\n%s", r.code, r.ev.Reused, r.ev.Fresh, r.out)
	}
	if n := strings.Count(string(mustRead(log)), "TestLong1"); n != 1 {
		t.Fatalf("TestLong1 ran %d times", n)
	}
}

func TestRecordsAndCostsFailClosed(t *testing.T) {
	f := newFix(t)
	if r := f.run(t, nil, "-run", "^TestOK$", "-evidence", "/dev/null/ev.json"); r.code != 2 {
		t.Fatalf("unwritable evidence: exit %d", r.code)
	}
	bad := f.file(t, "costs.json", `{"TestOK": {"s": -1}}`)
	if r := f.run(t, nil, "-run", "^TestOK$", "-costs", bad); r.code != 2 {
		t.Fatalf("invalid cost entry accepted: %d", r.code)
	}
	trunc := f.file(t, "costs2.json", `{"TestOK": {"s": 0.1}, "TestOK2"`)
	if r := f.run(t, nil, "-run", "^TestOK$", "-costs", trunc); r.code != 2 {
		t.Fatalf("truncated cost file accepted: %d", r.code)
	}
	// -fast with most costs unknown refuses instead of running an unbounded selection (F11 P2)
	few := f.file(t, "costs3.json", `{"TestOK": {"s": 0.1}}`)
	if r := f.run(t, nil, "-run", "^(TestOK|TestOK2|TestA)$", "-costs", few, "-fast", "1"); r.code != 2 || !strings.Contains(r.out, "no recorded cost") {
		t.Fatalf("-fast with 2 of 3 unknown: %d\n%s", r.code, r.out)
	}
	if r := f.run(t, nil, "-run", "^(TestOK|TestOK2|TestA)$", "-costs", few, "-fast", "1", "-max-unknown", "-1"); r.code != 0 || r.ev.Selected != 3 {
		t.Fatalf("-max-unknown -1: %d", r.code)
	}
	// a subset never rewrites the database; a normal run never writes race costs
	c := f.file(t, "costs-normal.json", `{"TestOK": {"s": 0.1}}`)
	before := string(mustRead(c))
	r := f.run(t, nil, "-run", "^TestOK2$", "-costs", c, "-update-costs")
	if string(mustRead(c)) != before || !strings.Contains(r.out, "costs not updated") {
		t.Fatalf("subset rewrote the cost database:\n%s", r.out)
	}
	if r := f.run(t, nil, "-run", "^TestOK$", "-costs", f.file(t, "costs-race.json", "{}"), "-update-costs"); r.code != 2 {
		t.Fatalf("normal run allowed to write race costs: %d", r.code)
	}
	// -add-costs adds the measured entries a subset lacks and changes no existing one; a failing run adds nothing,
	// and neither an authority run nor a race run adds to the normal database
	c = f.file(t, "costs-normal.json", `{"TestOK": {"s": 7.5}}`)
	if r := f.run(t, nil, "-run", "^(TestOK|TestOK2|TestFail)$", "-costs", c, "-add-costs"); !strings.Contains(r.out, "costs not added") || string(mustRead(c)) != `{"TestOK": {"s": 7.5}}` {
		t.Fatalf("a failing run added costs:\n%s", r.out)
	}
	r = f.run(t, nil, "-run", "^(TestOK|TestOK2|TestSkip)$", "-costs", c, "-add-costs")
	var m map[string]costEntry
	if err := json.Unmarshal(mustRead(c), &m); err != nil || r.code != 0 || len(m) != 3 || m["TestOK"].Seconds != 7.5 || m["TestOK2"].RSSMiB == 0 {
		t.Fatalf("add-costs: exit %d, database %+v (%v)\n%s", r.code, m, err, r.out)
	}
	var meta map[string]any
	if err := json.Unmarshal(mustRead(strings.TrimSuffix(c, ".json")+".meta.json"), &meta); err != nil || len(meta["additions"].([]any)) != 1 {
		t.Fatalf("add-costs sidecar: %v %v", meta, err)
	}
	for _, mode := range []string{"authority", "race"} {
		if r := f.run(t, nil, "-mode", mode, "-run", "^TestOK$", "-costs", c, "-add-costs"); r.code != 2 {
			t.Fatalf("%s run allowed to add normal costs: %d", mode, r.code)
		}
	}
}

func TestAmbientCloudCredentialsWithheld(t *testing.T) {
	f := newFix(t)
	os.WriteFile(filepath.Join(f.dir, "aws_test.go"), []byte("package main\n\nimport (\"os\"; \"testing\")\n\nfunc TestNoAWS(t *testing.T) {\n\tif os.Getenv(\"AWS_SECRET_ACCESS_KEY\") != \"\" {\n\t\tt.Fatal(\"credential reached the test\")\n\t}\n}\n"), 0o644)
	if r := f.run(t, []string{"AWS_SECRET_ACCESS_KEY=not-a-real-key"}, "-run", "^TestNoAWS$"); r.code != 0 || !strings.Contains(r.out, "withheld") {
		t.Fatalf("ambient AWS_* reached the test: %d\n%s", r.code, r.out)
	}
}

func TestSummaryIsABaseline(t *testing.T) {
	f := newFix(t)
	sum := filepath.Join(t.TempDir(), "s.tsv")
	if r := f.run(t, nil, "-run", "^(TestOK|TestGated)$", "-summary", sum); r.code != 0 {
		t.Fatalf("%d\n%s", r.code, r.out)
	}
	b, err := loadBaseline(sum)
	if err != nil || b["TestOK"] != "pass" || b["TestGated"] != "skip" || len(b) != 2 {
		t.Fatalf("summary as baseline: %v %v\n%s", b, err, mustRead(sum))
	}
}

func TestBrokenProductionBuildStops(t *testing.T) {
	f := newFix(t)
	os.WriteFile(filepath.Join(f.dir, "zeros3.go"), []byte("package main\n\nfunc main() { undefined() }\n"), 0o644)
	if r := f.run(t, nil, "-run", "^TestOK$"); r.code != 2 {
		t.Fatalf("broken helper build: exit %d\n%s", r.code, r.out)
	}
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
