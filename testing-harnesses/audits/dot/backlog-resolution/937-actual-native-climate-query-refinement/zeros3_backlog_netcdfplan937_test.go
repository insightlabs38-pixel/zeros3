package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
)

type tile937 struct {
	Origin, Extent []int
	Off, Bytes     int
}
type layout937 struct {
	Extent, Grid []int
	Morton       bool
	tiles        []tile937
	lookup       []int
}

func morton937(c []int) uint64 {
	var out uint64
	for bit := 0; bit < 16; bit++ {
		for d, x := range c {
			out |= uint64((x>>bit)&1) << uint(bit*len(c)+d)
		}
	}
	return out
}
func build937(t *testing.T, shape, ext []int, item int, morton bool) layout937 {
	t.Helper()
	g := layout937{Extent: ext, Grid: make([]int, len(shape)), Morton: morton}
	for i, n := range shape {
		g.Grid[i] = (n + ext[i] - 1) / ext[i]
	}
	count := cells926(g.Grid)
	g.lookup = make([]int, count)
	order := make([]int, count)
	for i := range order {
		order[i] = i
	}
	if morton {
		c := make([]int, len(shape))
		keys := make([]uint64, count)
		for i := range keys {
			coord926(i, g.Grid, c)
			keys[i] = morton937(c)
		}
		sort.Slice(order, func(i, j int) bool { return keys[order[i]] < keys[order[j]] })
	}
	off := 0
	for i, k := range order {
		c := make([]int, len(shape))
		coord926(k, g.Grid, c)
		n := make([]int, len(c))
		for j := range c {
			c[j] *= ext[j]
			n[j] = min(ext[j], shape[j]-c[j])
		}
		b := cells926(n) * item
		g.tiles = append(g.tiles, tile937{c, n, off, b})
		g.lookup[k] = i
		off += b
	}
	if off != cells926(shape)*item {
		t.Fatal("exact tile coverage")
	}
	return g
}

