package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type query928 struct {
	Source, Name, SHA256 string
	Start, Extent        []int
	Bytes                int
}
type geometry928 struct {
	Source, Dataset string
	Shape           []int
	ChunkShape      []int `json:"chunk_shape"`
	Itemsize        int
	Filters         []hdfFilter924
	Chunks          []hdfChunk924
}

func cells928(x []int) int {
	n := 1
	for _, v := range x {
		n *= v
	}
	return n
}
func offset928(c, shape []int) int {
	n := 0
	for i, v := range c {
		n = n*shape[i] + v
	}
	return n
}
func coord928(n int, shape []int, c []int) {
	for i := len(shape) - 1; i >= 0; i-- {
		c[i] = n % shape[i]
		n /= shape[i]
	}
}

type interval928 struct{ off, n int }

func spans928(q query928, g geometry928) []interval928 {
	var out []interval928
	dims := len(g.Shape)
	c := make([]int, dims)
	runs := cells928(q.Extent[:dims-1])
	run := q.Extent[dims-1] * g.Itemsize
	for k := 0; k < runs; k++ {
		coord928(k, q.Extent[:dims-1], c[:dims-1])
		for i := 0; i < dims; i++ {
			c[i] += q.Start[i]
		}
		c[dims-1] = q.Start[dims-1]
		off := offset928(c, g.Shape) * g.Itemsize
		if len(out) > 0 && out[len(out)-1].off+out[len(out)-1].n == off {
			out[len(out)-1].n += run
		} else {
			out = append(out, interval928{off, run})
		}
	}
	return out
}
func TestBacklogHDFQuery928(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_928_ROOT")
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	load := func(p string) []byte { b, e := os.ReadFile(p); must(e); return b }
	var geos []geometry928
	must(json.Unmarshal(load(filepath.Join(w, "hdfgeometry923-study", "geometry.json")), &geos))
	var queries []query928
	must(json.Unmarshal(load(filepath.Join(w, "hdfchunkcover928-study", "expected.json")), &queries))
	for fi, g := range geos {
		t.Run(g.Source, func(t *testing.T) {
			raw := load(filepath.Join(w, "stem918-corpus", g.Source))
			array := load(filepath.Join(w, "hdf925-canonical", g.Source+".array"))
			pad := load(filepath.Join(w, "hdf925-canonical", g.Source+".pad"))
			v := makeHDF924(t, raw, hdfShape924{g.Source, g.Dataset, g.Shape, g.ChunkShape, g.Itemsize, g.Filters, g.Chunks})
			geometry, err := json.Marshal(g)
			must(err)
			chunkBytes := cells928(g.ChunkShape) * g.Itemsize
			restore := func(a, p []byte) []byte {
				out := make([]byte, 0, len(v.unshuffle))
				po := 0
				c := make([]int, len(g.Shape))
				global := make([]int, len(c))
				for _, ch := range g.Chunks {
					for cell := 0; cell < cells928(g.ChunkShape); cell++ {
						coord928(cell, g.ChunkShape, c)
						valid := true
						for i, n := range c {
							global[i] = n + ch.Coord[i]
							valid = valid && global[i] < g.Shape[i]
						}
						if valid {
							off := offset928(global, g.Shape) * g.Itemsize
							out = append(out, a[off:off+g.Itemsize]...)
						} else {
							if po+g.Itemsize > len(p) {
								t.Fatal("padding extent")
							}
							out = append(out, p[po:po+g.Itemsize]...)
							po += g.Itemsize
						}
					}
				}
				if po != len(p) || !bytes.Equal(out, v.unshuffle) {
					t.Fatal("projected decoded identity")
				}
				return out
			}
			modes := []string{"raw", "chunk", "row"}
			for mode, name := range modes {
				if mode != 2 {
					continue
				}
				t.Run(name, func(t *testing.T) {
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
					put("geometry", geometry)
					if mode == 0 {
						put("data", raw)
					} else {
						put("gap", v.gap)
						put("table", v.table)
						if mode == 1 {
							put("data", v.unshuffle)
						} else {
							put("data", array)
							put("pad", pad)
						}
					}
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
					var persisted geometry928
					must(json.Unmarshal(read("geometry", 0, len(geometry)), &persisted))
					if !bytes.Equal(mustJSON928(t, persisted), geometry) {
						t.Fatal("geometry persistence")
					}
					at, cpu := time.Now(), cpu924()
					var got []byte
					if mode == 0 {
						got = read("data", 0, len(raw))
					} else {
						p := v.unshuffle
						if mode == 1 {
							p = read("data", 0, len(p))
						} else {
							p = restore(read("data", 0, len(array)), read("pad", 0, len(pad)))
						}
						got = replayHDF924(t, read("gap", 0, len(v.gap)), read("table", 0, len(v.table)), p, g.Itemsize, true)
					}
					if !bytes.Equal(got, raw) {
						t.Fatal("full original file")
					}
					t.Logf("store928 file=%d mode=%s pack=%d physical=%d replayCPU=%s replayWall=%s", fi, name, packed, phys, cpu924()-cpu, time.Since(at))
					must(s.Close())
					for _, q := range queries {
						if q.Source != g.Source {
							continue
						}
						for _, gap := range []int{0, 4096, 32768, -1, -2} {
							if mode != 2 && gap != 0 {
								continue
							}
							s, e = OpenStore(dir)
							must(e)
							runtime.GC()
							trace := &packTrace{}
							s.packTrace = trace
							var ma, mb runtime.MemStats
							runtime.ReadMemStats(&ma)
							at, cpu := time.Now(), cpu924()
							var got []byte
							if mode == 2 {
								sp := spans928(q, persisted)
								_, sm, err := s.headServed("b", "data")
								must(err)
								if sm.list != nil || sm.base != 0 || len(sm.ends) == 0 || sm.ends[len(sm.ends)-1] != int64(len(array)) {
									t.Fatal("flat verified manifest geometry required on these fixtures")
								}
								readView := func(off, n int) []byte {
									b, e := s.readServedRange(sm, int64(off), int64(off+n))
									must(e)
									if len(b) != n {
										t.Fatal("range extent")
									}
									return b
								}

								for i := 0; i < len(sp); {
									j := i + 1
									end := sp[i].off + sp[i].n
									for j < len(sp) {
										same := sm.locate(int64(end-1)) == sm.locate(int64(sp[j].off))
										merge := (gap >= 0 && sp[j].off-end <= gap) || (gap == -1 && same) || (gap == -2 && (same || sp[j].off-end <= 4096))
										if !merge || sp[j].off+sp[j].n-sp[i].off > 4<<20 {
											break
										}
										end = sp[j].off + sp[j].n
										j++
									}
									b := readView(sp[i].off, end-sp[i].off)
									for _, r := range sp[i:j] {
										off := r.off - sp[i].off
										got = append(got, b[off:off+r.n]...)
									}
									i = j
								}
							} else {
								cache := map[int][]byte{}
								index := map[int]int{}
								for i, ch := range persisted.Chunks {
									index[offset928(ch.Coord, persisted.Shape)] = i
								}
								c := make([]int, len(g.Shape))
								loc := make([]int, len(c))
								base := make([]int, len(c))
								for n := 0; n < cells928(q.Extent); n++ {
									coord928(n, q.Extent, c)
									for i := range c {
										c[i] += q.Start[i]
										base[i] = c[i] / g.ChunkShape[i] * g.ChunkShape[i]
										loc[i] = c[i] - base[i]
									}
									ix, ok := index[offset928(base, g.Shape)]
									if !ok {
										t.Fatal("missing chunk")
									}
									b, ok := cache[ix]
									if !ok {
										ch := persisted.Chunks[ix]
										if mode == 0 {
											r, e := zlib.NewReader(bytes.NewReader(read("data", ch.Offset, ch.Bytes)))
											must(e)
											b, e = io.ReadAll(io.LimitReader(r, int64(chunkBytes+1)))
											must(e)
											must(r.Close())
											if g.Itemsize > 1 {
												b = num924(b, g.Itemsize, true)
											}
										} else {
											b = read("data", ix*chunkBytes, chunkBytes)
										}
										if len(b) != chunkBytes {
											t.Fatal("chunk length")
										}
										cache[ix] = b
									}
									off := offset928(loc, g.ChunkShape) * g.Itemsize
									got = append(got, b[off:off+g.Itemsize]...)
								}
							}
							elapsed, spent := time.Since(at), cpu924()-cpu
							runtime.ReadMemStats(&mb)
							hash := sha256.Sum256(got)
							if len(got) != q.Bytes || hex.EncodeToString(hash[:]) != q.SHA256 {
								t.Fatal("query exact", q.Name, name, gap)
							}
							t.Logf("query928 file=%d mode=%s gap=%d name=%s bytes=%d stored=%d calls=%d cpu=%s wall=%s alloc=%d", fi, name, gap, q.Name, len(got), trace.StoredBytes.Load(), trace.ReadAts.Load(), spent, elapsed, mb.TotalAlloc-ma.TotalAlloc)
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
		})
	}
}
func mustJSON928(t *testing.T, v any) []byte {
	b, e := json.Marshal(v)
	if e != nil {
		t.Fatal(e)
	}
	return b
}

var _ = fmt.Sprint
