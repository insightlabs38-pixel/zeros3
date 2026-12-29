package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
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

type periodRun3679 struct {
	lo, hi, phase uint64
	sum           [32]byte
	clen          uint32
	kind          uint8
}

func periodSummaryNative3734(geo volGeo, root volRef, wantData, wantZero uint64, read func(volRef) (*volNode, error), nodeBudget, rowBudget int) ([]periodRun3679, int, error) {
	type cached struct {
		runs       []periodRun3679
		data, zero uint64
	}
	memo := map[volRef]cached{}
	reads, total := 0, 0
	add := func(out []periodRun3679, x periodRun3679) ([]periodRun3679, error) {
		if x.lo >= x.hi {
			return out, fmt.Errorf("empty extent")
		}
		if len(out) > 0 {
			last := &out[len(out)-1]
			if x.lo < last.hi {
				return nil, fmt.Errorf("overlap")
			}
			if x.lo == last.hi && x.kind == last.kind && (x.kind != volData || x.sum == last.sum && x.clen == last.clen && (last.phase+last.hi-last.lo)%uint64(last.clen) == x.phase) {
				last.hi = x.hi
				return out, nil
			}
		}
		if len(out) >= rowBudget {
			return nil, fmt.Errorf("row budget")
		}
		return append(out, x), nil
	}
	var walk func(volRef) (cached, error)
	walk = func(ref volRef) (cached, error) {
		if ref.n == 0 {
			return cached{}, nil
		}
		if c, ok := memo[ref]; ok {
			return c, nil
		}
		if reads >= nodeBudget {
			return cached{}, fmt.Errorf("node budget")
		}
		reads++
		n, e := read(ref)
		if e != nil {
			return cached{}, e
		}
		if n.base.n != 0 || n.geo != geo || n.level != int(ref.level) {
			return cached{}, fmt.Errorf("unresolved or incompatible map node")
		}

		var out cached
		if n.leaf {
			for _, r := range n.rows {
				lo, hi := r.start*uint64(geo.block()), r.end()*uint64(geo.block())
				if r.kind == volData {
					out.data += r.n
					k := uint64(r.bytes())
					if k > 0 {
						out.runs, e = add(out.runs, periodRun3679{lo: lo, hi: lo + k, phase: uint64(r.off), sum: r.sum, clen: r.clen, kind: volData})
						if e != nil {
							return cached{}, e
						}
					}
					if lo+k < hi {
						out.runs, e = add(out.runs, periodRun3679{lo: lo + k, hi: hi, kind: volZero})
						if e != nil {
							return cached{}, e
						}
					}
				} else if r.kind == volZero {
					out.zero += r.n
					out.runs, e = add(out.runs, periodRun3679{lo: lo, hi: hi, kind: volZero})
					if e != nil {
						return cached{}, e
					}
				}
			}
		} else {
			span := geo.span(n.level-1) * uint64(geo.block())
			for _, kid := range n.kids {
				c, e := walk(kid.ref)
				if e != nil {
					return cached{}, e
				}
				if c.data != kid.data || c.zero != kid.zero {
					return cached{}, fmt.Errorf("child counts")
				}
				out.data += c.data
				out.zero += c.zero
				off := uint64(kid.slot) * span
				for _, r := range c.runs {
					r.lo += off
					r.hi += off
					out.runs, e = add(out.runs, r)
					if e != nil {
						return cached{}, e
					}
				}
			}
		}
		if len(out.runs) > rowBudget-total {
			return cached{}, fmt.Errorf("summary total rows")
		}
		total += len(out.runs)
		memo[ref] = out
		return out, nil
	}
	out, e := walk(root)
	if e == nil && (out.data != wantData || out.zero != wantZero) {
		return nil, reads, fmt.Errorf("native root counts")
	}
	return out.runs, reads, e
}
func mergePeriodOverlay3681(base []periodRun3679, overlay []volRow, geo volGeo, limit int) ([]periodRun3679, error) {
	var out []periodRun3679
	add := func(x periodRun3679) error {
		if x.lo >= x.hi {
			return nil
		}
		if len(out) > 0 {
			p := &out[len(out)-1]
			if x.lo < p.hi {
				return fmt.Errorf("period overlap")
			}
			if x.lo == p.hi && p.kind == x.kind && (x.kind != volData || p.sum == x.sum && p.clen == x.clen && (p.phase+p.hi-p.lo)%uint64(p.clen) == x.phase) {
				p.hi = x.hi
				return nil
			}
		}
		if len(out) >= limit {
			return fmt.Errorf("period row limit")
		}
		out = append(out, x)
		return nil
	}
	clip := func(x periodRun3679, lo, hi uint64) periodRun3679 {
		if x.kind == volData {
			x.phase = (x.phase + lo - x.lo) % uint64(x.clen)
		}
		x.lo, x.hi = lo, hi
		return x
	}
	i := 0
	var cur periodRun3679
	has := false
	next := func() {
		if i < len(base) {
			cur = base[i]
			i++
			has = true
		} else {
			has = false
		}
	}
	next()
	bs := uint64(geo.block())
	var previous uint64
	for j, r := range overlay {
		lo, hi := r.start*bs, r.end()*bs
		if lo >= hi || j > 0 && lo < previous {
			return nil, fmt.Errorf("overlay order")
		}
		previous = hi
		for has && cur.hi <= lo {
			if e := add(cur); e != nil {
				return nil, e
			}
			next()
		}
		if has && cur.lo < lo {
			if e := add(clip(cur, cur.lo, lo)); e != nil {
				return nil, e
			}
			cur = clip(cur, lo, cur.hi)
		}
		for has && cur.hi <= hi {
			next()
		}
		if has && cur.lo < hi {
			cur = clip(cur, hi, cur.hi)
		}
		if r.kind == volData {
			k := uint64(r.bytes())
			if k > 0 {
				if e := add(periodRun3679{lo: lo, hi: lo + k, phase: uint64(r.off), sum: r.sum, clen: r.clen, kind: volData}); e != nil {
					return nil, e
				}
			}
			if lo+k < hi {
				if e := add(periodRun3679{lo: lo + k, hi: hi, kind: volZero}); e != nil {
					return nil, e
				}
			}
		} else if r.kind == volZero {
			if e := add(periodRun3679{lo: lo, hi: hi, kind: volZero}); e != nil {
				return nil, e
			}
		} else if r.kind != volHole {
			return nil, fmt.Errorf("unknown overlay")
		}
	}
	for has {
		if e := add(cur); e != nil {
			return nil, e
		}
		next()
	}
	return out, nil
}

