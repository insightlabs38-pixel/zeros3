package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestBacklogNativeRootIntentBound1831(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	ok(e)
	defer func() { s.Close(); testHook = nil }()
	var roots []TransactionRoot
	for range rootTxnMax {
		roots = append(roots, TransactionRoot{Tree: newUUIDv7(), Create: true})
	}
	seen := false
	testHook = func(pt string) {
		if pt == hookRootTxnStaged {
			names, e := s.rootIntents()
			ok(e)
			if len(names) != 1 {
				t.Fatal("expected one real native intent", names)
			}
			a, e := os.ReadFile(names[0])
			ok(e)
			b, e := readRootIntentFile(names[0])
			ok(e)
			if !bytes.Equal(a, b) || len(b) > rootIntentMaxBytes {
				t.Fatal("valid bounded read differs")
			}
			_, rows, e := parseRootIntent(b)
			ok(e)
			if len(rows) != rootTxnMax {
				t.Fatal("maximum native participants", len(rows))
			}
			seen = true
			t.Logf("valid real intent participants=%d bytes=%d existing-format max=%d", len(rows), len(b), rootIntentMaxBytes)
		}
	}
	_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: roots})
	ok(e)
	testHook = nil
	if !seen {
		t.Fatal("did not inspect durable native intent")
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	ok(s.Close())
	// Oversized local staging artifact in disposable test store; no live
	// root is changed. Existing format has a strict derived maximum.
	path := filepath.Join(dir, "journal", rootTxnPrefix+newUUIDv7()+rootTxnExt)
	f, e := os.Create(path)
	ok(e)
	ok(f.Truncate(32 << 20))
	ok(f.Close())
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	got, e := readRootIntentFile(path)
	runtime.ReadMemStats(&b)
	if e == nil || got != nil || b.TotalAlloc-a.TotalAlloc > 1<<20 {
		t.Fatal("derived bounded read", len(got), e, b.TotalAlloc-a.TotalAlloc)
	}
	t.Logf("oversized invalid local intent rejected allocation=%d declared=%d", b.TotalAlloc-a.TotalAlloc, 32<<20)
	if ss, e := OpenStore(dir); e == nil {
		ss.Close()
		t.Fatal("owner accepted invalid root intent")
	}
	if ss, e := OpenStoreShared(dir); e == nil {
		if ss.vols.txns.pending != -1 {
			t.Fatal("shared diagnostic did not flag damage", ss.vols.txns.pending)
		}
		ss.Close()
	}
	ok(os.Remove(path))
	s, e = OpenStore(dir)
	ok(e)
	for _, root := range roots {
		r, e := s.FileTreeRootAt(root.Tree, 0)
		ok(e)
		if r.Gen != 1 {
			t.Fatal("root changed")
		}
	}
	v, e = s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
