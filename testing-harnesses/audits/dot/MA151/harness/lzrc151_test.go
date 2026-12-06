package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA151NativeRecallLZRC(t *testing.T) {
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	dir := df23Native(t, df23NativeObjs())
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	var expected []fixture151
	dictionaries := 0
	for _, p := range s.packSnap().packs {
		if p.tier != tierCold || p.open {
			continue
		}
		wire, e := os.ReadFile(p.path)
		if e != nil {
			t.Fatal(e)
		}
		expected = append(expected, fixture151{p, sha256.Sum256(wire)})
		dictionaries += p.dicts
	}
	if len(expected) == 0 || dictionaries == 0 {
		t.Fatal("no dictionary-bearing cold pack")
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	r := newDF22Remote(t)
	s = df23Offload(t, dir, r, "")
	defer s.Close()
	got, e := s.remoteRecall(nil, true)
	if e != nil || got.Packs != len(expected) {
		t.Fatal(got, e)
	}
	for _, p := range expected {
		wire, e := os.ReadFile(p.info.path)
		if e != nil || sha256.Sum256(wire) != p.want {
			t.Fatal("native dictionary pack changed", e)
		}
		if _, _, e = verifyPackFile(p.info.path); e != nil {
			t.Fatal(e)
		}
	}
	fmt.Printf("LZRC151\t%d\t%d\t%d\n", got.Packs, got.Bytes, dictionaries)
}

func TestMA151NativeFileCosts(t *testing.T) {
	for _, c := range []struct {
		name        string
		count, rows int
	}{
		{"many", 24, 2}, {"few", 4, 12},
	} {
		r := newDF22Remote(t)
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		paths := make([]fixture151, 0, c.count)
		for i := range c.count {
			paths = append(paths, make151(t, s, 77112+i, c.rows, "blocked"))
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		s = df23Offload(t, dir, r, "")
		rs, e := remoteStoreFor(dir)
		if e != nil {
			t.Fatal(e)
		}
		start := rs.snapshot()
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		t0 := time.Now()
		got, e := s.remoteRecall(nil, true)
		ns := time.Since(t0).Nanoseconds()
		runtime.ReadMemStats(&b)
		if e != nil || got.Packs != c.count {
			t.Fatal(got, e)
		}
		stats := remoteStatsDelta(rs.snapshot(), start)
		for _, p := range paths {
			wire, e := os.ReadFile(p.info.path)
			if e != nil || sha256.Sum256(wire) != p.want {
				t.Fatal("recall output not exact", e)
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		fmt.Printf("COST151\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", c.name, got.Packs, got.Bytes, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, stats.Gets, stats.GetBytes)
	}
}
