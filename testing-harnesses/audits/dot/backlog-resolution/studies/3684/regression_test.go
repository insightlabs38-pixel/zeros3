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
)

type diffRange3659 struct{ lo, hi uint64 }

func appendDiff3659(out []diffRange3659, r diffRange3659) []diffRange3659 {
	if r.lo >= r.hi {
		return out
	}
	if n := len(out); n > 0 && out[n-1].hi == r.lo {
		out[n-1].hi = r.hi
		return out
	}
	return append(out, r)
}

type fill3659 struct {
	lo, hi  uint64
	pattern [4]byte
}
type source3659 struct {
	Name, Path string
	WireSHA    string `json:"wire_sha"`
	Logical    int64
}

func load3659(t *testing.T, path string) []source3659 {
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var out []source3659
	if e = json.Unmarshal(b, &out); e != nil || len(out) != 2 {
		t.Fatal(e)
	}
	return out
}
func fills3659(t *testing.T, s source3659, bs uint64) []fill3659 {
	raw, e := os.ReadFile(s.Path)
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != s.WireSHA {
		t.Fatal("actual producer", e)
	}
	count := int(binary.LittleEndian.Uint32(raw[20:]))
	blk := uint64(binary.LittleEndian.Uint32(raw[12:]))
	at := int(binary.LittleEndian.Uint16(raw[8:]))
	ch := int(binary.LittleEndian.Uint16(raw[10:]))
	var out []fill3659
	pos := uint64(0)
	for i := 0; i < count; i++ {
		if at+ch > len(raw) {
			t.Fatal("header")
		}
		kind := binary.LittleEndian.Uint16(raw[at:])
		n := uint64(binary.LittleEndian.Uint32(raw[at+4:])) * blk
		size := int(binary.LittleEndian.Uint32(raw[at+8:]))
		if size < ch || at+size > len(raw) {
			t.Fatal("extent")
		}
		if kind == 0xcac2 {
			if size != ch+4 {
				t.Fatal("fill")
			}
			pattern := [4]byte(raw[at+ch : at+ch+4])
			if pattern != ([4]byte{}) {
				if k := len(out); k > 0 && out[k-1].hi == pos && out[k-1].pattern == pattern {
					out[k-1].hi += n
				} else {
					out = append(out, fill3659{pos, pos + n, pattern})
				}
			}
		}
		pos += n
		at += size
	}
	if at != len(raw) || pos != uint64(s.Logical) || len(out) != 2 {
		t.Fatal("actual fill parse")
	}
	for i := range out {
		out[i].lo = (out[i].lo + bs - 1) / bs
		out[i].hi /= bs
	}
	return out
}
func map3659(t *testing.T, geo volGeo, levels int, fill []fill3659, store map[volRef][]byte) volRef {
	dataLen := max(uint64(64<<10), uint64(geo.block()))
	per := dataLen / uint64(geo.block())
	type key struct {
		level int
		p     [4]byte
	}
	memo := map[key]volChild{}
	var build func(int, uint64) volChild
	build = func(level int, base uint64) volChild {
		span := geo.span(level)
		end := base + span
		i := sort.Search(len(fill), func(i int) bool { return fill[i].hi > base })
		if i == len(fill) || fill[i].lo >= end {
			return volChild{}
		}
		f := fill[i]
		full := f.lo <= base && f.hi >= end
		k := key{level, f.pattern}
		if full {
			if v, ok := memo[k]; ok {
				return v
			}
		}
		n := &volNode{geo: geo, level: level, leaf: level == 0}
		var count uint64
		if level == 0 {
			for _, x := range fill[i:] {
				if x.lo >= end {
					break
				}
				lo, hi := max(x.lo, base), min(x.hi, end)
				sum := sha256.Sum256(bytes.Repeat(x.pattern[:], int(dataLen/4)))
				for pos := lo; pos < hi; {
					take := min(hi-pos, per)
					n.rows = volAppendRow(n.rows, volRow{start: pos - base, n: take, sum: sum, clen: uint32(dataLen), log: geo.blockLog, kind: volData})
					pos += take
					count += take
				}
			}
		} else {
			cs := geo.span(level - 1)
			for slot := 0; slot < geo.fan(); slot++ {
				c := build(level-1, base+uint64(slot)*cs)
				if c.ref.n > 0 {
					n.kids = append(n.kids, volKid{slot: slot, volChild: c})
					count += c.data
				}
			}
		}
		if count == 0 {
			return volChild{}
		}
		wire := n.encode()
		ref := volRef{sum: sha256.Sum256(wire), n: uint32(len(wire)), level: uint8(level)}
		if _, e := parseVolNode(wire, geo, level); e != nil {
			t.Fatal(e)
		}
		store[ref] = wire
		out := volChild{ref: ref, data: count}
		if full {
			memo[k] = out
		}
		return out
	}
	return build(levels, 0).ref
}
func diffPairs3659(geo volGeo, x, y volRef, level int, read func(volRef) (*volNode, error), capRanges int) ([]diffRange3659, int, error) {
	type key struct {
		x, y  volRef
		level int
	}
	memo := map[key][]diffRange3659{}
	stored, visits := 0, 0
	var walk func(volRef, volRef, int) ([]diffRange3659, error)
	walk = func(x, y volRef, l int) ([]diffRange3659, error) {
		if x == y {
			return nil, nil
		}
		k := key{x, y, l}
		if m, ok := memo[k]; ok {
			return m, nil
		}
		visits++
		if visits > 4096 {
			return nil, fmt.Errorf("paired budget")
		}
		var a, b *volNode
		var e error
		if x.n > 0 {
			a, e = read(x)
			if e != nil {
				return nil, e
			}
		}
		if y.n > 0 {
			b, e = read(y)
			if e != nil {
				return nil, e
			}
		}
		if a != nil && a.level != l || b != nil && b.level != l {
			return nil, fmt.Errorf("incompatible level")
		}
		var out []diffRange3659
		if (a == nil || a.leaf) && (b == nil || b.leaf) {
			var ra, rb []volRow
			if a != nil {
				ra = a.rows
			}
			if b != nil {
				rb = b.rows
			}
			volRowsDiffer(ra, rb, 0, geo.span(l), func(lo, hi uint64) { out = appendDiff3659(out, diffRange3659{lo, hi}) })
		} else {
			if l == 0 || a != nil && a.leaf || b != nil && b.leaf {
				return nil, fmt.Errorf("incompatible node shape")
			}
			span := geo.span(l - 1)
			for slot := 0; slot < geo.fan(); slot++ {
				var p, q volRef
				if a != nil {
					c, _ := a.kid(slot)
					p = c.ref
				}
				if b != nil {
					c, _ := b.kid(slot)
					q = c.ref
				}
				rs, e := walk(p, q, l-1)
				if e != nil {
					return nil, e
				}
				base := uint64(slot) * span
				for _, r := range rs {
					out = appendDiff3659(out, diffRange3659{base + r.lo, base + r.hi})
					if len(out) > capRanges {
						return nil, fmt.Errorf("paired output range budget")
					}
				}
			}
		}
		if cap(out) > capRanges-stored {
			return nil, fmt.Errorf("paired memo budget")
		}
		stored += cap(out)
		memo[k] = out
		return out, nil
	}
	out, e := walk(x, y, level)
	return out, visits, e
}
func TestActualRepeatedPairClosure3684(t *testing.T) {
	as := load3659(t, "/tmp/zs-resume/studies/3654/out/producer.json")
	bs := load3659(t, "/tmp/zs-resume/studies/3659/out/producer.json")
	for i, a := range as {
		b := bs[i]
		if a.Logical != b.Logical || a.WireSHA == b.WireSHA {
			t.Fatal("actual revision")
		}
		for _, size := range []int{4096, 65536, 262144} {
			t.Run(fmt.Sprintf("%s-%d", a.Name, size), func(t *testing.T) {
				geo, e := (VolumeGeometry{Block: size}).geo()
				if e != nil {
					t.Fatal(e)
				}
				af, bf := fills3659(t, a, uint64(size)), fills3659(t, b, uint64(size))
				if af[0] != bf[0] || af[1].lo != bf[1].lo || af[1].hi != bf[1].hi || af[1].pattern == bf[1].pattern {
					t.Fatal("actual intended single pattern change")
				}
				blocks := geo.blocks(a.Logical)
				level := 0
				for geo.span(level) < blocks {
					level++
				}
				store := map[volRef][]byte{}
				x, y := map3659(t, geo, level, af, store), map3659(t, geo, level, bf, store)
				read := func(ref volRef) (*volNode, error) {
					p, ok := store[ref]
					if !ok || sha256.Sum256(p) != ref.sum || len(p) != int(ref.n) {
						return nil, fmt.Errorf("map identity")
					}
					return parseVolNode(p, geo, int(ref.level))
				}

				closure, pairs, e := pairClosure3684(geo, y, x, read, true)
				if e != nil {
					t.Fatal(e)
				}
				allTarget, _, e := pairClosure3684(geo, y, volRef{}, read, true)
				if e != nil {
					t.Fatal(e)
				}
				allBase, _, e := pairClosure3684(geo, x, volRef{}, read, true)
				if e != nil {
					t.Fatal(e)
				}
				independent := map[[32]byte]closureRecord3684{}
				for id, r := range allTarget {
					if _, ok := allBase[id]; !ok {
						independent[id] = r
					}
				}
				if !reflect.DeepEqual(closure, independent) {
					t.Fatal("actual changed-pattern independent unique graph", len(closure), len(independent))
				}
				if a.Logical < 1<<30 {
					stock, occ, e := pairClosure3684(geo, y, x, read, false)
					if e != nil || !reflect.DeepEqual(closure, stock) || pairs > occ {
						t.Fatal("actual medium occurrence oracle", e, pairs, occ)
					}
					t.Logf("actual changed closure descriptors=%d pairs=%d occurrence pairs=%d", len(closure), pairs, occ)
				} else {
					var total uint64
					for _, r := range closure {
						total += uint64(r.n)
					}
					t.Logf("actual giant changed closure descriptors=%d pair visits=%d physical bytes=%d all target=%d", len(closure), pairs, total, len(allTarget))
				}
				zero, pairNum, e := pairClosure3684(geo, y, y, read, true)
				if e != nil || len(zero) != 0 || pairNum != 0 {
					t.Fatal("identical closure skip")
				}
				got, v, e := diffPairs3659(geo, x, y, level, read, 16384)
				if e != nil || !reflect.DeepEqual(got, []diffRange3659{{af[1].lo, af[1].hi}}) {
					t.Fatal("actual changed pattern exact range", got, e)
				}
				empty, n, e := diffPairs3659(geo, volRef{}, y, level, read, 16384)
				want := []diffRange3659{{bf[0].lo, bf[0].hi}, {bf[1].lo, bf[1].hi}}
				if e != nil || !reflect.DeepEqual(empty, want) {
					t.Fatal("empty physical baseline", empty, want, e)
				}
				same, sv, e := diffPairs3659(geo, x, x, level, read, 16384)
				if e != nil || len(same) != 0 || sv != 0 {
					t.Fatal("identical subtree")
				}
				if a.Logical < 1<<30 {
					var flat func(volRef, uint64) []volRow
					flat = func(ref volRef, base uint64) []volRow {
						if ref.n == 0 {
							return nil
						}
						n, e := read(ref)
						if e != nil {
							t.Fatal(e)
						}
						var out []volRow
						if n.leaf {
							for _, r := range n.rows {
								r.start += base
								out = volAppendRow(out, r)
							}
						} else {
							span := geo.span(n.level - 1)
							for _, k := range n.kids {
								for _, r := range flat(k.ref, base+uint64(k.slot)*span) {
									out = volAppendRow(out, r)
								}
							}
						}
						return out
					}
					var expected []diffRange3659
					volRowsDiffer(flat(x, 0), flat(y, 0), 0, blocks, func(lo, hi uint64) { expected = appendDiff3659(expected, diffRange3659{lo, hi}) })
					if !reflect.DeepEqual(got, expected) {
						t.Fatal("complete original row diff oracle", got, expected)
					}
				}
				t.Logf("actual logical=%d output block=%d existing unique maps=%d exact changed ranges=%v unique unequal pairs=%d empty baseline pairs=%d", a.Logical, size, len(store), got, v, n)
			})
		}
	}
}

