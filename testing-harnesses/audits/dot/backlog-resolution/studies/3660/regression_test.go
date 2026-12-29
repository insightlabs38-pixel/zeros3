package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sort"
	"testing"
	"time"
)

type testSparseSpan3660 struct {
	start, end, physical int64
	fill                 [4]byte
	kind                 uint16
}
type sparseInterior3660 struct {
	lo, hi  uint64
	pattern [4]byte
}

func coalesceAndroidFill3660(spans []testSparseSpan3660) []testSparseSpan3660 {
	out := make([]testSparseSpan3660, 0, len(spans))
	for _, x := range spans {
		if n := len(out); n > 0 && x.kind == 0xcac2 && out[n-1].kind == x.kind && out[n-1].end == x.start && out[n-1].fill == x.fill {
			out[n-1].end = x.end
		} else {
			out = append(out, x)
		}
	}
	return out
}
func stageSparseInteriors3660(w *VolumeWriter, spans []testSparseSpan3660) (st VolumeCommitStats, mapped int64, calls int, err error) {
	geo := w.view.geo
	bs := geo.block()
	var interior []sparseInterior3660
	for _, x := range spans {
		if x.kind != 0xcac2 || x.fill == ([4]byte{}) {
			continue
		}
		lo, hi := (x.start+bs-1)/bs, x.end/bs
		if lo < hi {
			interior = append(interior, sparseInterior3660{uint64(lo), uint64(hi), x.fill})
			mapped += (hi - lo) * bs
		}
	}
	if len(interior) == 0 {
		return
	}
	k := w.s.newVolSink(256<<10, &st)
	defer k.abort()
	patterns := map[[4]byte][32]byte{}
	chunkLen := max(int64(64<<10), bs)
	for _, x := range interior {
		if _, ok := patterns[x.pattern]; !ok {
			body := bytes.Repeat(x.pattern[:], int(chunkLen/4))
			sum := sha256.Sum256(body)
			if err = k.put(sum, body, false); err != nil {
				return
			}
			patterns[x.pattern] = sum
		}
	}
	per := uint64(chunkLen / bs)
	type key struct {
		level   int
		pattern [4]byte
	}
	full := map[key]volChild{}
	var build func(int, uint64) (volChild, error)
	build = func(level int, base uint64) (volChild, error) {
		calls++
		span := geo.span(level)
		end := base + span
		first := sort.Search(len(interior), func(i int) bool { return interior[i].hi > base })
		if first == len(interior) || interior[first].lo >= end {
			return volChild{}, nil
		}
		f := interior[first]
		covered := f.lo <= base && f.hi >= end
		fk := key{level, f.pattern}
		if covered {
			if v, ok := full[fk]; ok {
				return v, nil
			}
		}
		node := &volNode{geo: geo, level: level, leaf: level == 0}
		var n uint64
		if node.leaf {
			for _, x := range interior[first:] {
				if x.lo >= end {
					break
				}
				lo, hi := max(base, x.lo), min(end, x.hi)
				for pos := lo; pos < hi; {
					take := min(per, hi-pos)
					node.rows = volAppendRow(node.rows, volRow{start: pos - base, n: take, sum: patterns[x.pattern], clen: uint32(chunkLen), kind: volData, log: geo.blockLog})
					n += take
					pos += take
				}
			}
		} else {
			cs := geo.span(level - 1)
			for slot := 0; slot < geo.fan(); slot++ {
				x, e := build(level-1, base+uint64(slot)*cs)
				if e != nil {
					return volChild{}, e
				}
				if x.ref.n > 0 {
					node.kids = append(node.kids, volKid{slot: slot, volChild: x})
					n += x.data
				}
			}
		}
		if n == 0 {
			return volChild{}, nil
		}
		body := node.encode()
		ref := volRef{sum: sha256.Sum256(body), n: uint32(len(body)), level: uint8(level)}
		if _, e := parseVolNode(body, geo, level); e != nil {
			return volChild{}, e
		}
		if e := k.put(ref.sum, body, true); e != nil {
			return volChild{}, e
		}
		result := volChild{ref: ref, data: n}
		if covered {
			if n != span {
				return volChild{}, errRepMismatch
			}
			full[fk] = result
		}
		return result, nil
	}
	level := 0
	for geo.span(level) < geo.blocks(w.size) {
		level++
	}
	root, e := build(level, 0)
	if e != nil {
		err = e
		return
	}
	if root.data*uint64(bs) != uint64(mapped) {
		err = errRepMismatch
		return
	}
	if err = k.flush(); err != nil {
		return
	}
	w.s.vols.mu.Lock()
	w.view.tree = root
	w.capRefs = []volRef{root.ref}
	w.folded = true
	w.s.vols.mu.Unlock()
	return
}
func actualSpans3660(t *testing.T, wire []byte, size int64) []testSparseSpan3660 {
	t.Helper()
	if len(wire) < 28 || binary.LittleEndian.Uint32(wire) != 0xed26ff3a {
		t.Fatal("actual source sparse header")
	}
	block := int64(binary.LittleEndian.Uint32(wire[12:]))
	count := int(binary.LittleEndian.Uint32(wire[20:]))
	at := int(binary.LittleEndian.Uint16(wire[8:]))
	ch := int(binary.LittleEndian.Uint16(wire[10:]))
	var spans []testSparseSpan3660
	pos := int64(0)
	for i := 0; i < count; i++ {
		if at+ch > len(wire) {
			t.Fatal("header boundary")
		}
		kind := binary.LittleEndian.Uint16(wire[at:])
		n := int64(binary.LittleEndian.Uint32(wire[at+4:])) * block
		total := int(binary.LittleEndian.Uint32(wire[at+8:]))
		if total < ch || at+total > len(wire) || n <= 0 || n > size-pos {
			t.Fatal("wire span")
		}
		v := testSparseSpan3660{start: pos, end: pos + n, kind: kind, physical: int64(at + ch)}
		switch kind {
		case 0xcac1:
			if int64(total-ch) != n {
				t.Fatal("raw source range")
			}
		case 0xcac2:
			if total != ch+4 {
				t.Fatal("fill source range")
			}
			copy(v.fill[:], wire[at+ch:at+ch+4])
		case 0xcac3:
			if total != ch {
				t.Fatal("hole source range")
			}
		default:
			t.Fatal("unexpected source chunk")
		}
		spans = append(spans, v)
		pos += n
		at += total
	}
	if pos != size || at != len(wire) {
		t.Fatal("source complete")
	}
	return coalesceAndroidFill3660(spans)
}

