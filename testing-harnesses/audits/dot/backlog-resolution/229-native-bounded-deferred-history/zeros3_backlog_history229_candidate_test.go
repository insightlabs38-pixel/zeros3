package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func hist229Clone(t *testing.T, name string) string {
	t.Helper()
	root := os.Getenv("ZEROS3_HIST229_FIXTURE")
	if root == "" {
		t.Fatal("owned fixture root required")
	}
	dst := filepath.Join(t.TempDir(), "copy")
	if e := os.CopyFS(dst, os.DirFS(filepath.Join(root, name))); e != nil {
		t.Fatal(e)
	}
	return dst
}
func hist229Receipt(t *testing.T, name string) (int64, int64, string) {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_HIST229_FIXTURE"), name+".receipt"))
	if e != nil {
		t.Fatal(e)
	}
	var cp, end int64
	var h string
	if _, e = fmt.Sscan(string(b), &cp, &end, &h); e != nil {
		t.Fatal(e)
	}
	return cp, end, h
}
func hist229CheckDeferred(t *testing.T, s *Store) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	var charge int64
	for k, h := range s.ns.deferredHist {
		charge += h.charge()
		if _, dup := s.ns.histMut.find(k); dup {
			t.Fatal("duplicate deferred/materialized overlay", k)
		}
	}
	if charge != s.ns.deferredHistBytes || charge > nsDeferredHistoryBudget {
		t.Fatal("deferred charge", charge, s.ns.deferredHistBytes, nsDeferredHistoryBudget)
	}
}
func TestBacklogHistory229Lifecycle(t *testing.T) {
	for _, mode := range []string{"foreground", "freeze", "bounded", "spill", "no-checkpoint", "shared"} {
		t.Run(mode, func(t *testing.T) {
			dst := hist229Clone(t, "medium")
			cp, end, h := hist229Receipt(t, "medium")
			oldBound, oldReplay := nsDeferredHistoryBudget, nsReplayFloor
			defer func() { nsDeferredHistoryBudget, nsReplayFloor = oldBound, oldReplay }()
			if mode == "bounded" {
				nsDeferredHistoryBudget = 256 << 10
			}
			if mode == "spill" {
				nsReplayFloor = 96
			}
			var s *Store
			var e error
			if mode == "no-checkpoint" {
				s, e = openStore(dst, true, false)
			} else if mode == "shared" {
				s, e = openStore(dst, false, true)
			} else {
				s, e = OpenStore(dst)
			}
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			s.mu.Lock()
			s.ns.auto = false
			s.mu.Unlock()
			if mode != "no-checkpoint" && s.ns.pubEnd != cp {
				t.Fatal("adopted checkpoint mismatch", s.ns.pubEnd, cp)
			}
			off, _ := s.journalEnd()
			if off != end {
				t.Fatal("journal end changed")
			}
			hist229CheckDeferred(t, s)
			n, charge := hist229DeferredCount(s)
			t.Logf("mode=%s initially_deferred=%d charged=%d", mode, n, charge)
			if mode == "bounded" && (n == 0 || n >= 384) {
				t.Fatal("budget must admit and bound", n)
			}
			if mode == "foreground" || mode == "freeze" {
				if n != 384 {
					t.Fatal("expected exact deferred roots", n)
				}
			}
			if mode == "foreground" {
				key := "stream/00000"
				// First foreground write consults the deferred old row before durable commit.
				if _, e = seal199Put(s, "b", key, []byte("new foreground"), "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
				after, _ := hist229DeferredCount(s)
				if after != n-1 {
					t.Fatal("foreground should materialize a single key", after, n)
				}
				rows, _, e := s.ListVersions("b", key)
				if e != nil || len(rows) != 67 {
					t.Fatal(e, len(rows))
				}
				keep := 2
				pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: "stream/00001", KeepLast: &keep})
				if e != nil {
					t.Fatal(e)
				}
				if e = s.ApplyHistoryPrune(&pr); e != nil {
					t.Fatal(e)
				}
				rows, _, e = s.ListVersions("b", "stream/00001")
				if e != nil || len(rows) != 2 {
					t.Fatal(e, len(rows))
				}
				hist229CheckDeferred(t, s)
			}
			if mode == "freeze" {
				// Freeze before any history read; durable namespace output is exact.
				if e = s.nsConsolidate(true); e != nil {
					t.Fatal(e)
				}
				count, _ := hist229DeferredCount(s)
				if count != 0 {
					t.Fatal("freeze left deferred tail", count)
				}
			}
			rows, e := s.snapshotHistory()
			if e != nil {
				t.Fatal(e)
			}
			if mode != "foreground" && fmt.Sprintf("%x", hist229RowsDigest(rows)) != h {
				t.Fatal("history receipt differs", mode)
			}
			hist229CheckDeferred(t, s)
			if mode == "shared" {
				proof, e := s.Verify(true)
				if e != nil || !proof.OK() {
					t.Fatal(e, proof.Issues)
				}
				return
			}
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			proof, e := s.Verify(true)
			if e != nil || !proof.OK() {
				t.Fatal(e, proof.Issues)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dst)
			if e != nil {
				t.Fatal(e)
			}
			again, e := s.snapshotHistory()
			if e != nil || hist229RowsDigest(again) != hist229RowsDigest(rows) {
				t.Fatal("reopen exact", mode, e)
			}
		})
	}
}

// Concurrent foreground readers/writers plus a generation freeze after replay,
// before any namespace-wide history read.
func TestBacklogHistory229ConcurrentForeground(t *testing.T) {
	dst := hist229Clone(t, "medium")
	s, e := OpenStore(dst)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.mu.Lock()
	s.ns.auto = false
	s.mu.Unlock()
	if n, _ := hist229DeferredCount(s); n != 384 {
		t.Fatal("expected deferred tails", n)
	}
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < 32; i++ {
				key := fmt.Sprintf("stream/%05d", w*32+i)
				rows, _, e := s.ListVersions("b", key)
				if e != nil || len(rows) != 66 {
					t.Error(key, e, len(rows))
					return
				}
				if _, e = seal199Put(s, "b", key, []byte("concurrent foreground"), "application/octet-stream", nil); e != nil {
					t.Error(e)
					return
				}
			}
		}(w)
	}
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	wg.Wait()
	hist229CheckDeferred(t, s)
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	proof, e := s.Verify(true)
	if e != nil || !proof.OK() {
		t.Fatal(e, proof.Issues)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dst)
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 384; i++ {
		key := fmt.Sprintf("stream/%05d", i)
		rows, _, e := s.ListVersions("b", key)
		want := 66
		if i < 128 {
			want++
		}
		if e != nil || len(rows) != want {
			t.Fatal(key, e, len(rows), want)
		}
	}
	proof, e = s.Verify(true)
	if e != nil || !proof.OK() {
		t.Fatal(e, proof.Issues)
	}
}