// scatter937 copies intersection contiguous innermost rows from source into destination.
func scatter937(src, dst []byte, srcOrigin, srcShape, dstOrigin, dstShape, lo, hi []int, item int) {
	n := len(lo)
	ext := make([]int, n)
	for i := range ext {
		ext[i] = hi[i] - lo[i]
		if ext[i] <= 0 {
			return
		}
	}
	c, sc, dc := make([]int, n), make([]int, n), make([]int, n)
	for row := 0; row < cells926(ext[:n-1]); row++ {
		coord926(row, ext[:n-1], c[:n-1])
		c[n-1] = 0
		for i := range c {
			sc[i] = lo[i] + c[i] - srcOrigin[i]
			dc[i] = lo[i] + c[i] - dstOrigin[i]
		}
		so, do := offset926(sc, srcShape)*item, offset926(dc, dstShape)*item
		nn := ext[n-1] * item
		copy(dst[do:do+nn], src[so:so+nn])
	}
}
func tileHi937(x tile937) []int {
	h := make([]int, len(x.Origin))
	for i := range h {
		h[i] = x.Origin[i] + x.Extent[i]
	}
	return h
}
func TestBacklogHDFArrayLay937(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_937_ROOT")
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	load := func(p string) []byte { b, e := os.ReadFile(p); must(e); return b }
	var geos []geometry926
	must(json.Unmarshal(load(filepath.Join(w, "netcdf932-study", "geometry.json")), &geos))
	var queries []query926
	must(json.Unmarshal(load(filepath.Join(w, "netcdf932-study", "expected.json")), &queries))
	for fi, g := range geos {
		t.Run(g.Source, func(t *testing.T) {
			raw := load(filepath.Join(w, "arrays108/data", g.Source))
			array := load(filepath.Join(w, "netcdf932-canonical", g.Source+".array"))
			pad := load(filepath.Join(w, "netcdf932-canonical", g.Source+".pad"))
			v := makeHDF924(t, raw, hdfShape924{g.Source, g.Dataset, g.Shape, g.ChunkShape, g.Itemsize, g.Filters, g.Chunks})
			zero := make([]int, len(g.Shape))
			restoreOriginal := func(a, p []byte) []byte {
				out := make([]byte, 0, len(v.unshuffle))
				po := 0
				c := make([]int, len(g.Shape))
				global := make([]int, len(c))
				for _, ch := range g.Chunks {
					for cell := 0; cell < cells926(g.ChunkShape); cell++ {
						coord926(cell, g.ChunkShape, c)
						valid := true
						for i, n := range c {
							global[i] = ch.Coord[i] + n
							valid = valid && global[i] < g.Shape[i]
						}
						if valid {
							off := offset926(global, g.Shape) * g.Itemsize
							out = append(out, a[off:off+g.Itemsize]...)
						} else {
							out = append(out, p[po:po+g.Itemsize]...)
							po += g.Itemsize
						}
					}
				}
				if po != len(p) || !bytes.Equal(out, v.unshuffle) {
					t.Fatal("decoded original exact")
				}
				return replayHDF924(t, v.gap, v.table, out, g.Itemsize, true)
			}
			var extents [][]int
			if fi == 0 {
				extents = [][]int{{4, 16, 32}, {16, 16, 32}}
			} else {
				extents = [][]int{{8, 8, 8, 8}, {16, 16, 8, 8}}
			}
			for _, ext := range extents {
				for _, morton := range []bool{true} {
					t.Run(fmt.Sprintf("%v-%v", ext, morton), func(t *testing.T) {
						l := build937(t, g.Shape, ext, g.Itemsize, morton)
						data := make([]byte, len(array))
						for _, tile := range l.tiles {
							scatter937(array, data[tile.Off:tile.Off+tile.Bytes], zero, g.Shape, tile.Origin, tile.Extent, tile.Origin, tileHi937(tile), g.Itemsize)
						}
						desc := struct {
							Geometry geometry926
							Extent   []int
							Morton   bool
						}{g, ext, morton}
						meta, e := json.Marshal(desc)
						must(e)
						dir := t.TempDir()
						s, e := OpenStore(dir)
						must(e)
						must(s.CreateBucket("b"))
						put := func(k string, b []byte) {
							done := s.beginOp()
							ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
							if e == nil {
								_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
							}
							done()
							must(e)
						}
						put("geometry", meta)
						put("data", data)
						put("pad", pad)
						put("gap", v.gap)
						put("table", v.table)
						must(s.Close())
						co := defaultCompactOptions()
						co.TargetBytes = 2 << 20
						co.MinBytes = 1
						co.Compress = true
						co.PackSmall = true
						_, e = compactStore(dir, co)
						must(e)
						rp, e := repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, KeepUnchanged: true})
						must(e)
						if !rp.LiveSetOK {
							t.Fatal("recode proof")
						}
						s, e = OpenStore(dir)
						must(e)
						rr, e := s.reachabilityScan(false, nil)
						must(e)
						if !rr.OK() {
							t.Fatal(rr.Issues)
						}
						var packed, phys int64
						for _, u := range s.packUsagesLive(rr.liveSet()) {
							packed += u.Size
						}
						must(filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
							if e != nil {
								return e
							}
							if d.Type().IsRegular() {
								f, e := d.Info()
								if e != nil {
									return e
								}
								phys += f.Sys().(*syscall.Stat_t).Blocks * 512
							}
							return nil
						}))
						read := func(k string, off, n int) []byte {
							_, sm, e := s.headServed("b", k)
							must(e)
							b, e := s.readServedRange(sm, int64(off), int64(off+n))
							must(e)
							if len(b) != n {
								t.Fatal("range length")
							}
							return b
						}
						var saved struct {
							Geometry geometry926
							Extent   []int
							Morton   bool
						}
						must(json.Unmarshal(read("geometry", 0, len(meta)), &saved))
						if !bytes.Equal(mustJSON926(t, saved), meta) {
							t.Fatal("geometry identity")
						}
						l = build937(t, saved.Geometry.Shape, saved.Extent, saved.Geometry.Itemsize, saved.Morton)
						at, cpu := time.Now(), cpu924()
						gotData := read("data", 0, len(data))
						got := make([]byte, len(array))
						for _, tile := range l.tiles {
							scatter937(gotData[tile.Off:tile.Off+tile.Bytes], got, tile.Origin, tile.Extent, zero, g.Shape, tile.Origin, tileHi937(tile), g.Itemsize)
						}
						if !bytes.Equal(got, array) || !bytes.Equal(read("gap", 0, len(v.gap)), v.gap) || !bytes.Equal(read("table", 0, len(v.table)), v.table) || !bytes.Equal(restoreOriginal(got, read("pad", 0, len(pad))), raw) {
							t.Fatal("whole original stored source")
						}
						t.Logf("store937 file=%d ext=%v morton=%v tiles=%d pack=%d physical=%d replayCPU=%s replayWall=%s", fi, ext, morton, len(l.tiles), packed, phys, cpu924()-cpu, time.Since(at))
						must(s.Close())
						for _, q := range queries {
							if q.Source != g.Source {
								continue
							}
							for _, policy := range []string{"whole", "subtile", "dp16k"} {
								s, e = OpenStore(dir)
								must(e)
								runtime.GC()
								tr := &packTrace{}
								s.packTrace = tr
								var ma, mb runtime.MemStats
								runtime.ReadMemStats(&ma)
								at, cpu := time.Now(), cpu924()
								_, sm, e := s.headServed("b", "data")
								must(e)
								if sm.list != nil || sm.base != 0 {
									t.Fatal("flat verified geometry")
								}
								loGrid, gridCount, hi := make([]int, len(g.Shape)), make([]int, len(g.Shape)), make([]int, len(g.Shape))
								for i := range hi {
									hi[i] = q.Start[i] + q.Extent[i]
									loGrid[i] = q.Start[i] / ext[i]
									gridCount[i] = (hi[i]-1)/ext[i] - loGrid[i] + 1
								}
								idx := make([]int, 0, cells926(gridCount))
								c := make([]int, len(g.Shape))
								for n := 0; n < cells926(gridCount); n++ {
									coord926(n, gridCount, c)
									for j := range c {
										c[j] += loGrid[j]
									}
									idx = append(idx, l.lookup[offset926(c, l.Grid)])
								}
								sort.Ints(idx)
								out := make([]byte, q.Bytes)
								calls := 0
								if policy == "whole" {
									for i := 0; i < len(idx); {
										j := i + 1
										a := l.tiles[idx[i]].Off
										end := a + l.tiles[idx[i]].Bytes
										for j < len(idx) {
											next := l.tiles[idx[j]]
											same := sm.locate(int64(end-1)) == sm.locate(int64(next.Off))
											if (!same && next.Off != end) || next.Off+next.Bytes-a > 4<<20 {
												break
											}
											end = next.Off + next.Bytes
											j++
										}
										b, e := s.readServedRange(sm, int64(a), int64(end))
										must(e)
										calls++
										for _, k := range idx[i:j] {
											tile := l.tiles[k]
											lower, upper := make([]int, len(g.Shape)), make([]int, len(g.Shape))
											for z := range lower {
												lower[z] = max(q.Start[z], tile.Origin[z])
												upper[z] = min(hi[z], tile.Origin[z]+tile.Extent[z])
											}
											scatter937(b[tile.Off-a:tile.Off-a+tile.Bytes], out, tile.Origin, tile.Extent, q.Start, q.Extent, lower, upper, g.Itemsize)
										}
										i = j
									}

								} else {
									type span struct{ a, b, dst int }
									var spans []span
									for _, k := range idx {
										tile := l.tiles[k]
										lo, ex := make([]int, len(g.Shape)), make([]int, len(g.Shape))
										for z := range lo {
											lo[z] = max(q.Start[z], tile.Origin[z])
											ex[z] = min(hi[z], tile.Origin[z]+tile.Extent[z]) - lo[z]
										}
										n := len(lo)
										c, sc, dc := make([]int, n), make([]int, n), make([]int, n)
										for row := 0; row < cells926(ex[:n-1]); row++ {
											coord926(row, ex[:n-1], c[:n-1])
											c[n-1] = 0
											for z := range c {
												sc[z] = lo[z] + c[z] - tile.Origin[z]
												dc[z] = lo[z] + c[z] - q.Start[z]
											}
											off := tile.Off + offset926(sc, tile.Extent)*g.Itemsize
											dst := offset926(dc, q.Extent) * g.Itemsize
											spans = append(spans, span{off, off + ex[n-1]*g.Itemsize, dst})
										}
									}
									// Tiles are ordered by physical offset, and innermost rows by row-major order.
									for i := 1; i < len(spans); i++ {
										if spans[i].a < spans[i-1].b {
											t.Fatal("ordered disjoint requested spans")
										}
									}
									type group struct{ a, b, first, last int }
									var gs []group
									for i, r := range spans {
										if len(gs) > 0 {
											last := &gs[len(gs)-1]
											if r.b-last.a <= 4<<20 && (last.b == r.a || sm.locate(int64(last.b-1)) == sm.locate(int64(r.a))) {
												last.b, last.last = r.b, i+1
												continue
											}
										}
										gs = append(gs, group{r.a, r.b, i, i + 1})
									}
									if policy == "dp16k" && len(gs) > 1 {
										sum, run := make([]int64, len(sm.ends)+1), make([]int64, len(sm.ends)+1)
										ps := s.packSnap()
										prevPack := int32(-1)
										prevEnd := int64(-1)
										for i := range sm.ends {
											digest := sm.sum(i)
											loc, ok := s.packLookup(digest)
											if !ok {
												t.Fatal("expected packed observed geometry")
											}
											hdr := ps.locEntry(digest, loc).recHdr()
											start := int64(loc.off) - hdr
											n := int64(loc.stored) + hdr
											sum[i+1], run[i+1] = sum[i]+n, run[i]
											if prevPack != loc.pack || prevEnd != start {
												run[i+1]++
											}
											prevPack, prevEnd = loc.pack, start+n
										}
										price := func(a, b int) int64 {
											fi, la := sm.locate(int64(a)), sm.locate(int64(b-1))
											return sum[la+1] - sum[fi] + (1+run[la+1]-run[fi+1])*(16<<10)
										}
										dp := make([]int64, len(gs)+1)
										prev := make([]int, len(dp))
										for j := 1; j < len(dp); j++ {
											dp[j] = 1 << 62
											prev[j] = -1
											for i := j - 1; i >= 0; i-- {
												if gs[j-1].b-gs[i].a > 4<<20 {
													break
												}
												v := dp[i] + price(gs[i].a, gs[j-1].b)
												if v < dp[j] {
													dp[j], prev[j] = v, i
												}
											}
										}
										var picked []group
										for j := len(gs); j > 0; {
											i := prev[j]
											if i < 0 || i >= j {
												t.Fatal("finite grouping")
											}
											picked = append(picked, group{gs[i].a, gs[j-1].b, gs[i].first, gs[j-1].last})
											j = i
										}
										for i, j := 0, len(picked)-1; i < j; i, j = i+1, j-1 {
											picked[i], picked[j] = picked[j], picked[i]
										}
										gs = picked
									}
									for _, g := range gs {
										data, e := s.readServedRange(sm, int64(g.a), int64(g.b))
										must(e)
										calls++
										for _, r := range spans[g.first:g.last] {
											copy(out[r.dst:r.dst+r.b-r.a], data[r.a-g.a:r.b-g.a])
										}
									}
								}
								elapsed, spent := time.Since(at), cpu924()-cpu
								runtime.ReadMemStats(&mb)
								sha := sha256.Sum256(out)
								if hex.EncodeToString(sha[:]) != q.SHA256 {
									t.Fatal("exact query", q.Name)
								}
								t.Logf("query937 file=%d ext=%v morton=%v policy=%s name=%s bytes=%d tiles=%d logicalCalls=%d stored=%d calls=%d cpu=%s wall=%s alloc=%d", fi, ext, morton, policy, q.Name, len(out), len(idx), calls, tr.StoredBytes.Load(), tr.ReadAts.Load(), spent, elapsed, mb.TotalAlloc-ma.TotalAlloc)
								s.packTrace = nil
								must(s.Close())
							}
						}
						s, e = OpenStore(dir)
						must(e)
						defer s.Close()
						deep, e := s.Verify(true)
						must(e)
						if !deep.OK() {
							t.Fatal(deep.Issues)
						}
					})
				}
			}
		})
	}
}
