package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeBrotliEquivalentProfiles1873(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ok(hcBrotliEnsureDict())
	dir := os.Getenv("ZS_DOT_BROTLI1873")
	if dir == "" {
		dir = "/tmp/zs-resume/studies/1873/data"
	}
	b, e := os.ReadFile(filepath.Join(dir, "..", "manifest.json"))
	ok(e)
	var m struct {
		Rows []struct {
			Name, RawSHA, PackedSHA string
			Quality, LgWin, LgBlock int
			Flushes                 []uint64
		}
	}
	ok(json.Unmarshal(b, &m))
	if len(m.Rows) != 8 {
		t.Fatal("fixture count")
	}
	negatives := 0
	for _, f := range m.Rows {
		t.Run(f.Name, func(t *testing.T) {
			body, e := os.ReadFile(filepath.Join(dir, f.Name+".raw"))
			ok(e)
			pack, e := os.ReadFile(filepath.Join(dir, f.Name+".br"))
			ok(e)
			if fmt.Sprintf("%x", sha256.Sum256(body)) != f.RawSHA || fmt.Sprintf("%x", sha256.Sum256(pack)) != f.PackedSHA {
				t.Fatal("fixture hash")
			}
			raw, tr, e := hcBrotliz3DecodeTrace(pack, len(body))
			ok(e)
			if !bytes.Equal(raw, body) {
				t.Fatal("actual producer exact decode")
			}
			// Count exact native candidate enumeration, not estimated probabilities.
			// A failed complete search visits all of these; successful first-hit
			// searches may visit fewer, and are not assigned this count.
			counts := [2]int{}
			for _, fl := range hcBrotliz3_flushCandidates(tr, body) {
				for stage := 0; stage < 2; stage++ {
					for _, q := range []int{5, 8, 9, 6, 7} {
						for _, big := range []bool{false, true} {
							for _, legacy := range []bool{false, true} {
								for _, lb := range hcBrotliz3_lgBlockCandidates(q, tr.LgWin, stage) {
									ring := 1 << uint(1+max(tr.LgWin, hcBrotliz3Params{Quality: q, LgWin: tr.LgWin, LgBlock: lb}.lgBlock()))
									if legacy && len(body) <= ring-1<<uint(hcBrotliz3Params{Quality: q, LgWin: tr.LgWin, LgBlock: lb}.lgBlock()) {
										continue
									}
									for _, empty := range []bool{false, true} {
										r := hcBrotliz3Recipe{Quality: q, LgWin: tr.LgWin, LgBlock: lb, BigHint: big, Legacy: legacy, EmptyLast: empty, Flushes: fl}
										if empty && !hcBrotliz3_emptyPossible(r, len(body)) {
											continue
										}
										counts[0]++
										if !(stage == 1 && len(body) < 1<<16 && lb <= tr.LgWin) {
											counts[1]++
										}
									}
								}
							}
						}
					}
				}
			}
			if len(body) < 1<<16 {
				// Direct deterministic same-ring profile controls with actual flush
				// geometry. The stored stream need not be produced by these profiles.
				for _, q := range []int{5, 8, 9} {
					for _, big := range []bool{false, true} {
						a := hcBrotliz3Recipe{Quality: q, LgWin: tr.LgWin, BigHint: big, Flushes: f.Flushes}
						want, e := a.Replay(body)
						ok(e)
						for _, lb := range []int{16, tr.LgWin} {
							r := a
							r.LgBlock = lb
							got, e := r.Replay(body)
							ok(e)
							if !bytes.Equal(got, want) {
								t.Fatalf("equivalence q=%d block=%d hint=%t", q, lb, big)
							}
						}
					}
				}
			}
			old, found := stockBrotliDerive1873(pack, body, tr, 5)
			got, yes := hcBrotliz3Derive(pack, body, tr, 5)
			if found != yes || found && !bytes.Equal(old.Marshal(), got.Marshal()) {
				t.Fatal("first-hit recipe/negative mismatch", found, yes)
			}
			if found {
				p, e := got.Replay(body)
				ok(e)
				if !bytes.Equal(p, pack) {
					t.Fatal("native first-hit exact")
				}
			} else if len(body) < 1<<16 {
				negatives++
			}
			t.Logf("body=%s bytes=%d quality=%d window=%d block=%d flushes=%v found=%t maxAttempts=%d/%d recipe=%x", f.Name, len(body), f.Quality, f.LgWin, f.LgBlock, f.Flushes, found, counts[0], counts[1], got.Marshal())
			for pair := range 2 {
				for arm := range 2 {
					stock := (pair+arm)%2 == 0
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var p hcBrotliz3Recipe
					var matched bool
					if stock {
						p, matched = stockBrotliDerive1873(pack, body, tr, 5)
					} else {
						p, matched = hcBrotliz3Derive(pack, body, tr, 5)
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&z)
					if matched != found || matched && !bytes.Equal(p.Marshal(), old.Marshal()) {
						t.Fatal("panel exact")
					}
					t.Logf("body=%s stock=%t pair=%d wall=%v alloc=%d found=%t", f.Name, stock, pair, elapsed, z.TotalAlloc-a.TotalAlloc, matched)
				}
			}
		})
	}
	if negatives == 0 {
		t.Fatal("no genuine exhausted negative fixture")
	}
}
