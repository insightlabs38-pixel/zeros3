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
)

type fill3662 struct {
	lo, hi  uint64
	pattern [4]byte
}
type source3662 struct {
	Name, Path string
	WireSHA    string `json:"wire_sha"`
	Logical    int64
}

func load3662(t *testing.T, path string) []source3662 {
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var out []source3662
	if e = json.Unmarshal(b, &out); e != nil || len(out) != 2 {
		t.Fatal(e)
	}
	return out
}
func fills3662(t *testing.T, s source3662, bs uint64) []fill3662 {
	raw, e := os.ReadFile(s.Path)
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != s.WireSHA {
		t.Fatal("actual producer", e)
	}
	count := int(binary.LittleEndian.Uint32(raw[20:]))
	blk := uint64(binary.LittleEndian.Uint32(raw[12:]))
	at := int(binary.LittleEndian.Uint16(raw[8:]))
	ch := int(binary.LittleEndian.Uint16(raw[10:]))
	var out []fill3662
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
					out = append(out, fill3662{pos, pos + n, pattern})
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
func map3662(t *testing.T, geo volGeo, levels int, fill []fill3662, store map[volRef][]byte) volRef {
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

type graft3662 struct {
	at         uint64
	ref        volRef
	data, zero uint64
}
type cloneRange3662 struct{ from, to, n uint64 }

func planGraft3662(geo volGeo, root volRef, from, to, n uint64, read func(volRef) (*volNode, error), capPlan int) ([]graft3662, []cloneRange3662, error) {
	if n == 0 {
		return nil, nil, nil
	}
	leafSpan := geo.span(0)
	if from%leafSpan != to%leafSpan {
		return nil, []cloneRange3662{{from, to, n}}, nil
	}
	var grafts []graft3662
	var fallback []cloneRange3662
	end := from + n
	visits := 0
	var walk func(volRef, uint64) error
	walk = func(ref volRef, base uint64) error {
		if ref.n == 0 {
			return nil
		}
		span := geo.span(int(ref.level))
		lo, hi := max(base, from), min(base+span, end)
		if lo >= hi {
			return nil
		}
		visits++
		if visits > capPlan {
			return fmt.Errorf("graft plan cap")
		}
		dst := to + lo - from
		node, e := read(ref)
		if e != nil {
			return e
		}
		if lo == base && hi == base+span && dst%span == 0 {
			d, z := node.counts()
			grafts = append(grafts, graft3662{dst, ref, d, z})
			return nil
		}
		if node.leaf {
			fallback = append(fallback, cloneRange3662{lo, dst, hi - lo})
			return nil
		}
		cs := geo.span(node.level - 1)
		for _, k := range node.kids {
			if e = walk(k.ref, base+uint64(k.slot)*cs); e != nil {
				return e
			}
		}
		return nil
	}
	if e := walk(root, 0); e != nil {
		return nil, nil, e
	}
	return grafts, fallback, nil
}
func buildGrafted3662(t *testing.T, geo volGeo, blocks uint64, grafts []graft3662, store map[volRef][]byte) (volRef, int) {
	sort.Slice(grafts, func(i, j int) bool { return grafts[i].at < grafts[j].at })
	for i := 1; i < len(grafts); i++ {
		if grafts[i].at < grafts[i-1].at+geo.span(int(grafts[i-1].ref.level)) {
			t.Fatal("overlapping graft")
		}
	}
	newNodes := 0
	var build func(int, uint64) volChild
	build = func(level int, base uint64) volChild {
		span := geo.span(level)
		end := base + span
		i := sort.Search(len(grafts), func(i int) bool { return grafts[i].at+geo.span(int(grafts[i].ref.level)) > base })
		if i == len(grafts) || grafts[i].at >= end {
			return volChild{}
		}
		g := grafts[i]
		if g.at == base && int(g.ref.level) == level {
			return volChild{g.ref, g.data, g.zero}
		}
		if level == 0 {
			t.Fatal("unaligned graft leaf")
		}
		n := &volNode{geo: geo, level: level}
		cs := geo.span(level - 1)
		var d, z uint64
		for j := 0; j < geo.fan(); j++ {
			c := build(level-1, base+uint64(j)*cs)
			if c.ref.n > 0 {
				n.kids = append(n.kids, volKid{j, c})
				d += c.data
				z += c.zero
			}
		}
		if len(n.kids) == 0 {
			return volChild{}
		}
		b := n.encode()
		ref := volRef{sum: sha256.Sum256(b), n: uint32(len(b)), level: uint8(level)}
		if _, e := parseVolNode(b, geo, level); e != nil {
			t.Fatal(e)
		}
		if _, ok := store[ref]; !ok {
			newNodes++
			store[ref] = b
		}
		return volChild{ref, d, z}
	}
	level := 0
	for geo.span(level) < blocks {
		level++
	}
	return build(level, 0).ref, newNodes
}
func TestActualRelativeGraft3662(t *testing.T) {
	for _, p := range load3662(t, "/tmp/zs-resume/studies/3654/out/producer.json") {
		for _, bs := range []int{4096, 65536} {
			t.Run(fmt.Sprintf("%s-%d", p.Name, bs), func(t *testing.T) {
				geo, e := (VolumeGeometry{Block: bs}).geo()
				if e != nil {
					t.Fatal(e)
				}
				fills := fills3662(t, p, uint64(bs))
				blocks := geo.blocks(p.Logical)
				levels := 0
				for geo.span(levels) < blocks {
					levels++
				}
				store := map[volRef][]byte{}
				src := map3662(t, geo, levels, fills, store)
				read := func(ref volRef) (*volNode, error) {
					b, ok := store[ref]
					if !ok || sha256.Sum256(b) != ref.sum || len(b) != int(ref.n) {
						return nil, fmt.Errorf("source node")
					}
					return parseVolNode(b, geo, int(ref.level))
				}
				cases := []cloneRange3662{{0, geo.span(max(0, levels-1)), blocks}, {3, geo.span(max(0, levels-1)) + 3, blocks - 7}, {0, 1, blocks}}
				for _, c := range cases {
					gs, fs, e := planGraft3662(geo, src, c.from, c.to, c.n, read, 8192)
					if e != nil {
						t.Fatal(e)
					}
					if c.from%geo.span(0) != c.to%geo.span(0) && (len(gs) != 0 || len(fs) != 1 || fs[0] != c) {
						t.Fatal("unaligned fast fallback")
					}
					dst, newNodes := buildGrafted3662(t, geo, c.to+c.n+17, gs, store)
					lookup := func(ref volRef, block uint64) (volRow, bool) {
						base := uint64(0)
						for ref.n > 0 {
							n, e := read(ref)
							if e != nil {
								t.Fatal(e)
							}
							if block < base || block >= base+geo.span(n.level) {
								return volRow{}, false
							}
							if n.leaf {
								r, ok := volFind(n.rows, block-base)
								if ok {
									r = r.part(block-base, block-base+1)
									r.start = block
								}
								return r, ok
							}
							span := geo.span(n.level - 1)
							slot := (block - base) / span
							x, _ := n.kid(int(slot))
							ref = x.ref
							base += slot * span
						}
						return volRow{}, false
					}
					var mapped, delegated uint64
					refs := map[volRef]bool{}
					for _, g := range gs {
						refs[g.ref] = true
						mapped += geo.span(int(g.ref.level))
					}
					for _, f := range fs {
						delegated += f.n
					}
					verify := func(srcPos uint64) {
						if srcPos < c.from || srcPos >= c.from+c.n {
							return
						}
						dstPos := c.to + srcPos - c.from
						source, has := lookup(src, srcPos)
						got, ok := lookup(dst, dstPos)
						grafted := false
						for _, g := range gs {
							if g.at <= dstPos && dstPos < g.at+geo.span(int(g.ref.level)) {
								grafted = true
								break
							}
						}
						if grafted {
							if has != ok || has && (source.kind != got.kind || source.sum != got.sum || source.off != got.off || source.clen != got.clen) {
								t.Fatal("relative graft mapping differs", srcPos, dstPos)
							}
						} else {
							if ok {
								t.Fatal("outside graft unexpected allocation")
							}
							if has {
								delegated := false
								for _, f := range fs {
									if f.from <= srcPos && srcPos < f.from+f.n {
										delegated = true
										break
									}
								}
								if !delegated {
									t.Fatal("allocated source lost from graft/fallback plan", srcPos)
								}
							}
						}
					}
					if blocks <= 32768 {
						for i := c.from; i < c.from+c.n; i++ {
							verify(i)
						}
					} else {
						for _, f := range fills {
							for _, b := range []uint64{f.lo, max(1, f.lo) - 1, f.lo + 1, f.hi - 1, f.hi, (f.lo + f.hi) / 2} {
								verify(b)
							}
						}
						for _, g := range gs {
							p := c.from + g.at - c.to
							verify(p)
							verify(p + geo.span(int(g.ref.level)) - 1)
						}
						for _, f := range fs {
							verify(f.from)
							verify(f.from + f.n - 1)
						}
					}
					if c.to != 1 && len(gs) == 0 {
						t.Fatal("aligned actual graft absent")
					}
					t.Logf("actual logical=%d block=%d from=%d dest=%d range=%d graft blocks=%d refs=%d unique refs=%d new parent nodes=%d delegated blocks=%d", p.Logical, bs, c.from, c.to, c.n, mapped, len(gs), len(refs), newNodes, delegated)
				}
			})
		}
	}
}
