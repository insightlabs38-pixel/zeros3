package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func ma770P95(x []int64) int64 {
	if len(x) == 0 {
		return 0
	}
	slices.Sort(x)
	return x[(len(x)*95+99)/100-1]
}

func TestMA770ConsolidationWorkload(t *testing.T) {
	root := t.TempDir()
	w, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, w.CreateBucket("b"))
	keyOf := func(i int) string { return fmt.Sprintf("project/tree%03d/object%06d", i/64, i) }
	for i := range 2048 {
		_, e := w.PutObject("b", keyOf(i), p1cBody(i, 112), "application/x-test", nil)
		mustOK(t, e)
	}
	mustOK(t, w.nsConsolidate(true))
	mustOK(t, w.Close())
	for phase := range 2 {
		for slot := range 6 {
			mode := (phase + slot) % 6
			floor := [3]int{64, 256, 1024}[mode/2]
			wide := mode%2 == 1
			t.Run(fmt.Sprintf("round%d/floor%d/wide%t", phase, floor, wide), func(t *testing.T) {
				dst := t.TempDir()
				mustOK(t, os.CopyFS(dst, os.DirFS(root)))
				w, e := OpenStore(dst)
				mustOK(t, e)
				w.mu.Lock()
				w.ns.limit = floor
				initial := w.ns.nsLimit()
				w.mu.Unlock()
				var epochs, genBytes atomic.Int64
				withTestHook(t, func(h string) {
					if h != hookNamespaceSwapped {
						return
					}
					w.mu.Lock()
					info, err := w.ns.gen.f.Stat()
					w.mu.Unlock()
					if err == nil {
						genBytes.Add(info.Size())
						epochs.Add(1)
					}
				})
				var puts, scans []int64
				peakRows, peakHistKeys, peakVersions := 0, 0, 0
				for i := range 1280 {
					key := keyOf(i % 8)
					if wide {
						key = keyOf((i * 37) % 2048)
					}
					w0 := time.Now()
					_, e := w.PutObject("b", key, p1cBody(i+10000, 112), "application/x-test", nil)
					mustOK(t, e)
					puts = append(puts, time.Since(w0).Microseconds())
					if i%32 == 31 {
						w.mu.Lock()
						h := w.ns.histMut
						n := 0
						for _, v := range h.m {
							n += len(v)
						}
						for _, block := range h.blocks {
							for _, v := range block {
								n += len(v.v)
							}
						}
						peakRows = max(peakRows, w.ns.overlayLen())
						peakHistKeys = max(peakHistKeys, h.n)
						peakVersions = max(peakVersions, n)
						w.mu.Unlock()
					}
					if i%64 == 63 {
						t0 := time.Now()
						pg, e := w.ListObjectsV2("b", "", "", "", 256)
						mustOK(t, e)
						scans = append(scans, time.Since(t0).Microseconds())
						if len(pg.contents) != 256 {
							t.Fatal("listing parity")
						}
					}
				}
				w.ns.wg.Wait()
				before, wants := df40Namespace(t, w), make(map[int]int)
				for _, i := range []int{0, 1, 7, 37, 74, 1024} {
					h, _, e := w.ListVersions("b", keyOf(i))
					mustOK(t, e)
					wants[i] = len(h)
				}
				w.mu.Lock()
				suffix := uint64(0)
				if w.ns.gen != nil {
					suffix = w.journal.nextSeq - 1 - w.ns.gen.meta.Sequence
				}
				w.mu.Unlock()
				j, e := os.Stat(filepath.Join(dst, "journal", "visibility.log"))
				mustOK(t, e)
				mustOK(t, w.Close())
				start := time.Now()
				s, e := OpenStore(dst)
				mustOK(t, e)
				reopen := time.Since(start).Microseconds()
				if !maps.Equal(before, df40Namespace(t, s)) {
					t.Fatal("visible projection differs")
				}
				for i, n := range wants {
					h, _, e := s.ListVersions("b", keyOf(i))
					mustOK(t, e)
					if len(h) != n {
						t.Fatal("archived projection differs")
					}
				}
				mustOK(t, s.Close())
				t.Logf("MA770 floor=%d effective=%d wide=%t epochs=%d generation_bytes=%d journal_bytes=%d peak_rows=%d peak_hist_keys=%d peak_mutable_versions=%d write_p95_us=%d listing_p95_us=%d suffix_records=%d warm_reopen_us=%d", floor, initial, wide, epochs.Load(), genBytes.Load(), j.Size(), peakRows, peakHistKeys, peakVersions, ma770P95(puts), ma770P95(scans), suffix, reopen)
			})
		}
	}
}
