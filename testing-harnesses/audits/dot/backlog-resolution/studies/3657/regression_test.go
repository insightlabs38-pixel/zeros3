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

type fillSpan3657 struct {
	lo, hi  uint64
	pattern [4]byte
}

func TestActualMixedFillDAG3657(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/3654/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	var profiles []struct {
		Name, Path string
		WireSHA    string `json:"wire_sha"`
		Logical    int64
	}
	if e = json.Unmarshal(b, &profiles); e != nil || len(profiles) != 2 {
		t.Fatal(e)
	}
	for _, p := range profiles {
		t.Run(p.Name, func(t *testing.T) {
			raw, e := os.ReadFile(p.Path)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != p.WireSHA {
				t.Fatal("pinned actual producer", e)
			}
			if binary.LittleEndian.Uint32(raw) != 0xed26ff3a {
				t.Fatal("wire magic")
			}
			blk := uint64(binary.LittleEndian.Uint32(raw[12:]))
			count := int(binary.LittleEndian.Uint32(raw[20:]))
			pos := uint64(0)
			at := int(binary.LittleEndian.Uint16(raw[8:]))
			ch := int(binary.LittleEndian.Uint16(raw[10:]))
			var fills []fillSpan3657
			var rawExtents [][2]uint64
			var boundaries []uint64
			fillBytes := uint64(0)
			for i := 0; i < count; i++ {
				if at+ch > len(raw) {
					t.Fatal("wire chunk boundary")
				}
				kind := binary.LittleEndian.Uint16(raw[at:])
				n := uint64(binary.LittleEndian.Uint32(raw[at+4:])) * blk
				total := int(binary.LittleEndian.Uint32(raw[at+8:]))
				if total < ch || at+total > len(raw) {
					t.Fatal("wire chunk length")
				}
				if kind == 0xcac1 {
					if uint64(total-ch) != n {
						t.Fatal("RAW bytes")
					}
					rawExtents = append(rawExtents, [2]uint64{pos, pos + n})
				}
				if kind == 0xcac2 {
					if total != ch+4 {
						t.Fatal("fill data extent")
					}
					pattern := [4]byte(raw[at+ch : at+ch+4])
					if pattern != ([4]byte{}) {
						fillBytes += n
						last := len(fills) - 1
						if last >= 0 && fills[last].hi == pos && fills[last].pattern == pattern {
							fills[last].hi += n
						} else {
							fills = append(fills, fillSpan3657{pos, pos + n, pattern})
						}
					}
				}
				if i == 0 || i == count-1 || kind != 0xcac2 {
					boundaries = append(boundaries, pos, pos+n)
				}
				pos += n
				at += total
			}
			if pos != uint64(p.Logical) || at != len(raw) || len(fills) != 2 {
				t.Fatal("actual coalesced fill spans", len(fills), pos, at)
			}
			for _, x := range fills {
				boundaries = append(boundaries, x.lo, x.hi)
			}
			for _, bs := range []int{4096, 65536, 262144} {
				t.Run(fmt.Sprint(bs), func(t *testing.T) {
					geo, e := (VolumeGeometry{Block: bs}).geo()
					if e != nil {
						t.Fatal(e)
					}
					blocks := geo.blocks(p.Logical)
					var interior []fillSpan3657
					var mapped uint64
					for _, x := range fills {
						lo, hi := (x.lo+uint64(bs)-1)/uint64(bs), x.hi/uint64(bs)
						if lo < hi {
							mapped += hi - lo
							interior = append(interior, fillSpan3657{lo, hi, x.pattern})
						}
					}
					data := map[[32]byte][]byte{}
					nodes := map[volRef][]byte{}
					patterns := map[[4]byte][32]byte{}
					chunkLen := max(64<<10, bs)
					for _, x := range interior {
						if _, ok := patterns[x.pattern]; !ok {
							body := bytes.Repeat(x.pattern[:], chunkLen/4)
							sum := sha256.Sum256(body)
							patterns[x.pattern] = sum
							data[sum] = body
						}
					}
					per := uint64(chunkLen / bs)
					type fullkey struct {
						level   int
						pattern [4]byte
					}
					full := map[fullkey]volChild{}
					buildCalls := 0
					var build func(int, uint64) volChild
					build = func(level int, base uint64) volChild {
						buildCalls++
						span := geo.span(level)
						end := base + span
						first := sort.Search(len(interior), func(i int) bool { return interior[i].hi > base })
						if first == len(interior) || interior[first].lo >= end {
							return volChild{}
						}
						f := interior[first]
						covered := f.lo <= base && f.hi >= end
						fk := fullkey{level, f.pattern}
						if covered {
							if v, ok := full[fk]; ok {
								return v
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
								x := build(level-1, base+uint64(slot)*cs)
								if x.ref.n > 0 {
									node.kids = append(node.kids, volKid{slot: slot, volChild: x})
									n += x.data
								}
							}
						}
						if n == 0 {
							return volChild{}
						}
						wire := node.encode()
						ref := volRef{sum: sha256.Sum256(wire), n: uint32(len(wire)), level: uint8(level)}
						if _, e := parseVolNode(wire, geo, level); e != nil {
							t.Fatal(e)
						}
						nodes[ref] = wire
						result := volChild{ref: ref, data: n}
						if covered {
							if n != span {
								t.Fatal("full pattern count")
							}
							full[fk] = result
						}
						return result
					}
					level := 0
					for geo.span(level) < blocks {
						level++
					}
					root := build(level, 0)
					if root.data != mapped {
						t.Fatal("actual aligned fill mapped count", root.data, mapped)
					}
					lookup := func(block uint64) ([4]byte, bool) {
						ref := root.ref
						base := uint64(0)
						for ref.n > 0 {
							wire := nodes[ref]
							if sha256.Sum256(wire) != ref.sum {
								t.Fatal("native map physical digest")
							}
							n, e := parseVolNode(wire, geo, int(ref.level))
							if e != nil {
								t.Fatal(e)
							}
							if n.leaf {
								r, ok := volFind(n.rows, block-base)
								if !ok {
									return [4]byte{}, false
								}
								if r.kind != volData {
									t.Fatal("native staged kind")
								}
								chunk := data[r.sum]
								if sha256.Sum256(chunk) != r.sum {
									t.Fatal("data digest")
								}
								return [4]byte(chunk), true
							}
							cs := geo.span(n.level - 1)
							slot := (block - base) / cs
							c, ok := n.kid(int(slot))
							if !ok {
								return [4]byte{}, false
							}
							ref = c.ref
							base += slot * cs
						}
						return [4]byte{}, false
					}
					for _, boundary := range boundaries {
						center := boundary / uint64(bs)
						for d := -3; d <= 3; d++ {
							if int64(center)+int64(d) < 0 {
								continue
							}
							b := uint64(int64(center) + int64(d))
							if b >= blocks {
								continue
							}
							var want [4]byte
							found := false
							for _, x := range interior {
								if x.lo <= b && b < x.hi {
									want = x.pattern
									found = true
									break
								}
							}
							got, ok := lookup(b)
							if ok != found || got != want {
								t.Fatal("boundary mismatch", boundary, b, got, want, ok, found)
							}
						}
					}
					for _, x := range interior {
						b := (x.lo + x.hi) / 2
						if got, ok := lookup(b); !ok || got != x.pattern {
							t.Fatal("interior")
						}
					}
					var mapBytes, dataBytes int
					for _, v := range nodes {
						mapBytes += len(v)
					}
					for _, v := range data {
						dataBytes += len(v)
					}
					read := func(ref volRef) (*volNode, error) {
						body, ok := nodes[ref]
						if !ok || uint32(len(body)) != ref.n || sha256.Sum256(body) != ref.sum {
							return nil, fmt.Errorf("physical map identity")
						}
						return parseVolNode(body, geo, int(ref.level))
					}
					state, reads, e := summary3657(geo, root.ref, read, 16384, 4096)
					if e != nil || reads != len(nodes) {
						t.Fatal("actual unique summary", reads, len(nodes), e)
					}
					var expected []stateExtent3657
					for _, x := range interior {
						expected, _ = appendState3657(expected, stateExtent3657{x.lo, x.hi, volData}, 1<<20)
					}
					if !reflect.DeepEqual(state, expected) {
						t.Fatal("actual mixed allocation intervals", state, expected)
					}
					if _, _, e = summary3657(geo, root.ref, read, 16384, 1); e == nil {
						t.Fatal("bounded summary did not fallback")
					}
					for ref, body := range nodes {
						if ref.level == 0 {
							delete(nodes, ref)
							if _, _, e = summary3657(geo, root.ref, read, 16384, 4096); e == nil {
								t.Fatal("missing actual leaf hidden")
							}
							nodes[ref] = body
							break
						}
					}
					// Sample actual boundary partial/RAW allocations and explicit zero/discard updates.
					var edits []stateExtent3657
					for _, x := range fills {
						lo, hi := x.lo/uint64(bs), (x.hi+uint64(bs)-1)/uint64(bs)
						if lo*uint64(bs) != x.lo {
							edits = append(edits, stateExtent3657{lo, lo + 1, volData})
						}
						if hi*uint64(bs) != x.hi {
							edits = append(edits, stateExtent3657{hi - 1, hi, volData})
						}
					}
					for _, x := range rawExtents {
						edits = append(edits, stateExtent3657{x[0] / uint64(bs), (x[1] + uint64(bs) - 1) / uint64(bs), volData})
					}
					edits = append(edits, stateExtent3657{blocks / 2, blocks/2 + 1, volZero}, stateExtent3657{blocks / 3, blocks/3 + 1, volHole})
					merged := overlayState3657(state, edits)
					oracle := func(b uint64) uint8 {
						kind := uint8(volHole)
						for _, x := range interior {
							if x.lo <= b && b < x.hi {
								kind = volData
								break
							}
						}
						for _, x := range edits {
							if x.lo <= b && b < x.hi {
								kind = x.kind
								break
							}
						}
						return kind
					}
					gotAt := func(b uint64) uint8 {
						for _, x := range merged {
							if x.lo <= b && b < x.hi {
								return x.kind
							}
						}
						return volHole
					}
					if blocks <= 32768 {
						for b := uint64(0); b < blocks; b++ {
							if gotAt(b) != oracle(b) {
								t.Fatal("actual complete medium state", b)
							}
						}
					} else {
						for _, xs := range [][]stateExtent3657{state, edits, merged} {
							for _, x := range xs {
								for _, at := range []uint64{x.lo, x.hi - 1, min(blocks-1, x.hi), max(1, x.lo) - 1} {
									if at < blocks && gotAt(at) != oracle(at) {
										t.Fatal("giant actual boundary state", at)
									}
								}
							}
						}
					}
					t.Logf("actual mixed allocation state unique verified nodes=%d base runs=%d merged overlay runs=%d", reads, len(state), len(merged))

					t.Logf("actual producer records=%d coalesced fills=%d output block=%d logical=%d fill bytes=%d aligned mapped=%d delegated unaligned=%d physical distinct nodes=%d map bytes=%d pattern bytes=%d bounded calls=%d", count, len(fills), bs, p.Logical, fillBytes, mapped*uint64(bs), fillBytes-mapped*uint64(bs), len(nodes), mapBytes, dataBytes, buildCalls)
				})
			}
		})
	}
}