func TestBacklogNativePeriodicArchiveSummary3734(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/3654/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	var files []pairSource3660
	if e = json.Unmarshal(b, &files); e != nil || len(files) != 2 {
		t.Fatal(e)
	}
	for _, p := range files {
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
					t.Fatal("source SHA")
				}
				spans := actualSpans3660(t, wire, p.Logical)
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				w, e := s.volumeCreateWriter(p.Logical, VolumeGeometry{Block: bs})
				must(e)
				defer w.Close()
				func() { defer s.beginOp()(); _, _, _, e = stageSparseInteriors3660(w, spans); must(e) }()
				var r *VolumeReader
				if p.ExternalFull {
					root, e := w.Commit()
					must(e)
					must(w.Close())
					r, e = s.VolumeOpenReader(root.Volume, root.Gen)
					must(e)
					defer r.Close()
				} else {
					root := &VolumeRoot{Volume: w.vol, Gen: 1, Size: p.Logical, Created: time.Now().UTC(), geo: w.view.geo, tree: w.view.tree.ref, Data: w.view.tree.data, Zero: w.view.tree.zero}
					root.seal()
					r = &VolumeReader{s: s, root: root, view: w.view}
				}
				check := func(r *VolumeReader, genuineOverlay bool) {
					geo := r.root.geo
					runs, visits, e := periodSummaryNative3734(geo, r.view.tree.ref, r.view.tree.data, r.view.tree.zero, r.view.node, 4096, 1<<14)
					must(e)
					if genuineOverlay && len(r.view.runs) == 0 {
						t.Fatal("missing actual committed overlays")
					}
					for _, over := range r.view.runs {
						runs, e = mergePeriodOverlay3681(runs, over, geo, 1<<14)
						must(e)
					}
					bounds := uint64(r.root.Size)
					var rows []periodRun3679
					for _, x := range runs {
						if x.lo >= bounds {
							break
						}
						x.hi = min(x.hi, bounds)
						rows = append(rows, x)
					}
					verify := func(off uint64, stock []volRow) {
						block := off / uint64(bs)
						st, ok := volFind(stock, block)
						at := sort.Search(len(rows), func(i int) bool { return rows[i].hi > off })
						found := at < len(rows) && rows[at].lo <= off
						if !ok || st.kind == volHole {
							if found {
								t.Fatal("unexpected map extent", off)
							}
							return
						}
						if !found {
							t.Fatal("missing map extent", off)
						}
						q := rows[at]
						rel := off - st.start*uint64(bs)
						if st.kind == volZero || rel >= uint64(st.bytes()) {
							if q.kind != volZero {
								t.Fatal("zero/padding", off, q, st)
							}
							return
						}
						if q.kind != volData || q.sum != st.sum || q.clen != st.clen || (q.phase+off-q.lo)%uint64(q.clen) != uint64(st.off)+rel {
							t.Fatal("native exact record phase", off, q, st)
						}
					}
					if p.ExternalFull {
						blocks := geo.blocks(r.root.Size)
						for at := uint64(0); at < blocks; {
							end := min(at+4096, blocks)
							stock, e := r.view.rows(at, end)
							must(e)
							for i := at; i < end; i++ {
								off := i * uint64(bs)
								verify(off, stock)
								verify(min(off+uint64(bs)-1, bounds-1), stock)
							}
							at = end
						}
					} else {
						points := []int64{0, 1, p.Logical - 1, p.Logical / 2, p.Logical / 4}
						for _, span := range spans {
							for _, x := range []int64{span.start - 1, span.start, span.start + int64(bs), span.end - 1, span.end} {
								if x >= 0 && x < p.Logical {
									points = append(points, x)
								}
							}
						}
						for _, x := range points {
							block := uint64(x) / uint64(bs)
							stock, e := r.view.rows(block, block+1)
							must(e)
							verify(uint64(x), stock)
						}
					}
					t.Logf("actual native logical=%d block=%d overlay=%d distinct maps=%d exact periodic rows=%d", r.root.Size, bs, len(r.view.runs), visits, len(rows))
				}
				check(r, false)
				if p.ExternalFull {
					root := r.root
					must(r.Close())
					edit, e := s.VolumeOpenWriter(root.Volume, root.Gen)
					must(e)
					// Real ordinary writer creates overlay rows for new data, allocated zero and a hole.
					data := bytes.Repeat([]byte{0x3b, 0x7a}, bs/2)
					_, e = edit.WriteAt(data, 12*int64(bs))
					must(e)
					must(edit.WriteZeroes(16*int64(bs), int64(bs)))
					must(edit.Discard(20*int64(bs), int64(bs)))
					next, e := edit.Commit()
					must(e)
					must(edit.Close())
					rr, e := s.VolumeOpenReader(next.Volume, next.Gen)
					must(e)
					check(rr, true)
					must(rr.Close())
					v, e := s.Verify(true)
					must(e)
					if !v.OK() {
						t.Fatal(v.Issues)
					}
				}
			})
		}
	}
}
