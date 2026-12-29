package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"sort"
	"testing"
	"time"
)

type testSparseSpan3658 struct {
	start, end, physical int64
	fill                 [4]byte
	kind                 uint16
}
type sparseInterior3658 struct {
	lo, hi  uint64
	pattern [4]byte
}

func coalesceAndroidFill3658(spans []testSparseSpan3658) []testSparseSpan3658 {
	out := make([]testSparseSpan3658, 0, len(spans))
	for _, x := range spans {
		if n := len(out); n > 0 && x.kind == 0xcac2 && out[n-1].kind == x.kind && out[n-1].end == x.start && out[n-1].fill == x.fill {
			out[n-1].end = x.end
		} else {
			out = append(out, x)
		}
	}
	return out
}
func stageSparseInteriors3658(w *VolumeWriter, spans []testSparseSpan3658) (st VolumeCommitStats, mapped int64, calls int, err error) {
	geo := w.view.geo
	bs := geo.block()
	var interior []sparseInterior3658
	for _, x := range spans {
		if x.kind != 0xcac2 || x.fill == ([4]byte{}) {
			continue
		}
		lo, hi := (x.start+bs-1)/bs, x.end/bs
		if lo < hi {
			interior = append(interior, sparseInterior3658{uint64(lo), uint64(hi), x.fill})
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
func actualSpans3658(t *testing.T, wire []byte, size int64) []testSparseSpan3658 {
	t.Helper()
	if len(wire) < 28 || binary.LittleEndian.Uint32(wire) != 0xed26ff3a {
		t.Fatal("actual source sparse header")
	}
	block := int64(binary.LittleEndian.Uint32(wire[12:]))
	count := int(binary.LittleEndian.Uint32(wire[20:]))
	at := int(binary.LittleEndian.Uint16(wire[8:]))
	ch := int(binary.LittleEndian.Uint16(wire[10:]))
	var spans []testSparseSpan3658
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
		v := testSparseSpan3658{start: pos, end: pos + n, kind: kind, physical: int64(at + ch)}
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
	return coalesceAndroidFill3658(spans)
}
func compareMixedExtents3658(t *testing.T, r *VolumeReader) {
	t.Helper()
	var old, new []VolumeExtent
	st := time.Now()
	e := r.stockExtents3658(func(x VolumeExtent) error { old = append(old, x); return nil })
	oldWall := time.Since(st)
	st = time.Now()
	g := r.Extents(func(x VolumeExtent) error { new = append(new, x); return nil })
	newWall := time.Since(st)
	if fmt.Sprint(e) != fmt.Sprint(g) || !reflect.DeepEqual(old, new) {
		t.Fatalf("stock/new exact extents mismatch %v %v / %v %v", old, new, e, g)
	}
	t.Logf("actual stock/new extent count %d time %s/%s error=%v", len(old), oldWall, newWall, e)
	if len(old) > 0 {
		stop := fmt.Errorf("consumer stops")
		a := r.stockExtents3658(func(VolumeExtent) error { return stop })
		b := r.Extents(func(VolumeExtent) error { return stop })
		if a != b || a != stop {
			t.Fatal("callback failure ownership", a, b)
		}
	}
}
func TestBacklogNativeMixedStateSummary3677(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/3654/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Path   string
		WireSHA      string `json:"wire_sha"`
		ExpectedSHA  string `json:"expected_full_sha"`
		ExternalFull bool   `json:"external_full"`
		Logical      int64
	}
	if e = json.Unmarshal(b, &rows); e != nil || len(rows) != 2 {
		t.Fatal(e)
	}
	for _, p := range rows {
		for _, bs := range []int{4096, 65536} {
			t.Run(fmt.Sprintf("%s-%d", p.Name, bs), func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				wire, e := os.ReadFile(p.Path)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(wire)) != p.WireSHA {
					t.Fatal("actual producer wire")
				}
				spans := actualSpans3658(t, wire, p.Logical)
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				w, e := s.volumeCreateWriter(p.Logical, VolumeGeometry{Block: bs})
				must(e)
				defer w.Close()
				func() { defer s.beginOp()(); _, _, _, e = stageSparseInteriors3658(w, spans); must(e) }()
				var expected []VolumeExtent
				for _, span := range spans {
					if span.kind == 0xcac3 || span.kind == 0xcac2 && span.fill == ([4]byte{}) {
						continue
					}
					lo, hi := span.start/int64(bs)*int64(bs), (span.end+int64(bs)-1)/int64(bs)*int64(bs)
					x := VolumeExtent{Off: lo, Len: hi - lo}
					if n := len(expected); n > 0 && expected[n-1].Off+expected[n-1].Len >= lo {
						expected[n-1].Len = max(expected[n-1].Off+expected[n-1].Len, hi) - expected[n-1].Off
					} else {
						expected = append(expected, x)
					}
					switch span.kind {
					case 0xcac1:
						_, e = w.WriteAt(wire[span.physical:span.physical+span.end-span.start], span.start)
						must(e)
					case 0xcac2:
						lo, hi := (span.start+int64(bs)-1)/int64(bs)*int64(bs), span.end/int64(bs)*int64(bs)
						var parts [][2]int64
						if lo >= hi {
							parts = append(parts, [2]int64{span.start, span.end})
						} else {
							parts = append(parts, [2]int64{span.start, lo}, [2]int64{hi, span.end})
						}
						for _, q := range parts {
							if q[0] < q[1] {
								buf := bytes.Repeat(span.fill[:], int((q[1]-q[0])/4))
								_, e = w.WriteAt(buf, q[0])
								must(e)
							}
						}
					}
				}
				if !p.ExternalFull {
					w.mu.Lock()
					e = w.flush()
					w.mu.Unlock()
					must(e)
					view := w.view
					view.runs = append(append([][]volRow(nil), view.runs...), w.pend)
					root := &VolumeRoot{Volume: w.vol, Gen: 1, Size: p.Logical, geo: view.geo, tree: view.tree.ref, Data: view.tree.data, Zero: view.tree.zero}
					r := &VolumeReader{s: s, root: root, view: view}
					st := time.Now()
					xs, ok := r.repeatedStateExtents()
					if !ok {
						base, reads, er := volStateSummary(r.root.geo, r.view.tree.ref, r.view.node, 1<<14, 4096)
						var data, zero uint64
						for _, q := range base {
							if q.kind == volData {
								data += q.hi - q.lo
							} else if q.kind == volZero {
								zero += q.hi - q.lo
							}
						}
						t.Fatalf("actual giant summary not selected: independent direct state rows=%d reads=%d err=%v observed=%d/%d declared=%d/%d", len(base), reads, er, data, zero, r.root.Data, r.root.Zero)
					}
					var got []VolumeExtent
					must(r.Extents(func(x VolumeExtent) error { got = append(got, x); return nil }))
					if !reflect.DeepEqual(got, expected) || len(xs) != len(expected) {
						t.Fatal("actual giant expected allocation extents", got, expected)
					}
					t.Logf("actual virtual4TiB uncommitted mixed exact extents %d elapsed=%s", len(got), time.Since(st))
					return
				}
				root, e := w.Commit()
				must(e)
				must(w.Close())
				r, e := s.VolumeOpenReader(root.Volume, root.Gen)
				must(e)
				defer r.Close()
				compareMixedExtents3658(t, r)
				var got []VolumeExtent
				must(r.Extents(func(x VolumeExtent) error { got = append(got, x); return nil }))
				if !reflect.DeepEqual(got, expected) {
					t.Fatal("actual complete physical allocation extents", got, expected)
				}
				h := sha256.New()
				_, e = io.Copy(h, io.NewSectionReader(r, 0, p.Logical))
				must(e)
				if fmt.Sprintf("%x", h.Sum(nil)) != p.ExpectedSHA {
					t.Fatal("actual full external source")
				}
				check, e := s.Verify(true)
				must(e)
				if !check.OK() {
					t.Fatal("native deep")
				}
				// Private exact map source with one missing later leaf: speculative path
				// falls back so the original callback/error sequence remains authoritative.
				nodes := map[volRef]*volNode{}
				var gather func(volRef)
				gather = func(ref volRef) {
					if ref.n == 0 || nodes[ref] != nil {
						return
					}
					n, e := r.view.node(ref)
					must(e)
					nodes[ref] = n
					for _, k := range n.kids {
						gather(k.ref)
					}
				}
				gather(r.view.tree.ref)
				if len(nodes) > 1 {
					var leaf volRef
					laterPattern := []byte{0x01, 0xef, 0xcd, 0xab}
					laterDigest := sha256.Sum256(bytes.Repeat(laterPattern, max(64<<10, bs)/4))
					for ref, n := range nodes {
						if n.leaf {
							for _, row := range n.rows {
								if row.sum == laterDigest {
									leaf = ref
									break
								}
							}
						}
						if leaf.n != 0 {
							break
						}
					}
					if leaf.n == 0 {
						t.Fatal("missing later pattern error control not exercised")
					}
					if leaf.n != 0 {
						delete(nodes, leaf)
						view := r.view
						view.maps = &volMaps{nodes: nodes}
						private := &VolumeReader{s: s, root: root, view: view}
						compareMixedExtents3658(t, private)
					}
				}
			})
		}
	}
}
func TestBacklogNativeMixedStateSparseFallback3677(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	w, e := s.volumeCreateWriter(4<<40, VolumeGeometry{Block: 65536})
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	spans := []testSparseSpan3658{{start: 0, end: 65536, kind: 0xcac2, fill: [4]byte{1, 2, 3, 4}}, {start: 3 << 40, end: (3 << 40) + 65536, kind: 0xcac2, fill: [4]byte{5, 6, 7, 8}}}
	func() { defer s.beginOp()(); _, _, _, e = stageSparseInteriors3658(w, spans) }()
	if e != nil {
		t.Fatal(e)
	}
	root, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	r, e := s.VolumeOpenReader(root.Volume, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	if _, ok := r.repeatedStateExtents(); ok {
		t.Fatal("large non-repeated sparse geometry admitted")
	}
	compareMixedExtents3658(t, r)
	var got []VolumeExtent
	if e = r.Extents(func(x VolumeExtent) error { got = append(got, x); return nil }); e != nil {
		t.Fatal(e)
	}
	want := []VolumeExtent{{Off: 0, Len: 65536}, {Off: 3 << 40, Len: 65536}}
	if !reflect.DeepEqual(got, want) {
		t.Fatal("large fallback exact", got)
	}
}
