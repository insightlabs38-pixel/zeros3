package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestLR239NativeRangeCostProfile(t *testing.T) {
	root := os.Getenv("LR222_INPUT")
	if root == "" {
		t.Fatal("set LR222_INPUT")
	}
	zroot := os.Getenv("LR236_INPUT")
	if zroot == "" {
		t.Fatal("set LR236_INPUT")
	}
	for _, row := range []struct{ family, a, b, ha, hb string }{
		{"lua", "lua-5.4.8.tar.gz", "lua-5.4.9.tar.gz", "4f18ddae154e793e46eeab727c59ef1c0c0c2b744e7b94219710d76f530629ae", "2335b6c582a52654f94612bf10d2f4672805d05329aa6568b1d8cd9e5c6fb8e6"},
		{"nginx", "nginx-1.28.2.tar.gz", "nginx-1.28.3.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918"},
		{"zlib", "zlib-1.3.2.tar.gz", "zlib-1.4.tar.gz", "bb329a0a2cd0274d05519d61c667c062e06990d72e125ee2dfa8de64f0119d16", "02dd159783677a749c04adbdd02b55b8a2bcc7e054f51b76b549199a916ad584"},
	} {
		t.Run(row.family, func(t *testing.T) {
			baseDir := root
			if row.family == "zlib" {
				baseDir = zroot
			}
			b, v := lr222Read(t, baseDir, row.a, row.ha), lr222Read(t, baseDir, row.b, row.hb)
			type cell struct {
				k      int
				s      *Store
				man    *servedManifest
				alloc  int64
				g      *rgGraph
				eval   *rgEval
				node   int32
				prof   *rgGraph
				pe     *rgEval
				pn     int32
				recipe lr232Layout
			}
			var cells []cell
			for _, part := range []int{0, 32 << 10, 8 << 10} {
				l := newAuthLab(t)
				l.s.writeBinaryManifests = true
				l.put("base", b)
				l.put("target", v)
				var ends []int
				if part != 0 {
					ends = lr232Fixed(len(b), part)
				} else {
					sum := 0
					for _, c := range l.man("base").Chunks {
						sum += int(c.Length)
						ends = append(ends, sum)
					}
				}
				x := lr232Compile(t, b, v, ends)
				bch := l.s.newCASBatch()
				defer bch.Abort()
				emit := func(p []byte) [32]byte { id, e := bch.Add(p); mustOK(t, e); return id }
				for _, m := range x.members {
					p, e := x.get(m.SHA)
					mustOK(t, e)
					if emit(p) != m.SHA {
						t.Fatal("member digest")
					}
				}
				var pin []authPiece
				for _, m := range x.members[:x.count] {
					pin = append(pin, authPiece{m.SHA, m.Size})
				}
				id := emit(x.wire)
				mustOK(t, bch.Flush())
				mustOK(t, l.s.ensureFeature(agFeature))
				p, q := sha256.Sum256(b), sha256.Sum256(v)
				pub := func(r *authRecord) { _, _, e := l.s.authProve(r, 8); mustOK(t, e); mustOK(t, l.s.authPublish(r)) }
				pub(&authRecord{SHA: p, Size: int64(len(b)), Form: authFormPin, Gen: 1, Pieces: pin})
				pub(&authRecord{SHA: q, Size: int64(len(v)), Form: authFormRep, Gen: 1, Root: &repRoot{Rep: id, ObjSHA: q, ObjSize: int64(len(v)), ManifestUUID: l.man("target").ManifestUUID}})
				_, e := l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
				mustOK(t, e)
				l.close()
				l.open()
				l.verifyOK("range timing authority")
				sm, e := newServedManifest(l.man("target"), [32]byte{})
				mustOK(t, e)
				total, _, _ := fb13Allocation(t, l.dir)
				// Price the already-published plan with the actual model, no optimization
				// or cache writes. Model work is taken outside native timing.
				pol := OptimizePolicy{AuthPolicy: AuthPolicy{Order: "oldest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3}, noPlanCache: true}
				g, e := l.s.rgBuild(context.Background(), pol.norm())
				mustOK(t, e)
				g.partition()
				current := make([]int32, len(g.nodes))
				for i, n := range g.nodes {
					current[i] = n.curOpt
				}
				node, ok := g.idx[q]
				if !ok {
					t.Fatal("target missing from model")
				}
				cur := newRGEval(g, current)
				// The generation flag also controls exact costing of kept
				// compiled records. Price both on the identical stored body.
				pol.CompiledTransforms = true
				prof, e := l.s.rgBuild(context.Background(), pol.norm())
				mustOK(t, e)
				prof.partition()
				psel := make([]int32, len(prof.nodes))
				for j, n := range prof.nodes {
					psel[j] = n.curOpt
				}
				pn, ok := prof.idx[q]
				if !ok {
					t.Fatal("target missing from profiled model")
				}
				pe := newRGEval(prof, psel)
				cells = append(cells, cell{part, l.s, sm, total, g, cur, node, prof, pe, pn, x})
			}
			var dst [4096]byte
			read := func(c cell, at int) int64 {
				before := time.Now()
				rd := c.s.openServedReader(c.man, byteRange{int64(at), int64(at + 4095)})
				n := 0
				for {
					p, e := rd.next()
					if e == io.EOF {
						break
					}
					if e != nil || len(p) > len(dst)-n {
						rd.close()
						t.Fatal("served range", e, len(p), n)
					}
					n += copy(dst[n:], p)
				}
				rd.close()
				elapsed := time.Since(before).Nanoseconds()
				if n != 4096 || !bytes.Equal(dst[:], v[at:at+4096]) {
					t.Fatal("timed range not exact")
				}
				return elapsed
			}
			runtime.GC()
			for pass := range 3 {
				for _, cold := range []bool{true, false} {
					seed := int64(23401 + pass)
					g := rand.New(rand.NewSource(seed))
					var offsets [128]int
					for j := range offsets {
						offsets[j] = g.Intn(len(v) - 4096)
					}
					for i := range cells {
						c := cells[(i+pass)%len(cells)]
						c.s.repCache().purge()
						if cold {
							c.s.ccache = newChunkCache(0)
						} else {
							c.s.ccache = newChunkCache(chunkCacheDefaultBytes)
							for _, at := range offsets[:32] {
								read(c, at)
							}
						}
						fallback := c.s.auth.fallbacks.Load()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						var times [128]int64
						for i, at := range offsets {
							if cold {
								c.s.repCache().purge()
							}
							times[i] = read(c, at)
						}
						runtime.ReadMemStats(&z)
						if c.s.auth.fallbacks.Load() != fallback {
							t.Fatal("authority read fell back")
						}
						slices.Sort(times[:])
						var us [128]float64
						var sources [128]int64
						var recs [128]int
						var pus [128]float64
						var pdec [128]int64
						var prec [128]int
						var actual [128]int
						var ar [128]int

						for i, at := range offsets {
							stats := c.g.readStats(c.eval, c.node, int64(at), int64(at+4096))
							us[i] = stats.US
							sources[i] = stats.Decoded
							recs[i] = stats.Records
							x := c.prof.readStats(c.pe, c.pn, int64(at), int64(at+4096))
							pus[i] = x.US
							pdec[i] = x.Decoded
							prec[i] = x.Records
							if cold {
								actual[i], ar[i] = len(c.recipe.wire), 1
								data, _, err := c.recipe.plan.readMembersContext(nil, at, 4096, len(c.recipe.recipe), func(_ int, h [32]byte) ([]byte, error) {
									b, e := c.recipe.get(h)
									if e == nil {
										actual[i] += len(b)
										ar[i]++
									}
									return b, e
								})
								if err != nil || !bytes.Equal(data, v[at:at+4096]) {
									t.Fatal("component counter replay differs", err)
								}
							}

						}
						slices.Sort(us[:])
						slices.Sort(sources[:])
						slices.Sort(recs[:])
						slices.Sort(pus[:])
						slices.Sort(pdec[:])
						slices.Sort(prec[:])
						slices.Sort(actual[:])
						slices.Sort(ar[:])
						df0Log(t, "LR239", map[string]any{"family": row.family, "part": c.k, "pass": pass, "name": fmt.Sprintf("process_cache_cold_%t", cold), "p50_ns": times[64], "p95_ns": times[121], "amortized_B": (z.TotalAlloc - a.TotalAlloc) / 128, "alloc_B": c.alloc, "model_p50_us": us[64], "model_p95_us": us[121], "model_p95_decoded_B": sources[121], "model_p95_records": recs[121], "profile_p50_us": pus[64], "profile_p95_us": pus[121], "profile_p95_decoded_B": pdec[121], "profile_p95_records": prec[121], "exact_p95_component_B": actual[121], "exact_p95_component_count": ar[121]})
					}
				}
			}
		})
	}
}
