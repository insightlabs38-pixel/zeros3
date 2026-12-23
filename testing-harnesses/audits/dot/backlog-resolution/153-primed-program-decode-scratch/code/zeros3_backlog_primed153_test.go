package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

func xd153Legacy(b, dict []byte, limit int64) ([]byte, error) {
	n, w := binary.Uvarint(b)
	if w <= 0 || n == 0 || n > uint64(limit) {
		return nil, errDelta
	}
	win := make([]byte, len(dict)+int(n))
	copy(win, dict)
	var m lzrcModel
	m.reset()
	if lzrcDecode(win, len(dict), b[w:], &m) != nil {
		return nil, errDelta
	}
	return win[len(dict):], nil
}

type xd153Case struct{ stream, dict, plain []byte }

func TestBacklogPrimed153(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	ids := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185"}
	for _, family := range []string{"source", "elf"} {
		t.Run(family, func(t *testing.T) {
			var in [][]byte
			for _, id := range ids {
				p := filepath.Join(root, "wholetrace47", "corpus", id+".go.txt")
				if family == "elf" {
					p = filepath.Join(root, "exe71", id, "zeros3")
				}
				b, e := os.ReadFile(p)
				if e != nil {
					t.Fatal(e)
				}
				in = append(in, b[:4<<20])
			}
			base, target := in[0], in[1]
			blob, _, e := xdEncode([]xdSrc{{sha: sha256.Sum256(base), data: base}}, target, 64<<10)
			if e != nil {
				t.Fatal(e)
			}
			h, more, e := xdParseHeader(blob)
			if e != nil || more || h.total != int64(len(blob)) {
				t.Fatal("native envelope", e)
			}
			var cases, control []xd153Case
			var stored, program int
			for i, f := range h.frames {
				payload := blob[f.poff : f.poff+f.plen]
				original, e := xdDecodeFrame(&h, i, payload)
				if e != nil {
					t.Fatal(e)
				}
				// Exact native target fragment reconstruction from the original ops.
				for _, o := range original {
					var got []byte
					if o.base < 0 {
						got = o.lit
					} else {
						got = base[o.off : o.off+o.n]
					}
					if !bytes.Equal(got, target[o.tpos:o.tpos+o.n]) {
						t.Fatal("native source target differs")
					}
				}
				prog := payload
				if f.mode == xdModeDeflate {
					prog, e = xdInflate(payload, xdMaxProgram)
					if e != nil {
						t.Fatal(e)
					}
				}
				if len(prog) < 64 || len(prog) > 64<<10 || len(h.bases) == 0 {
					continue
				}
				if len(control) < 16 {
					if z := xdLZRCPayload(prog, nil, len(prog)+512); z != nil {
						control = append(control, xd153Case{z, nil, prog})
					}
				}
				if len(cases) >= 32 {
					continue
				}
				for _, n := range []int{8 << 10, 32 << 10} {
					if len(prog) > n {
						continue
					}
					off := min(int(f.tpos), len(base)-n)
					dict := base[off : off+n]
					z := xdLZRCPayload(prog, dict, len(prog)+512)
					if z == nil {
						continue
					}
					// Re-envelope the exact native legacy program with the native primed
					// descriptor and native LZRC stream; check normal lowering semantics.
					seg := xdDictSeg{base: 0, off: int64(off), n: int64(n)}
					enc := append(xdDictDesc([]xdDictSeg{seg}), z...)
					hh := h
					hh.ver = xdVersionLZRC
					hh.frames = slices.Clone(h.frames)
					hh.frames[i].mode = xdModeLZRC | xdModeDict
					hh.frames[i].plen = int64(len(enc))
					ops, e := xdDecodeFrameWith(&hh, i, enc, func(s []xdDictSeg) ([]byte, error) {
						if len(s) != 1 || s[0] != seg {
							t.Fatal("dict desc differs")
						}
						return dict, nil
					})
					if e != nil || !reflect.DeepEqual(ops, original) {
						t.Fatal("primed native frame differs", e)
					}
					cases = append(cases, xd153Case{z, dict, prog})
					stored += len(z)
					program += len(prog)
				}
			}
			if len(cases) < 3 || len(control) < 2 {
				t.Fatalf("not enough actual programs primed=%d control=%d", len(cases), len(control))
			}
			t.Logf("real frames=%d eligible=%d bytes_program=%d encoded=%d controls=%d", len(h.frames), len(cases), program, stored, len(control))
			for _, lane := range []struct {
				name  string
				cases []xd153Case
			}{{"eligible-primed", cases}, {"unprimed-control", control}} {
				t.Run(lane.name, func(t *testing.T) {
					// Preserve the first result beyond unrelated later decoder calls.
					first := lane.cases[0]
					hold, e := xdLZRCDecode(first.stream, first.dict, int64(len(first.plain)))
					if e != nil {
						t.Fatal(e)
					}
					var wg sync.WaitGroup
					for w := 0; w < 4; w++ {
						wg.Add(1)
						go func(w int) {
							defer wg.Done()
							for j := 0; j < 32; j++ {
								v := lane.cases[(w+j)%len(lane.cases)]
								got, e := xdLZRCDecode(v.stream, v.dict, int64(len(v.plain)))
								if e != nil || !bytes.Equal(got, v.plain) {
									t.Error("concurrent program identity", e)
									return
								}
							}
						}(w)
					}
					wg.Wait()
					for rep := 0; rep < 6; rep++ {
						for k := 0; k < 2; k++ {
							old := (k+rep)%2 == 0
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							start := time.Now()
							for j := 0; j < 192; j++ {
								v := lane.cases[j%len(lane.cases)]
								var got []byte
								var e error
								if old {
									got, e = xd153Legacy(v.stream, v.dict, int64(len(v.plain)))
								} else {
									got, e = xdLZRCDecode(v.stream, v.dict, int64(len(v.plain)))
								}
								if e != nil || !bytes.Equal(got, v.plain) {
									t.Fatal("decoded native program differs", e)
								}
							}
							elapsed := time.Since(start)
							runtime.ReadMemStats(&b)
							if !bytes.Equal(hold, first.plain) {
								t.Fatal("returned program aliases scratch")
							}
							t.Logf("rep=%d legacy=%t ns/op=%d B/op=%d allocs/op=%d", rep, old, elapsed.Nanoseconds()/192, (b.TotalAlloc-a.TotalAlloc)/192, (b.Mallocs-a.Mallocs)/192)
						}
					}
				})
			}
		})
	}
}
