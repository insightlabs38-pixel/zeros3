package main

import (
	"crypto/sha256"
	"encoding/binary"
	"maps"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func (s *Store) ma1318Forget(vs []historyPruneVersion) {
	for {
		cur := s.markMemo.Load()
		if cur == nil || len(vs) == 0 {
			return
		}
		next := &markMemo{m: make(map[[32]byte]*reachManifest, len(cur.m)), bytes: cur.bytes}
		maps.Copy(next.m, cur.m)
		for _, selected := range vs {
			sha := selected.manSHA
			if v := next.m[sha]; v != nil {
				next.bytes -= markMemoCost(v)
				delete(next.m, sha)
			}
		}
		if s.markMemo.CompareAndSwap(cur, next) {
			return
		}
	}
}

func (s *Store) ma1318SkipDisjoint(vs []historyPruneVersion, beforeNoop func()) {
	for {
		cur := s.markMemo.Load()
		if cur == nil || len(vs) == 0 {
			return
		}
		hit := false
		for _, v := range vs {
			if cur.m[v.manSHA] != nil {
				hit = true
				break
			}
		}
		if !hit {
			if beforeNoop != nil {
				beforeNoop()
			}
			if s.markMemo.CompareAndSwap(cur, cur) {
				return
			}
			continue
		}
		next := &markMemo{m: make(map[[32]byte]*reachManifest, len(cur.m)), bytes: cur.bytes}
		maps.Copy(next.m, cur.m)
		for _, selected := range vs {
			sha := selected.manSHA
			if v := next.m[sha]; v != nil {
				next.bytes -= markMemoCost(v)
				delete(next.m, sha)
			}
		}
		if s.markMemo.CompareAndSwap(cur, next) {
			return
		}
	}
}

func ma1318Digest(i int) [32]byte {
	var v [8]byte
	binary.LittleEndian.PutUint64(v[:], uint64(i))
	return sha256.Sum256(v[:])
}
func ma1318Reference(s *Store, vs []historyPruneVersion) {
	keys := make([][32]byte, 0, len(vs))
	for _, v := range vs {
		keys = append(keys, v.manSHA)
	}
	s.markMemoForget(keys)
}
func TestMA1318MemoUnderLoad(t *testing.T) {
	for _, desc := range []struct {
		name              string
		ids, memo, offset int
	}{
		{"nil-small", 1024, 0, 0}, {"nil-large", 65536, 0, 0}, {"warm-overlap", 16384, 8192, 0}, {"warm-disjoint", 16384, 8192, 1 << 20}, {"warm-late-overlap", 16384, 8192, 1 << 20},
	} {
		t.Run(desc.name, func(t *testing.T) {
			v := make([]historyPruneVersion, 0, desc.ids)
			for i := range desc.ids {
				sha := ma1318Digest(desc.offset + i)
				if i > 0 && i%9 == 0 {
					sha = v[i-1].manSHA
				}
				if i == desc.ids-1 && desc.name == "warm-late-overlap" {
					sha = ma1318Digest(123)
				}
				v = append(v, historyPruneVersion{manSHA: sha})
			}
			var seed *markMemo
			if desc.memo > 0 {
				seed = &markMemo{m: make(map[[32]byte]*reachManifest, desc.memo)}
				for i := range desc.memo {
					sha := ma1318Digest(i)
					verdict := &reachManifest{loaded: true, ok: true, sha: sha, total: 4096, ends: []int64{4096}, sums: []byte{1, 7, 1}}
					seed.m[sha] = verdict
					seed.bytes += markMemoCost(verdict)
				}
			}
			reference := &Store{}
			reference.markMemo.Store(seed)
			ma1318Reference(reference, v)
			expected := reference.markMemo.Load()
			for pair := range 7 {
				for slot := range 3 {
					mode := (pair + slot) % 3
					candidate := &Store{}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					for range 8 {
						candidate.markMemo.Store(seed)
						if mode == 0 {
							ma1318Reference(candidate, v)
						} else if mode == 1 {
							candidate.ma1318Forget(v)
						} else {
							candidate.ma1318SkipDisjoint(v, nil)
						}
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					got := candidate.markMemo.Load()
					if !reflect.DeepEqual(got, expected) {
						t.Fatal("memo contents/charge differ", mode, pair)
					}
					survivors := 0
					if got != nil {
						survivors = len(got.m)
					}
					if seed != nil && len(seed.m) != desc.memo {
						t.Fatal("source memo edited")
					}
					t.Logf("lane=%s ids=%d memo=%d survivors=%d pair=%d mode=%d wall=%d alloc=%d mallocs=%d", desc.name, desc.ids, desc.memo, survivors, pair, mode, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		})
	}
}

func TestMA1318MemoCASRetry(t *testing.T) {
	selected, unrelated := ma1318Digest(1), ma1318Digest(2)
	a, b := &reachManifest{sha: selected}, &reachManifest{sha: unrelated}
	old := &markMemo{m: map[[32]byte]*reachManifest{unrelated: b}, bytes: markMemoCost(b)}
	next := &markMemo{m: map[[32]byte]*reachManifest{selected: a, unrelated: b}, bytes: markMemoCost(a) + markMemoCost(b)}
	store := &Store{}
	store.markMemo.Store(old)
	hits := 0
	store.ma1318SkipDisjoint([]historyPruneVersion{{manSHA: selected}}, func() {
		hits++
		if hits == 1 {
			store.markMemo.Store(next)
		}
	})
	got := store.markMemo.Load()
	if hits != 1 || len(got.m) != 1 || got.m[unrelated] != b || got.bytes != markMemoCost(b) {
		t.Fatal("retry failed to remove newly published memo entry")
	}
	if len(next.m) != 2 {
		t.Fatal("new immutable memo was edited")
	}
}
