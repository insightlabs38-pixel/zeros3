//go:build f9canon && df25bench

package main

// F9 part C (audit harness): what a structural (canonical .tgz) planning pass costs, and whether a second pass
// on the same store reuses it. For each policy, on a fresh copy of the family's CDC fixture: two plan-only passes
// (the second sees the first pass's plan cache) and one apply pass, each with wall, process CPU, bytes the process
// wrote (/proc/self/io write_bytes) and the report's canonical and reuse counters.
//
//	ZEROS3_B6_FX=fx F9_FAMILY=ts-tgz F9_WORK=dir F9_OUT=out.jsonl go test -tags f9canon,df25bench,b6bench,... -run TestF9Canon .

import (
	"context"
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

func f9ProcWrite() int64 {
	b, _ := os.ReadFile("/proc/self/io")
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "write_bytes: "); ok {
			n, _ := strconv.ParseInt(v, 10, 64)
			return n
		}
	}
	return -1
}

func f9CPU() float64 {
	var ru syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return float64(ru.Utime.Nano()+ru.Stime.Nano()) / 1e9
}

func TestF9Canon(t *testing.T) {
	fx, fam, work, out := os.Getenv("ZEROS3_B6_FX"), os.Getenv("F9_FAMILY"), os.Getenv("F9_WORK"), os.Getenv("F9_OUT")
	if fx == "" || fam == "" || work == "" || out == "" {
		t.Skip("set ZEROS3_B6_FX, F9_FAMILY, F9_WORK, F9_OUT")
	}
	f, err := os.OpenFile(out, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	mustOKTB(t, err)
	defer f.Close()
	enc := json.NewEncoder(f)
	pols := map[string]OptimizePolicy{
		"def-archive": {Profile: "archive"},
		"st-archive":  {Profile: "archive", AllowDelta: true, AllowRep: true, Canonical: true, Splice: true, Executables: true},
	}
	for _, name := range strings.Split(os.Getenv("F9_POLICIES"), ",") {
		pol := pols[name]
		dir := filepath.Join(work, fam+"-"+name)
		_ = os.RemoveAll(dir)
		mustOKTB(t, exec.Command("cp", "-a", filepath.Join(fx, fam, "cdc"), dir).Run())
		for _, p := range []string{"LOCK"} {
			_ = os.Remove(filepath.Join(dir, p))
		}
		s, done := b6Open(t, dir)
		for pass, apply := range []bool{false, false, true} {
			p := pol
			p.Apply = apply
			w0, c0, t0 := f9ProcWrite(), f9CPU(), time.Now()
			rep, err := s.AuthorityOptimize(context.Background(), p)
			mustOKTB(t, err)
			row := map[string]any{"family": fam, "policy": name, "pass": pass, "apply": apply,
				"wall_s": time.Since(t0).Seconds(), "cpu_s": f9CPU() - c0, "proc_write_bytes": f9ProcWrite() - w0,
				"canon": rep.Canon, "analysis_reused": rep.AnalysisReused, "encode_s": rep.EncodeSeconds,
				"candidate_s": rep.CandidateSeconds, "search_s": rep.SearchSeconds, "reuse": rep.Reuse, "planned_bytes": rep.Planned.Bytes, "applied": rep.Applied, "written": rep.Written, "seconds": rep.Seconds, "heap_mib": rep.HeapMiB}
			mustOKTB(t, enc.Encode(row))
			b, _ := json.Marshal(row)
			t.Log(string(b))
		}
		done()
	}
}
