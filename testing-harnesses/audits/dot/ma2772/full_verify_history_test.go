package main

import (
	"bytes"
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

const ma2772Cycles = 36

func TestMA2772BuildValidHistory(t *testing.T) {
	dst := os.Getenv("MA2772_BUILD")
	src := os.Getenv("MA2772_SOURCE")
	if dst == "" || src == "" {
		t.Skip("native frozen production-shaped fixture only")
	}
	b9Grouped(t, 1<<20)
	mustOK(t, exec.Command("cp", "-a", src, dst).Run())
	w, e := OpenStore(dst)
	mustOK(t, e)
	defer w.Close()
	original := make([]authRecord, ma2761N)
	for j := 0; j < ma2761N; j++ {
		d := ma2761Body(j)
		a, e := w.authLoad(sha256.Sum256(d))
		mustOK(t, e)
		if a == nil || len(a.Pieces) != 1 {
			t.Fatal("invalid seed authority pin", j)
		}
		original[j] = *a
	}
	for g := 1; g <= ma2772Cycles; g++ {
		f := make([][]byte, ma2761N)
		for j, x := range original {
			x.Gen += uint64(g)
			b, e := x.marshal()
			mustOK(t, e)
			f[j] = agFrame(agRecordFrame, b)
		}
		w.auth.pubMu.Lock()
		e = w.agAppend(f, nil)
		w.auth.pubMu.Unlock()
		mustOK(t, e)
	}
	mustOK(t, w.Close())
	r, e := OpenStore(dst)
	mustOK(t, e)
	defer r.Close()
	wides := 0
	mustOK(t, r.agRefresh())
	x := &r.auth.ag
	x.mu.RLock()
	for _, g := range x.groups {
		if g.sealed && g.end >= 1<<20 {
			wides++
		}
	}
	x.mu.RUnlock()
	if wides < 4 {
		t.Fatal("expected real default-width sealed history", wides)
	}
	v, e := r.Verify(true)
	mustOK(t, e)
	if !v.OK() {
		t.Fatal("whole verifier failed", v.Issues)
	}
	for j := 0; j < ma2761N; j++ {
		k, d := ma2761Key(j), ma2761Body(j)
		_, got, e := r.GetObject("b", k)
		if e != nil || !bytes.Equal(got, d) {
			t.Fatal("reopened body differs", k, e)
		}
		a, e := r.authLoad(sha256.Sum256(d))
		mustOK(t, e)
		if a == nil || a.Gen != original[j].Gen+ma2772Cycles {
			t.Fatal("reopened generation differs", k)
		}
	}
	t.Logf("MA2772 seed records=%d live=%d full_sealed=%d", ma2761N*(ma2772Cycles+1), ma2761N, wides)
}

func TestMA2772WholeVerifyHistory(t *testing.T) {
	src := os.Getenv("MA2772_FIXTURE")
	if src == "" {
		t.Skip("native whole verify fixture only")
	}
	b9Grouped(t, 1<<20)
	dir := filepath.Join(t.TempDir(), "store")
	mustOK(t, exec.Command("cp", "-a", src, dir).Run())
	s, e := OpenStoreShared(dir)
	mustOK(t, e)
	defer s.Close()
	h := sha256.New()
	type one struct {
		alloc     uint64
		wall, cpu time.Duration
	}
	var rows [2]one
	for i := range rows {
		deep := i == 1
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		c, t0 := df72CPU(), time.Now()
		v, e := s.Verify(deep)
		mustOK(t, e)
		dt, cpu := time.Since(t0), df72CPU()-c
		runtime.ReadMemStats(&b)
		if !v.OK() || v.AuthorityBodies != ma2761N || deep && v.AuthoritiesVerified != ma2761N {
			t.Fatal("whole verify changed", deep, v.AuthorityBodies, v.AuthoritiesVerified, v.Issues)
		}
		j, e := json.Marshal(v)
		mustOK(t, e)
		h.Write(j)
		rows[i] = one{b.TotalAlloc - a.TotalAlloc, dt, cpu}
	}
	for _, p := range b9Groups(t, dir) {
		f, e := os.Open(p)
		mustOK(t, e)
		_, e = io.Copy(h, f)
		mustOK(t, e)
		mustOK(t, f.Close())
	}
	t.Logf("MA2772 arm=%s pair=%s retained=%d shallow_ns=%d shallow_cpu_ns=%d shallow_alloc=%d deep_ns=%d deep_cpu_ns=%d deep_alloc=%d sha256=%x",
		os.Getenv("MA2766_MODE"), os.Getenv("MA2772_PAIR"), ma2761N,
		rows[0].wall.Nanoseconds(), rows[0].cpu.Nanoseconds(), rows[0].alloc,
		rows[1].wall.Nanoseconds(), rows[1].cpu.Nanoseconds(), rows[1].alloc, h.Sum(nil))
}
