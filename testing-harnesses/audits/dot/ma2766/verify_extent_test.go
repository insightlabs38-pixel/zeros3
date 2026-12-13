package main

import (
	"crypto/sha256"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA2766VerifyGroupedExtents(t *testing.T) {
	shape := os.Getenv("MA2766_SHAPE")
	if shape == "" {
		t.Skip("paired extent fixture only")
	}
	src := os.Getenv("MA2766_FIXTURE")
	defaults := shape == "default"
	dir := t.TempDir()
	if !defaults {
		dir = filepath.Join(dir, "store")
		mustOK(t, exec.Command("cp", "-a", src, dir).Run())
	}
	b9Grouped(t, 1<<20)
	var s *Store
	var err error
	if defaults {
		s, err = OpenStore(dir)
	} else {
		s, err = OpenStoreShared(dir)
	}
	mustOK(t, err)
	defer s.Close()
	if defaults {
		mustOK(t, s.ensureFeature(agFeature))
		f := make([][]byte, 0, 56000)
		for i := 0; i < 56000; i++ {
			_, _, frame := ma2763Frame(t, i)
			f = append(f, frame)
		}
		s.auth.pubMu.Lock()
		err = s.agAppend(f, nil)
		s.auth.pubMu.Unlock()
		mustOK(t, err)
	}
	h := sha256.New()
	checkGroups := func() {
		r := VerifyResult{JournalOK: true}
		s.agVerify(&r)
		if !r.OK() {
			t.Fatal("group verification issues", r.Issues)
		}
		b, e := json.Marshal(r)
		mustOK(t, e)
		h.Write(b)
	}
	checkStore := func(deep bool) {
		r, e := s.Verify(deep)
		mustOK(t, e)
		if !r.OK() {
			t.Fatal("whole verify", r.Issues)
		}
		b, e := json.Marshal(r)
		mustOK(t, e)
		h.Write(b)
	}
	// Only publish timings, not state; fixture directories remain untouched.
	var a, b runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&a)
	c, t0 := df72CPU(), time.Now()
	for j := 0; j < 5; j++ {
		checkGroups()
	}
	dt, cpu := time.Since(t0), df72CPU()-c
	runtime.ReadMemStats(&b)
	alloc := b.TotalAlloc - a.TotalAlloc
	var whole time.Duration
	var wholeAlloc uint64
	if !defaults {
		runtime.GC()
		runtime.ReadMemStats(&a)
		start := time.Now()
		checkStore(false)
		checkStore(true)
		whole = time.Since(start)
		runtime.ReadMemStats(&b)
		wholeAlloc = b.TotalAlloc - a.TotalAlloc
	}
	seq := b9Groups(t, dir)
	if len(seq) < 3 {
		t.Fatal("did not verify multiple groups", len(seq))
	}
	for _, p := range seq {
		f, e := os.Open(p)
		mustOK(t, e)
		_, e = io.Copy(h, f)
		mustOK(t, e)
		mustOK(t, f.Close())
	}
	t.Logf("MA2766 shape=%s arm=%s pair=%s groups=%d elapsed_ns=%d cpu_ns=%d alloc=%d whole_elapsed_ns=%d whole_alloc=%d report_sha=%x",
		shape, os.Getenv("MA2766_MODE"), os.Getenv("MA2766_PAIR"), len(seq), dt.Nanoseconds(), cpu.Nanoseconds(), alloc, whole.Nanoseconds(), wholeAlloc, h.Sum(nil))
}
