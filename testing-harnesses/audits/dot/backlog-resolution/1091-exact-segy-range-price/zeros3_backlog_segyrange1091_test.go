package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type segRangeRec1091 struct {
	p packEntry
	b []byte
}

func TestBacklogSegyRange1091(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1091_ROOT")
	files, e := filepath.Glob(filepath.Join(w, "segy1043-study", "corpus", "*"))
	if e != nil || len(files) != 3 {
		t.Fatal(e, len(files))
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, f := range files {
		original, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		oracle := map[string][2]int{"f3.sgy": {75, 414}, "long.sgy": {60000, 3}, "viking_small.segy": {600, 480}}[filepath.Base(f)]
		geo, ok := segSplit1043(original, oracle[0], oracle[1])
		if !ok {
			t.Fatal("known fixture geometry")
		}
		for _, group := range []bool{false, true} {
			ss := [][]byte{original}
			if group {
				ss = geo.streams
			}
			root, batch, data := segRecipe1043(original, ss)
			comp := newPackCompressor()
			comp.noRef = true
			comp.noAutoPreset = true
			p, entries, e := s.stagePack(tierWarm, batch, func(k [32]byte) ([]byte, error) { return data[k], nil }, func(_ compactCandidate, e error) error { return e }, comp)
			if e != nil {
				t.Fatal(e)
			}
			fi, e := os.Stat(p)
			if e != nil {
				t.Fatal(e)
			}
			verified := map[[32]byte]segRangeRec1091{}
			bodyMap := map[[32]byte][]byte{}
			_, _, e = verifyPackFileWhile(p, func(x packEntry, b, stored []byte) bool {
				if !bytes.Equal(b, data[x.sha]) {
					t.Error("pack proof")
					return false
				}
				verified[x.sha] = segRangeRec1091{x, bytes.Clone(b)}
				bodyMap[x.sha] = bytes.Clone(b)
				return true
			})
			if e != nil || len(verified) != len(data) || len(verified) != len(entries) {
				t.Fatal("records", e)
			}
			out, e := segRestore1043(root, bodyMap)
			if e != nil || !bytes.Equal(out, original) {
				t.Fatal("full", e)
			}
			// Every requested read charges unique fully proved records and directory. No fresh partial authentication claim.
			type query struct{ lo, hi int }
			selectRanges := func(qs []query) ([]byte, int64, int, error) {
				touched := map[[32]byte]bool{}
				var cost int64
				get := func(id [32]byte) ([]byte, error) {
					r, ok := verified[id]
					if !ok {
						return nil, fmt.Errorf("record missing")
					}
					if !touched[id] {
						touched[id] = true
						cost += int64(r.p.stored) + r.p.recHdr() + packIndexEntrySize
					}
					return r.b, nil
				}
				top, e := get(root)
				if e != nil || len(top) < 38 || sha256.Sum256(top) != root || string(top[:6]) != "ZS1043" {
					return nil, 0, 0, fmt.Errorf("root")
				}
				rr := ftReader{b: top[38:]}
				n, nf := int(rr.uint(32<<20)), int(rr.uint(4))
				ids := make([][32]byte, nf)
				for i := range ids {
					copy(ids[i][:], rr.take(32))
				}
				if rr.bad || n != len(original) {
					return nil, 0, 0, fmt.Errorf("directory")
				}
				set, e := parseBuildSet(rr.b)
				if e != nil {
					return nil, 0, 0, e
				}
				lookup := map[[32]byte]buildOutput{}
				for _, o := range set.outputs {
					lookup[o.id] = o
				}
				read := func(id [32]byte, lo, hi int) ([]byte, error) {
					o, ok := lookup[id]
					if !ok || lo < 0 || hi < lo || int64(hi) > o.size {
						return nil, fmt.Errorf("bounds")
					}
					if o.how == buildInline {
						return bytes.Clone(o.data[lo:hi]), nil
					}
					if o.how != buildChunks {
						return nil, fmt.Errorf("kind")
					}
					var out []byte
					pos := 0
					for _, p := range o.pieces {
						end := pos + int(p.n)
						x, y := max(lo, pos), min(hi, end)
						if x < y {
							if p.sum == ([32]byte{}) {
								out = append(out, make([]byte, y-x)...)
							} else {
								b, e := get(p.sum)
								if e != nil {
									return nil, e
								}
								from := int(p.off) + x - pos
								if from < 0 || from+y-x > len(b) {
									return nil, fmt.Errorf("record range")
								}
								out = append(out, b[from:from+y-x]...)
							}
						}
						pos = end
					}
					if len(out) != hi-lo {
						return nil, fmt.Errorf("span")
					}
					return out, nil
				}
				var result []byte
				if nf == 1 {
					for _, q := range qs {
						b, e := read(ids[0], q.lo, q.hi)
						if e != nil {
							return nil, 0, 0, e
						}
						result = append(result, b...)
					}
				} else if nf == 4 {
					pre := int(lookup[ids[0]].size)
					order, e := read(ids[3], 0, int(lookup[ids[3]].size))
					if e != nil {
						return nil, 0, 0, e
					}
					r := ftReader{b: order}
					stride := geo.min
					traces := 0
					for len(r.b) > 0 && !r.bad {
						l := int(r.uint(32 << 20))
						if l != stride-240 {
							return nil, 0, 0, fmt.Errorf("fixed length")
						}
						traces++
					}
					if r.bad || traces != geo.traces || pre+traces*stride != n {
						return nil, 0, 0, fmt.Errorf("geometry")
					}
					for _, q := range qs {
						lo, hi := q.lo, q.hi
						if lo < pre {
							end := min(hi, pre)
							b, e := read(ids[0], lo, end)
							if e != nil {
								return nil, 0, 0, e
							}
							result = append(result, b...)
							lo = end
						}
						for lo < hi {
							t := (lo - pre) / stride
							off := (lo - pre) % stride
							if t < 0 || t >= traces {
								return nil, 0, 0, fmt.Errorf("trace")
							}
							if off < 240 {
								end := min(hi-lo, 240-off)
								b, e := read(ids[1], t*240+off, t*240+off+end)
								if e != nil {
									return nil, 0, 0, e
								}
								result = append(result, b...)
								lo += end
							} else {
								end := min(hi-lo, stride-off)
								base := t*(stride-240) + off - 240
								b, e := read(ids[2], base, base+end)
								if e != nil {
									return nil, 0, 0, e
								}
								result = append(result, b...)
								lo += end
							}
						}
					}
				} else {
					return nil, 0, 0, fmt.Errorf("layout")
				}
				return result, cost, len(touched), nil
			}
			for _, size := range []int{4096, 65536, 1048576} {
				n := min(size, len(original))
				for i := 0; i < 6; i++ {
					lo := i * (len(original) - n) / 5
					at := time.Now()
					out, cost, rec, e := selectRanges([]query{{lo, lo + n}})
					if e != nil || !bytes.Equal(out, original[lo:lo+n]) {
						t.Fatal("range", e)
					}
					t.Logf("segyrange1091 name=%s grouped=%t mode=byte bytes=%d placement=%d pack=%d stored=%d records=%d ns=%d", filepath.Base(f), group, n, i, fi.Size()+32, cost, rec, time.Since(at).Nanoseconds())
				}
			}
			pre := len(geo.streams[0])
			for _, count := range []int{16, 64} {
				n := min(count, geo.traces)
				var qs []query
				var expected []byte
				for j := 0; j < n; j++ {
					i := j * (geo.traces - 1) / max(1, n-1)
					lo := pre + i*geo.min
					qs = append(qs, query{lo, lo + 240})
					expected = append(expected, original[lo:lo+240]...)
				}
				at := time.Now()
				out, cost, rec, e := selectRanges(qs)
				if e != nil || !bytes.Equal(out, expected) {
					t.Fatal("headers", e)
				}
				t.Logf("segyrange1091 name=%s grouped=%t mode=headers bytes=%d placement=0 pack=%d stored=%d records=%d ns=%d", filepath.Base(f), group, len(expected), fi.Size()+32, cost, rec, time.Since(at).Nanoseconds())
			}
			if e = os.Remove(p); e != nil {
				t.Fatal(e)
			}
		}
	}
}
