package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
)

var cp427Mu sync.Mutex
var cp427Keys map[string][][32]byte

func backlogCache427Observe(kind byte, k [32]byte, parts [][]byte) {
	var ids [][32]byte
	switch kind {
	case 'F', 'E', 'N':
		if len(parts) == 1 && len(parts[0]) == 40 {
			ids = append(ids, [32]byte(parts[0][:32]))
		}
	case 'P':
		if len(parts) >= 2 && len(parts[0]) == 1 {
			for _, p := range parts[1:] {
				if len(p) != 40 {
					return
				}
				ids = append(ids, [32]byte(p[:32]))
			}
		}
	case 'J':
		if len(parts) == 2 && len(parts[0]) == 40 && len(parts[1]) == 40 {
			ids = append(ids, [32]byte(parts[0][:32]), [32]byte(parts[1][:32]))
		}
	}
	if len(ids) == 0 {
		return
	}
	cp427Mu.Lock()
	if cp427Keys != nil {
		cp427Keys[rgPlanName(kind, k)] = ids
	}
	cp427Mu.Unlock()
}
func cp427Size(t *testing.T, dir string) (int64, int64) {
	t.Helper()
	var l, p int64
	if e := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.Type().IsRegular() {
			return nil
		}
		f, e := d.Info()
		if e != nil {
			return e
		}
		l += f.Size()
		p += f.Sys().(*syscall.Stat_t).Blocks * 512
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	return l, p
}
func TestBacklogCachePurge427(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	ids := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "acf2bf82de896654b4f975ba9620f85de9106e7e", "6a8f18084021014b79f5b379c56c77554baa746e"}
	dead := map[[32]byte]bool{}
	live := map[string][]byte{}
	keys := []string{}
	for i, id := range ids {
		b, e := os.ReadFile(filepath.Join(root, "wholetrace47", "corpus", id+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		b = b[:4<<20]
		key := fmt.Sprintf("source/%02d", i)
		keys = append(keys, key)
		if i < 2 {
			dead[sha256.Sum256(b)] = true
		} else {
			live[key] = b
		}
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
		if e == nil {
			_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	cp427Mu.Lock()
	cp427Keys = map[string][][32]byte{}
	cp427Mu.Unlock()
	defer func() { cp427Mu.Lock(); cp427Keys = nil; cp427Mu.Unlock() }()
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "newest", AllowDelta: true, AllowRep: true, MaxDepth: 3, Workers: 2}, Profile: "archive", FastReencode: true}
	rep, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil || rep.Failed != 0 || rep.Reuse == nil {
		t.Fatal(e, rep.Failed)
	}
	cacheDir := filepath.Join(dir, rgPlanCacheDir)
	l0, p0 := cp427Size(t, cacheDir)
	// Prune two old live keys from a controlled no-authority-apply store.
	zero := 0
	for _, k := range keys[:2] {
		if e = s.DeleteObject("b", k); e != nil {
			t.Fatal(e)
		}
		p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: k, KeepLast: &zero})
		if e != nil {
			t.Fatal(e)
		}
		if len(p.Versions) > 0 {
			if e = s.ApplyHistoryPrune(&p); e != nil {
				t.Fatal(e)
			}
		}
	}
	// Make a standalone copy of disposable analysis files. No production
	// index or cache maintenance is altered in this reference.
	clone := t.TempDir()
	ents, e := os.ReadDir(cacheDir)
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range ents {
		if f.IsDir() {
			continue
		}
		b, e := os.ReadFile(filepath.Join(cacheDir, f.Name()))
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(clone, f.Name()), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	cc := &rgPlanCache{dir: clone, budget: rgPlanCacheBudget}
	cc.loadSmall()
	var mapped, stale, liveBytes, standaloneBytes, meta int64
	cp427Mu.Lock()
	for name, ids := range cp427Keys {
		ent := cc.small[name]
		path := filepath.Join(clone, name)
		stat, e := os.Stat(path)
		if ent == nil && e != nil {
			continue
		}
		mapped++
		meta += int64(33 + 32*len(ids))
		discard := false
		for _, id := range ids {
			discard = discard || dead[id]
		}
		if !discard {
			continue
		}
		stale++
		if ent != nil {
			liveBytes += int64(len(ent.payload))
			cc.dropSmall(name)
		} else if e == nil {
			standaloneBytes += stat.Size()
			if e = os.Remove(path); e != nil {
				t.Fatal(e)
			}
		}
	}
	cp427Mu.Unlock()
	cc.flushSmall()
	l1, p1 := cp427Size(t, clone)
	for k, want := range live {
		_, m, e := s.headServed("b", k)
		if e != nil {
			t.Fatal(e)
		}
		b, e := s.readServedRange(m, 0, int64(len(want)))
		if e != nil || !bytes.Equal(b, want) {
			t.Fatal("exact retained", e)
		}
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
	t.Logf("actual_cache_entries=%d actual_cache_logical=%d actual_cache_allocated=%d exact_mapped=%d expired_mapped=%d expired_small_payload=%d expired_standalone_bytes=%d prospective_reverse_map_uncompressed_bytes=%d clone_after_logical=%d clone_after_allocated=%d", rep.Reuse.Entries, l0, p0, mapped, stale, liveBytes, standaloneBytes, meta, l1, p1)
}
