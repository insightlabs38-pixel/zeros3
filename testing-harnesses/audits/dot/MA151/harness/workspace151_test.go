package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA151WorkspaceParity(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	raw := make151(t, s, 87311, 5, "raw")
	b := make151(t, s, 87312, 4, "blocked")
	short := make151(t, s, 87313, 13, "short")
	src, e := os.ReadFile(b.info.path)
	if e != nil {
		t.Fatal(e)
	}
	src[len(src)/2] ^= 32
	bad := filepath.Join(t.TempDir(), filepath.Base(b.info.path))
	if e = os.WriteFile(bad, src, 0600); e != nil {
		t.Fatal(e)
	}
	ws := &packVerifyWorkspace151{}
	for _, p := range []string{raw.info.path, b.info.path, bad, short.info.path, b.info.path, raw.info.path} {
		a, ae, ea := verifyPackFile(p)
		q, be, eb := verifyPackFileGate151(p, nil, nil, nil, ws)
		if fmt.Sprint(ea) != fmt.Sprint(eb) || ea == nil && (a != q || len(ae) != len(be)) {
			t.Fatal("proof outcome changed", ea, eb)
		}
		if ea == nil {
			for i := range ae {
				if ae[i] != be[i] {
					t.Fatal("changed index")
				}
			}
		}
		if p == bad && ea == nil {
			t.Fatal("damaged local record passed")
		}
		fmt.Printf("WS151\t%d\t%d\t%d\n", ws.reader.Size(), cap(ws.decoded), cap(ws.proof))
	}
	seen := 0
	ac := func(e packEntry, logical, stored []byte) bool {
		seen++
		return len(logical) == int(e.logical) && len(stored) == int(e.stored)
	}
	_, rows, e := verifyPackFileGate151(b.info.path, nil, ac, nil, ws)
	if e != nil || seen != len(rows) || seen == 0 {
		t.Fatal("returning callback path changed", e, seen, len(rows))
	}
	x1, _, e1 := verifyPackFileGate151(bad, nil, ac, nil, ws)
	x2, _, e2 := verifyPackFileGate(bad, nil, ac, nil)
	if x1 != x2 || fmt.Sprint(e1) != fmt.Sprint(e2) || e1 == nil {
		t.Fatal("callback damage handling differed")
	}
}

func TestMA151MatchedWorkspace(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, shape := range []struct {
		name        string
		packs, rows int
	}{
		{"short", 32, 4}, {"raw", 24, 4}, {"blocked", 20, 4}, {"blocked", 4, 20},
	} {
		var paths []fixture151
		var bytes int64
		for i := range shape.packs {
			x := make151(t, s, 90123+i+shape.packs*100, shape.rows, shape.name)
			paths = append(paths, x)
			bytes += x.info.size
		}
		for rep := range 10 {
			for j := range 2 {
				use := (rep+j)%2 == 1
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				var ws *packVerifyWorkspace151
				if use {
					ws = &packVerifyWorkspace151{}
				}
				t0 := time.Now()
				for _, p := range paths {
					got, _, e := verifyPackFileGate151(p.info.path, nil, nil, nil, ws)
					if e != nil || got.id != p.info.id {
						t.Fatal("unexpected inexact verification", e)
					}
				}
				ns := time.Since(t0).Nanoseconds()
				runtime.ReadMemStats(&b)
				var cap0, cap1 int
				if ws != nil {
					cap0, cap1 = cap(ws.decoded), cap(ws.proof)
				}
				fmt.Printf("MATCH151\t%s\t%d\t%d\t%t\t%d\t%d\t%d\t%d\t%d\t%d\n", shape.name, shape.packs, rep, use, bytes, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, cap0, cap1)
			}
		}
	}
}
