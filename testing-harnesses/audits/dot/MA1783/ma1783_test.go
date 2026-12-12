//go:build linux

package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestMA1783SmallPackDirectoryPricing(t *testing.T) {
	df56Writer(t, false)
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	makeBody := func(i int) []byte {
		p := make([]byte, 16<<10)
		rng := rand.NewChaCha8([32]byte{byte(i), byte(i >> 8), 89})
		n, e := rng.Read(p)
		mustOK(t, e)
		if n != len(p) {
			t.Fatal("bad fixture size")
		}
		return p
	}
	type footprint struct{ total, dirs, packs int64 }
	for _, expired := range []bool{false, true} {
		for pair := range 3 {
			for step := range 2 {
				forced := (pair+step)%2 != 0
				t.Run(fmt.Sprintf("expired=%v/pair=%d/forced=%v", expired, pair, forced), func(t *testing.T) {
					base := t.TempDir()
					s, e := OpenStore(base)
					mustOK(t, e)
					defer func() {
						if s != nil {
							mustOK(t, s.Close())
						}
					}()
					mustOK(t, s.CreateBucket("b"))
					for i := range 512 {
						_, e := s.PutObject("b", fmt.Sprintf("obj-%04d", i), makeBody(i), "application/octet-stream", nil)
						mustOK(t, e)
					}
					if expired {
						for i := range 512 {
							if i%8 != 0 {
								mustOK(t, s.DeleteObject("b", fmt.Sprintf("obj-%04d", i)))
							}
						}
						zero := 0
						pp, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
						mustOK(t, e)
						mustOK(t, s.ApplyHistoryPrune(&pp))
						_, e = s.gcOffline(true)
						mustOK(t, e)
					}
					phys := func() footprint {
						var f footprint
						mustOK(t, filepath.WalkDir(base, func(p string, d os.DirEntry, e error) error {
							if e != nil {
								return e
							}
							fi, e := d.Info()
							if e != nil {
								return e
							}
							b := fi.Sys().(*syscall.Stat_t).Blocks * 512
							f.total += b
							if d.IsDir() {
								if rel, e := filepath.Rel(filepath.Join(base, "chunks"), p); e == nil && (rel == "." || (rel != ".." && !filepath.IsAbs(rel) && len(rel) >= 2 && rel[:2] != "..")) {
									f.dirs += b
								}
							} else if filepath.Dir(p) == filepath.Join(base, "packs") {
								f.packs += b
							}
							return nil
						}))
						return f
					}
					before := phys()
					rr, e := s.reachabilityScan(false, nil)
					mustOK(t, e)
					want := 512
					if expired {
						want = 64
					}
					if !rr.OK() || rr.CurrentRootCount != want {
						t.Fatal("wrong compact input")
					}
					opts := defaultCompactOptions()
					opts.TargetBytes = 64 << 20
					opts.MinBytes = 16 << 20
					opts.Layout = layoutDigest
					opts.MigrationWeight = 0
					opts.PackSmall = true
					if forced {
						opts.MinBytes = 1
					}
					start := time.Now()
					result, e := s.compactLive(rr.liveSet(), opts)
					mustOK(t, e)
					ns := time.Since(start).Nanoseconds()
					after := phys()
					mustOK(t, s.Close())
					s, e = OpenStore(base)
					mustOK(t, e)
					h, sig := newTestServerAndSignerFor(t, s)
					for i := 0; i < 512; i += 32 {
						uri := fmt.Sprintf("/b/obj-%04d", i)
						q := httptest.NewRequest(http.MethodGet, uri, nil)
						q.Header.Set("Range", "bytes=4096-8191")
						signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
						w := httptest.NewRecorder()
						h.ServeHTTP(w, q)
						if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), makeBody(i)[4096:8192]) {
							t.Fatal("read changed", w.Code)
						}
					}
					t.Logf("MA1783 row expired=%t forced=%t pair=%d before=%d after=%d dir_before=%d dir_after=%d packs_before=%d packs_after=%d copied=%d records=%d deferred=%d ns=%d", expired, forced, pair, before.total, after.total, before.dirs, after.dirs, before.packs, after.packs, result.PackBytes, result.ChunksPacked, result.DeferredChunks, ns)
				})
			}
		}
	}
}