type closureRecord3684 struct {
	n    uint32
	node bool
}

func pairClosure3684(geo volGeo, target, base volRef, read func(volRef) (*volNode, error), memo bool) (map[[32]byte]closureRecord3684, int, error) {
	type pair struct{ target, base volRef }
	seen := map[pair]bool{}
	out := map[[32]byte]closureRecord3684{}
	visits := 0
	add := func(id [32]byte, n uint32, node bool) error {
		r := closureRecord3684{n, node}
		if v, ok := out[id]; ok && v != r {
			return fmt.Errorf("descriptor contradiction")
		}
		out[id] = r
		return nil
	}
	var walk func(volRef, volRef) error
	walk = func(w, h volRef) error {
		if w.n == 0 || w == h {
			return nil
		}
		if h.n > 0 && w.level != h.level {
			return fmt.Errorf("incompatible levels")
		}
		k := pair{w, h}
		if memo && seen[k] {
			return nil
		}
		if memo {
			seen[k] = true
		}
		visits++
		n, e := read(w)
		if e != nil {
			return e
		}
		if n.base.n > 0 {
			return fmt.Errorf("unresolved patches")
		}
		var old *volNode
		if h.n > 0 {
			old, e = read(h)
			if e != nil {
				return e
			}
			if old.base.n != 0 || old.leaf != n.leaf {
				return fmt.Errorf("unresolved/incompatible base")
			}
		}
		if e = add(w.sum, w.n, true); e != nil {
			return e
		}
		if n.leaf {
			for _, r := range n.rows {
				if r.kind != volData {
					continue
				}
				var v volRow
				var ok bool
				if old != nil {
					v, ok = volFind(old.rows, r.start)
				}
				if !ok || v.kind != volData || v.sum != r.sum {
					if e = add(r.sum, r.clen, false); e != nil {
						return e
					}
				}
			}
			return nil
		}
		for _, kid := range n.kids {
			var p volRef
			if old != nil {
				v, ok := old.kid(kid.slot)
				if ok {
					p = v.ref
				}
			}
			if e = walk(kid.ref, p); e != nil {
				return e
			}
		}
		return nil
	}
	e := walk(target, base)
	return out, visits, e
}
