package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"testing"
	"time"
)

func TestMA609PostRetirementAttribution(t *testing.T) {
	out := os.Getenv("MA609_PROFILE")
	if out == "" {
		t.Skip("set path and mode for dedicated audit profile")
	}
	mode := os.Getenv("MA609_MODE")
	if mode != "steady" && mode != "retire" {
		t.Fatal("unexpected profiling mode")
	}
	g1CDCSpecific(t, "cdcbaseline")
	s, _ := df49LooseStore(t)
	defer s.Close()
	const n, reps = 4096, 96
	var batch [][]byte
	for i := range n {
		b := b4Body(609000+i, 4096)
		_, e := s.PutObject("b", fmt.Sprintf("o-%05d", i), b, "application/octet-stream", nil)
		mustOK(t, e)
		batch = append(batch, b)
		if len(batch) == 64 {
			fb07AddRawPack(t, s, batch...)
			batch = batch[:0]
		}
	}
	var retired []int32
	for j := range reps {
		p, _ := fb07AddRawPack(t, s, b4Body(619000+j, 1024))
		st := s.packSnap()
		i := len(st.packs) - 1
		if st.packs[i].id != p.id {
			t.Fatal("unexpected fixture pack order")
		}
		retired = append(retired, int32(i))
	}
	rr, rep := df49Mark(t, s, true)
	if !rr.OK() || s.graph == nil || s.graph.chunks.live != n || len(s.graph.loose) != 0 {
		t.Fatalf("unexpected baseline %+v", rep)
	}
	// Settle the captured pack set before the first sample.
	rr, rep = df49Mark(t, s, true)
	if !rr.OK() || rep.GraphMark != "delta" {
		t.Fatalf("failed to settle %+v", rep)
	}
	runtime.GC()
	f, e := os.Create(out)
	mustOK(t, e)
	mustOK(t, pprof.StartCPUProfile(f))
	profiling := true
	defer func() {
		if profiling {
			pprof.StopCPUProfile()
			f.Close()
		}
	}()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	cpu, wall := ma483CPU(t), time.Now()
	var checks, reads int
	for i := range reps {
		if mode == "retire" {
			s.packMu.Lock()
			st := s.packSnap()
			s.packSt.Store(st.withoutPacks(retired[i : i+1]))
			s.packMu.Unlock()
		}
		rr, rep = df49Mark(t, s, true)
		if !rr.OK() || rep.GraphMark != "delta" {
			t.Fatalf("mark %d %+v", i, rep)
		}
		if mode == "retire" && rep.GraphChecks != n {
			t.Fatalf("mandatory proof omitted at %d: %d", i, rep.GraphChecks)
		}
		if mode == "steady" && rep.GraphChecks != 0 {
			t.Fatalf("steady mark unexpectedly checked: %d", rep.GraphChecks)
		}
		checks += rep.GraphChecks
		reads += rep.GraphReads
	}
	dur, elapsed := ma483CPU(t)-cpu, time.Since(wall)
	runtime.ReadMemStats(&b)
	pprof.StopCPUProfile()
	profiling = false
	mustOK(t, f.Close())
	df49Check(t, s, "after profile", rr)
	t.Logf("MA609 mode=%s marks=%d checks=%d reads=%d cpuNS=%d wallNS=%d allocB=%d", mode, reps, checks, reads, dur, elapsed, b.TotalAlloc-a.TotalAlloc)
}
