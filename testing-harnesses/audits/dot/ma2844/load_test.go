package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func ma2844Tiny(t *testing.T, dir string) []string {
	t.Helper()
	r := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	var paths []string
	for p := 0; p < 8; p++ {
		b, e := s.newPackBuilder(tierHot, nil, 96)
		mustOK(t, e)
		for i := 0; i < 96; i++ {
			k := (p*96 + i) * 64
			d := r[k : k+64]
			b.Add(sha256.Sum256(d), d)
		}
		path, rows, e := b.Finish()
		mustOK(t, e)
		if len(rows) != 96 {
			t.Fatal("tiny fixture did not emit exact record count")
		}
		dst := filepath.Join(dir, fmt.Sprintf("%x", b.sum)+packFileSuffix)
		mustOK(t, os.Rename(path, dst))
		paths = append(paths, dst)
	}
	return paths
}

func TestMA2844PackWorkerSequence(t *testing.T) {
	shape := os.Getenv("MA2844_SHAPE")
	if shape == "" {
		t.Skip("pack index-worker scope")
	}
	wide, mid := os.Getenv("MA2844_WIDE"), os.Getenv("MA2844_MID")
	tiny := ma2844Tiny(t, t.TempDir())
	ns := 96
	paths := tiny
	loops := 320
	switch shape {
	case "fresh-tiny", "wide-tiny":
	case "wide-mid":
		ns, paths, loops = 4096, []string{mid}, 80
	case "wide":
		ns, paths, loops = 210434, []string{wide}, 8
	default:
		t.Fatal(shape)
	}
	type evidence struct {
		id   string
		rows []locRec
	}
	ref := map[string]evidence{}
	for _, f := range paths {
		rows := make([]locRec, ns)
		var old packIndexWorker
		info, lo, hi, e := old.load(f, rows, 0, tierHot)
		mustOK(t, e)
		if lo != 0 || hi != ns {
			t.Fatal("expected all ordinary records", lo, hi, ns)
		}
		ref[f] = evidence{info.id, rows}
	}
	worker := packIndexWorker{}
	if shape != "fresh-tiny" {
		out := make([]locRec, 210434)
		_, lo, hi, e := worker.load(wide, out, 0, tierHot)
		mustOK(t, e)
		if lo != 0 || hi != len(out) {
			t.Fatal("wide preflight record count")
		}
	}
	out := make([]locRec, ns)
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	start, w0 := df72CPU(), time.Now()
	var tail string
	total := 0
	for i := 0; i < loops; i++ {
		path := paths[i%len(paths)]
		info, lo, hi, e := worker.load(path, out, 0, tierHot)
		if e != nil || lo != 0 || hi != ns || info.id != ref[path].id {
			t.Fatalf("native load differs %v %d %d", e, lo, hi)
		}
		total += worker.seen.hits
		tail = path
	}
	cpu, wall := df72CPU()-start, time.Since(w0)
	runtime.ReadMemStats(&z)
	if !slices.Equal(out, ref[tail].rows) {
		t.Fatal("timed final rows differ")
	}
	for _, f := range paths {
		info, lo, hi, e := worker.load(f, out, 0, tierHot)
		mustOK(t, e)
		if lo != 0 || hi != ns || info.id != ref[f].id || !slices.Equal(out, ref[f].rows) {
			t.Fatal("exact ordered locator rows differ")
		}
	}
	t.Logf("MA2844 shape=%s arm=%s pair=%s rows=%d reps=%d hits=%d exact=%s alloc=%d cpu=%d wall=%d", shape, os.Getenv("MA2843_MODE"), os.Getenv("MA2844_PAIR"), ns, loops, total, ref[tail].id, z.TotalAlloc-a.TotalAlloc, cpu.Nanoseconds(), wall.Nanoseconds())
}
