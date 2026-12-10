package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand"
	"os"
	"sort"
	"sync/atomic"
	"testing"
)

func TestMA845ExactGitRangeBaselinePricing(t *testing.T) {
	var active atomic.Bool
	var logical, stored, reads atomic.Int64
	old := repSourceObserver
	repSourceObserver = func(v repReadStats, _ repCodecTrace) {
		if active.Load() {
			logical.Add(v.LogicalBytes)
			stored.Add(v.StoredBytes)
			reads.Add(v.Chunks)
		}
	}
	t.Cleanup(func() { repSourceObserver = old })
	for _, name := range []string{"git-ofs", "git-ref", "libarchive-ofs", "libarchive-ref", "git-h256-ref", "libarchive-h256-ref"} {
		t.Run(name, func(t *testing.T) {
			data, e := os.ReadFile("testing-harnesses/z3/gitz3/testdata/" + name + ".pack")
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("scope.pack", data)
			man := l.man("scope.pack")
			root, _, e := l.s.repConstructAt(man, nil, nil, 0, true)
			mustOK(t, e)
			dig := sha256.Sum256(data)
			mustOK(t, l.s.authPublish(&authRecord{SHA: dig, Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			prep := l.s.newRepSource(root.Descs, nil)
			call, e := (&repEnv{Src: prep, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if call.Rep.Kind != repKindGit {
				t.Fatal("not a native Git representation")
			}
			oracle, e := ma844Compile(call)
			mustOK(t, e)
			prep.close()
			r := rand.New(rand.NewSource(30842))
			offsets := []int64{0, 12, oracle.end - 4096, oracle.pieces[58].zoff - 1}
			for range 92 {
				offsets = append(offsets, r.Int63n(oracle.end-4096+1))
			}
			for _, arm := range []string{"default", "whole-cache", "span-proof"} {
				budget := int64(0)
				if arm == "whole-cache" {
					budget = 2 << 20
				}
				l.s.SetAuthorityCache(budget)
				if arm == "whole-cache" {
					if got := l.read("scope.pack", byteRange{0, 4095}); !bytes.Equal(got, data[:4096]) {
						t.Fatal("warmup bytes changed")
					}
				}
				values := make([]int64, 0, len(offsets))
				var obsStored, obsReads int64
				hits0, misses0 := l.s.auth.cacheHits.Load(), l.s.auth.cacheMisses.Load()
				for _, off := range offsets {
					logical.Store(0)
					stored.Store(0)
					reads.Store(0)
					active.Store(true)
					var got []byte
					if arm == "span-proof" {
						src := l.s.newRepSource(root.Descs, nil)
						c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
						mustOK(t, e)
						got, _, _, e = oracle.sample(c, off, 4096)
						mustOK(t, e)
						src.close()
					} else {
						got = l.read("scope.pack", byteRange{off, off + 4095})
					}
					active.Store(false)
					if !bytes.Equal(got, data[off:off+4096]) {
						t.Fatal("4 KiB bytes changed")
					}
					values = append(values, logical.Load())
					obsStored += stored.Load()
					obsReads += reads.Load()
				}
				sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
				l.s.auth.cacheMu.Lock()
				retain := l.s.auth.cacheBytes
				l.s.auth.cacheMu.Unlock()
				t.Logf("MA845 %s arm=%s n=%d source_logical_p50=%d source_logical_p95=%d observed_stored_tot=%d observed_chunks_tot=%d whole_cache_hit=%d whole_cache_miss=%d whole_cache_retained=%d", name, arm, len(values), values[len(values)/2], values[(len(values)-1)*95/100], obsStored, obsReads, l.s.auth.cacheHits.Load()-hits0, l.s.auth.cacheMisses.Load()-misses0, retain)
			}
		})
	}
}