type pairSource3660 struct {
	Name, Path   string
	WireSHA      string `json:"wire_sha"`
	Logical      int64
	ExternalFull bool `json:"external_full"`
}

func TestBacklogNativeRepeatedPairDiff3660(t *testing.T) {
	load := func(path string) []pairSource3660 {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		var xs []pairSource3660
		if e = json.Unmarshal(b, &xs); e != nil || len(xs) != 2 {
			t.Fatal(e)
		}
		return xs
	}
	as, bs := load("/tmp/zs-resume/studies/3654/out/producer.json"), load("/tmp/zs-resume/studies/3659/out/producer.json")
	for i, aa := range as {
		bb := bs[i]
		for _, block := range []int{4096, 65536} {
			t.Run(fmt.Sprintf("%s-%d", aa.Name, block), func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				stage := func(src *pairSource3660) (*VolumeReader, func(), []testSparseSpan3660) {
					size := aa.Logical
					var spans []testSparseSpan3660
					if src != nil {
						wire, e := os.ReadFile(src.Path)
						must(e)
						if fmt.Sprintf("%x", sha256.Sum256(wire)) != src.WireSHA || src.Logical != size {
							t.Fatal("actual source identity")
						}
						spans = actualSpans3660(t, wire, size)
					}
					w, e := s.volumeCreateWriter(size, VolumeGeometry{Block: block})
					must(e)
					if len(spans) > 0 {
						func() { defer s.beginOp()(); _, _, _, e = stageSparseInteriors3660(w, spans); must(e) }()
					}
					if aa.ExternalFull {
						root, e := w.Commit()
						must(e)
						must(w.Close())
						r, e := s.VolumeOpenReader(root.Volume, root.Gen)
						must(e)
						return r, func() { must(r.Close()) }, spans
					}
					root := &VolumeRoot{Volume: w.vol, Gen: 1, Size: size, Created: time.Now().UTC(), geo: w.view.geo, tree: w.view.tree.ref, Data: w.view.tree.data, Zero: w.view.tree.zero}
					root.seal()
					return &VolumeReader{s: s, root: root, view: w.view}, func() { must(w.Close()) }, spans
				}
				a, closeA, af := stage(&aa)
				defer closeA()
				b, closeB, bf := stage(&bb)
				defer closeB()
				empty, closeEmpty, _ := stage(nil)
				defer closeEmpty()
				var fills []VolumeRange
				for _, x := range bf {
					if x.kind != 0xcac2 || x.fill == ([4]byte{}) {
						continue
					}
					lo, hi := (x.start+int64(block)-1)/int64(block)*int64(block), x.end/int64(block)*int64(block)
					if lo < hi {
						fills = append(fills, VolumeRange{lo, hi - lo})
					}
				}
				if len(fills) != 2 || len(af) != len(bf) {
					t.Fatal("actual two patterns")
				}
				p, ok := s.repeatedVolumePairDiff(a, b)
				if !ok || len(p) != 1 {
					t.Fatal("actual repeated pair optimization not selected", ok, p)
				}
				p, ok = s.repeatedVolumePairDiff(empty, b)
				if !ok || len(p) != 2 {
					t.Fatal("actual empty pair optimization not selected", ok, p)
				}
				for _, q := range []struct {
					base, target *VolumeReader
					want         []VolumeRange
				}{{a, b, fills[1:]}, {empty, b, fills}, {b, a, fills[1:]}} {
					start := time.Now()
					got, next, e := s.volChanges(q.base, q.target, 0, 0)
					must(e)
					if next != 0 || !reflect.DeepEqual(got, q.want) {
						t.Fatal("actual changed logical extent", got, q.want, next)
					}
					t.Logf("actual logical=%d block=%d ranges=%v wall=%s", aa.Logical, block, got, time.Since(start))
					for _, off := range []int64{0, 1, fills[0].Off - 1, fills[0].Off + 17, fills[1].Off + 1, fills[1].Off + fills[1].Len - 1, aa.Logical - 1} {
						for _, limit := range []int{1, 2, 0} {
							got, next, e = s.volChanges(q.base, q.target, off, limit)
							must(e)
							if aa.ExternalFull {
								want, n, g := s.stockVolChanges3660(q.base, q.target, off, limit)
								must(g)
								if n != next || !reflect.DeepEqual(want, got) {
									t.Fatal("stock map diff page", off, limit, got, want, next, n)
								}
							} else {
								var expected []VolumeRange
								for _, r := range q.want {
									lo, hi := max(r.Off, off), r.Off+r.Len
									if lo < hi {
										expected = append(expected, VolumeRange{lo, hi - lo})
									}
								}
								if len(expected) == 0 {
									expected = []VolumeRange{}
								}
								var n int64
								if limit > 0 && len(expected) > limit {
									n = expected[limit].Off
									expected = expected[:limit]
								}
								if n != next || !reflect.DeepEqual(got, expected) {
									t.Fatal("giant exact expected page", off, limit, got, expected, next, n)
								}
							}
						}
					}
				}
				if aa.ExternalFull { // Incompatible row-only sparse base and root size-only control.
					w, e := s.volumeCreateWriter(aa.Logical, VolumeGeometry{Block: block})
					must(e)
					_, e = w.WriteAt(bytes.Repeat([]byte{3}, block), 0)
					must(e)
					r, e := w.Commit()
					must(e)
					must(w.Close())
					q, e := s.VolumeOpenReader(r.Volume, r.Gen)
					must(e)
					defer q.Close()
					a0, n0, e := s.stockVolChanges3660(q, b, 0, 2)
					must(e)
					a1, n1, e := s.volChanges(q, b, 0, 2)
					must(e)
					if n0 != n1 || !reflect.DeepEqual(a0, a1) {
						t.Fatal("incompatible stock fallback")
					}
					root := *b.root
					root.Size += int64(block)
					root.seal()
					larger := &VolumeReader{s: s, root: &root, view: b.view}
					a0, n0, e = s.stockVolChanges3660(b, larger, 0, 1)
					must(e)
					a1, n1, e = s.volChanges(b, larger, 0, 1)
					must(e)
					if n0 != n1 || !reflect.DeepEqual(a0, a1) {
						t.Fatal("same map different size")
					}
				}
			})
		}
	}
}
