package main

import (
	"bytes"
	"crypto/sha256"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

// No fallback block is skipped. A frame containing any fallback does not
// enter this reference lane and remains on the full native scan.
func zs235Definitions(b *repZSBlockRec) uint8 {
	if b.Type != repZSBlockCompressed {
		return 0
	}
	var m uint8
	if b.LitMode == repZSlitComp {
		m |= 1
	}
	if b.NSeq > 0 {
		for x := 0; x < 3; x++ {
			if b.Modes>>uint(6-2*x)&3 != 3 {
				m |= 2 << x
			}
		}
	}
	return m
}

type zs235Origins [4]int

func zs235Linear(bs []repZSBlockRec, q int) zs235Origins {
	r := zs235Origins{-1, -1, -1, -1}
	for j := 0; j < q; j++ {
		m := zs235Definitions(&bs[j])
		for x := range r {
			if m&(1<<x) != 0 {
				r[x] = j
			}
		}
	}
	return r
}

type zs235Bits struct{ v [4][]uint64 }

func zs235Build(bs []repZSBlockRec) *zs235Bits {
	z := new(zs235Bits)
	for x := range z.v {
		z.v[x] = make([]uint64, (len(bs)+63)/64)
	}
	for j := range bs {
		m := zs235Definitions(&bs[j])
		for x := range z.v {
			if m&(1<<x) != 0 {
				z.v[x][j/64] |= 1 << uint(j%64)
			}
		}
	}
	return z
}
func (z *zs235Bits) get(q int) zs235Origins {
	r := zs235Origins{-1, -1, -1, -1}
	if q == 0 {
		return r
	}
	q--
	for x, v := range z.v {
		j := q / 64
		w := v[j] & (^uint64(0) >> uint(63-q%64))
		for w == 0 && j > 0 {
			j--
			w = v[j]
		}
		if w != 0 {
			r[x] = 64*j + bits.Len64(w) - 1
		}
	}
	return r
}
func zs235State(f *repZSFrameRec, o zs235Origins) (st repZScodingState, e error) {
	if j := o[0]; j >= 0 {
		b := f.Blocks[j]
		h, n, e := repZSreadHuffTree(b.TreeDesc)
		if e != nil || n != len(b.TreeDesc) {
			return st, repCorrupt("zstd block %d tree", j)
		}
		st.huff = h
	}
	for x, j := range o[1:] {
		if j >= 0 {
			b := f.Blocks[j]
			tabs, n, e := repZSparseSeqTables(b.Modes, b.TabBytes, repZSpredTables)
			if e != nil || n != len(b.TabBytes) {
				return st, repCorrupt("zstd block %d tables", j)
			}
			st.fse[x] = tabs[x]
		}
	}
	return st, nil
}
func TestBacklogEntropy235Predecessor(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_235_ROOT")
	for _, name := range []string{"source-default.zst", "source-4096.zst", "source-1024.zst"} {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, name))
			if e != nil {
				t.Fatal(e)
			}
			var plain, units bytes.Buffer
			parsed, e := repZSParse(bytes.NewReader(raw), &plain, &units, repZSOptions{})
			if e != nil {
				t.Fatal(e)
			}
			var replay bytes.Buffer
			if _, e = repZSReplaySkeleton(&replay, parsed.Skeleton, bytes.NewReader(units.Bytes()), bytes.NewReader(plain.Bytes())); e != nil || !bytes.Equal(raw, replay.Bytes()) {
				t.Fatal("native exact replay", e)
			}
			t.Logf("compressed=%d plain=%d sha=%x frames=%d", len(raw), plain.Len(), sha256.Sum256(raw), len(parsed.Skeleton.Frames))
			for fi := range parsed.Skeleton.Frames {
				f := &parsed.Skeleton.Frames[fi]
				if f.Skippable {
					continue
				}
				bs := f.Blocks
				fallback := 0
				for _, b := range bs {
					if b.Type == repZSBlockFallback {
						fallback++
					}
				}
				t.Logf("frame=%d blocks=%d fallback=%d", fi, len(bs), fallback)
				if fallback != 0 {
					continue
				}
				start := time.Now()
				idx := zs235Build(bs)
				build := time.Since(start)
				for q := 0; q <= len(bs); q++ {
					if got, want := idx.get(q), zs235Linear(bs, q); got != want {
						t.Fatal(q, got, want)
					}
				}
				z := &zsSeek{s: parsed.Skeleton, first: make([]int, len(parsed.Skeleton.Frames))}
				rng := rand.New(rand.NewPCG(235, 719))
				qs := make([]int, 128)
				for i := range qs {
					qs[i] = len(bs)/2 + rng.IntN(max(1, len(bs)-len(bs)/2))
				}
				// Check the complete native entropy state, not only origin positions.
				for _, q := range qs {
					a, e := z.state(nil, zsSeg{frame: fi, block: q})
					if e != nil {
						t.Fatal(e)
					}
					b, e := zs235State(f, idx.get(q))
					if e != nil || !reflect.DeepEqual(a, b) {
						t.Fatal("state mismatch", q, e)
					}
				}
				n := 128
				for rep := 0; rep < 4; rep++ {
					for _, indexed := range []bool{rep%2 == 1, rep%2 == 0} {
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						for k := 0; k < n; k++ {
							q := qs[k%len(qs)]
							var st repZScodingState
							if indexed {
								st, e = zs235State(f, idx.get(q))
							} else {
								st, e = z.state(nil, zsSeg{frame: fi, block: q})
							}
							if e != nil {
								t.Fatal(e)
							}
							runtime.KeepAlive(st)
						}
						wall := time.Since(at)
						runtime.ReadMemStats(&b)
						t.Logf("frame=%d blocks=%d indexed=%t rep=%d queries=%d index_bytes=%d build=%s wall=%s alloc=%d", fi, len(bs), indexed, rep, n, 4*len(idx.v[0])*8, build, wall, b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
		})
	}
}
