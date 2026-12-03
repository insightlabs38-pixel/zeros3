package main

// F12 overlay (audit evidence, not engine code): cost of one DF27 scoped
// optimize slice as the rest of the store grows. Copy next to zeros3.go at
// the audited source and run with ZEROS3_F12_SLICE=1 (sizes in
// ZEROS3_F12_SLICE_N, comma separated; rows to ZEROS3_F12_OUT).

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime/pprof"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type f12Usage struct {
	wall  time.Duration
	cpu   time.Duration
	syscr int64
	rchar int64
}

func f12IO() (syscr, rchar int64) {
	b, _ := os.ReadFile("/proc/self/io")
	for _, l := range strings.Split(string(b), "\n") {
		k, v, _ := strings.Cut(l, ": ")
		n, _ := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		switch k {
		case "syscr":
			syscr = n
		case "rchar":
			rchar = n
		}
	}
	return
}

func f12Measure(fn func()) f12Usage {
	var r0, r1 syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r0)
	c0, b0 := f12IO()
	t0 := time.Now()
	fn()
	w := time.Since(t0)
	syscall.Getrusage(syscall.RUSAGE_SELF, &r1)
	c1, b1 := f12IO()
	cpu := time.Duration(r1.Utime.Nano()+r1.Stime.Nano()-r0.Utime.Nano()-r0.Stime.Nano()) * time.Nanosecond
	return f12Usage{w, cpu, c1 - c0, b1 - b0}
}

func TestF12ScopedSliceScaling(t *testing.T) {
	if os.Getenv("ZEROS3_F12_SLICE") == "" {
		t.Skip("set ZEROS3_F12_SLICE=1")
	}
	sizes := []int{64, 256, 1024}
	if v := os.Getenv("ZEROS3_F12_SLICE_N"); v != "" {
		sizes = nil
		for _, f := range strings.Split(v, ",") {
			n, err := strconv.Atoi(f)
			mustOK(t, err)
			sizes = append(sizes, n)
		}
	}
	var out *os.File
	if p := os.Getenv("ZEROS3_F12_OUT"); p != "" {
		f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		mustOK(t, err)
		defer f.Close()
		out = f
	}
	ctx := context.Background()
	for _, fams := range sizes {
		dir := t.TempDir()
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		// Each family: two keys, two versions each, of a shared 32 KiB text.
		for f := range fams {
			base := b5Text(uint64(9100+f), 32<<10)
			for k := range 2 {
				v := b5Mutate(base, uint64(f*10+k), 4)
				for ver := range 2 {
					v = b5Mutate(v, uint64(f*100+k*10+ver), 3)
					_, err := s.PutObject("b", fmt.Sprintf("fam%05d/k%d", f, k), v, "text/plain", nil)
					mustOK(t, err)
				}
			}
		}
		pol := defaultServeOptimizePolicy()
		pol.WorkBudget = 0
		var conv OptimizeReport
		build := f12Measure(func() {
			for range 6 {
				conv, err = s.AuthorityOptimize(ctx, pol)
				mustOK(t, err)
				if len(conv.Changes) == 0 && conv.Deferred == 0 {
					break
				}
			}
		})
		// One new version in the first family, then one scoped slice
		// (what the scheduler runs when only that family is due), then an
		// unchanged whole-store pass for comparison.
		nv := b5Mutate(b5Text(9100, 32<<10), 77, 5)
		_, err = s.PutObject("b", "fam00000/k0", nv, "text/plain", nil)
		mustOK(t, err)
		sp := defaultServeOptimizePolicy()
		sp.scopes = []optScope{{Bucket: "b", Prefix: "fam00000/"}}
		var sr, wr, sr2 OptimizeReport
		scoped := f12Measure(func() { sr, err = s.AuthorityOptimize(ctx, sp) })
		mustOK(t, err)
		if pp := os.Getenv("ZEROS3_F12_PROF"); pp != "" {
			pf, perr := os.Create(fmt.Sprintf("%s-%d.pprof", pp, fams))
			mustOK(t, perr)
			mustOK(t, pprof.StartCPUProfile(pf))
			defer pf.Close()
		}
		scoped2 := f12Measure(func() { sr2, err = s.AuthorityOptimize(ctx, sp) })
		if os.Getenv("ZEROS3_F12_PROF") != "" {
			pprof.StopCPUProfile()
		}
		mustOK(t, err)
		wp := defaultServeOptimizePolicy()
		if pp := os.Getenv("ZEROS3_F12_PROF"); pp != "" {
			pf, perr := os.Create(fmt.Sprintf("%s-whole-%d.pprof", pp, fams))
			mustOK(t, perr)
			mustOK(t, pprof.StartCPUProfile(pf))
			defer pf.Close()
		}
		whole := f12Measure(func() { wr, err = s.AuthorityOptimize(ctx, wp) })
		if os.Getenv("ZEROS3_F12_PROF") != "" {
			pprof.StopCPUProfile()
		}
		mustOK(t, err)
		row := map[string]any{
			"families": fams, "contents": fams * 4, "converge_cpu_s": build.cpu.Seconds(), "converge_nodes": conv.Nodes,
			"scoped_nodes": sr.Nodes, "scoped_changes": len(sr.Changes), "scoped_applied": sr.Applied,
			"scoped_wall_s": scoped.wall.Seconds(), "scoped_cpu_s": scoped.cpu.Seconds(), "scoped_syscr": scoped.syscr, "scoped_rchar": scoped.rchar,
			"scoped_unchanged_nodes": sr2.Nodes, "scoped_unchanged_cpu_s": scoped2.cpu.Seconds(), "scoped_unchanged_syscr": scoped2.syscr, "scoped_unchanged_rchar": scoped2.rchar,
			"whole_nodes": wr.Nodes, "whole_changes": len(wr.Changes), "whole_cpu_s": whole.cpu.Seconds(), "whole_syscr": whole.syscr, "whole_rchar": whole.rchar,
		}
		line, _ := json.Marshal(row)
		t.Logf("%s", line)
		if out != nil {
			fmt.Fprintf(out, "%s\n", line)
		}
		mustOK(t, s.Close())
	}
}