type stateExtent3657 struct {
	lo, hi uint64
	kind   uint8
}

func appendState3657(out []stateExtent3657, x stateExtent3657, limit int) ([]stateExtent3657, error) {
	if x.lo >= x.hi || x.kind == volHole {
		return out, nil
	}
	if n := len(out); n > 0 && out[n-1].hi == x.lo && out[n-1].kind == x.kind {
		out[n-1].hi = x.hi
		return out, nil
	}
	if len(out) >= limit {
		return nil, fmt.Errorf("summary scratch budget")
	}
	return append(out, x), nil
}
func summary3657(geo volGeo, root volRef, read func(volRef) (*volNode, error), limit, refsCap int) ([]stateExtent3657, int, error) {
	memo := map[volRef][]stateExtent3657{}
	reads, retained := 0, 0
	var walk func(volRef) ([]stateExtent3657, error)
	walk = func(ref volRef) ([]stateExtent3657, error) {
		if ref.n == 0 {
			return nil, nil
		}
		if x, ok := memo[ref]; ok {
			return x, nil
		}
		if reads >= refsCap {
			return nil, fmt.Errorf("summary ref budget")
		}
		reads++
		n, e := read(ref)
		if e != nil {
			return nil, e
		}
		if n.geo != geo || n.level != int(ref.level) {
			return nil, fmt.Errorf("summary geometry")
		}
		var out []stateExtent3657
		if n.leaf {
			for _, r := range n.rows {
				out, e = appendState3657(out, stateExtent3657{r.start, r.end(), r.kind}, limit)
				if e != nil {
					return nil, e
				}
			}
		} else {
			span := geo.span(n.level - 1)
			for _, k := range n.kids {
				xs, e := walk(k.ref)
				if e != nil {
					return nil, e
				}
				var d, z uint64
				for _, x := range xs {
					if x.kind == volData {
						d += x.hi - x.lo
					} else if x.kind == volZero {
						z += x.hi - x.lo
					}
					if x.hi > span {
						return nil, fmt.Errorf("summary child coverage")
					}
					base := uint64(k.slot) * span
					out, e = appendState3657(out, stateExtent3657{x.lo + base, x.hi + base, x.kind}, limit)
					if e != nil {
						return nil, e
					}
				}
				if d != k.data || z != k.zero {
					return nil, fmt.Errorf("summary child counts")
				}
			}
		}
		if len(out) > limit-retained {
			return nil, fmt.Errorf("summary retained cap")
		}
		retained += len(out)
		memo[ref] = out
		return out, nil
	}
	out, e := walk(root)
	return out, reads, e
}

// Independent state overwrite reference. Boundaries are collected from actual
// aligned allocation and explicit ordered overlay edits; no data offsets fabricated.
func overlayState3657(base, changes []stateExtent3657) []stateExtent3657 {
	var cuts []uint64
	for _, xs := range [][]stateExtent3657{base, changes} {
		for _, x := range xs {
			cuts = append(cuts, x.lo, x.hi)
		}
	}
	sort.Slice(cuts, func(i, j int) bool { return cuts[i] < cuts[j] })
	var out []stateExtent3657
	for i := 0; i+1 < len(cuts); i++ {
		lo, hi := cuts[i], cuts[i+1]
		if lo == hi {
			continue
		}
		kind := uint8(volHole)
		for _, x := range base {
			if x.lo <= lo && lo < x.hi {
				kind = x.kind
				break
			}
		}
		for _, x := range changes {
			if x.lo <= lo && lo < x.hi {
				kind = x.kind
				break
			}
		}
		out, _ = appendState3657(out, stateExtent3657{lo, hi, kind}, 1<<20)
	}
	return out
}
