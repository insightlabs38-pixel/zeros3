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

type fillSpan3655 struct {
	lo, hi  uint64
	pattern [4]byte
}

func TestActualMixedFillDAG3655(t *testing.T) {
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
			var fills []fillSpan3655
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
							fills = append(fills, fillSpan3655{pos, pos + n, pattern})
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
					var interior []fillSpan3655
					var mapped uint64
					for _, x := range fills {
						lo, hi := (x.lo+uint64(bs)-1)/uint64(bs), x.hi/uint64(bs)
						if lo < hi {
							mapped += hi - lo
							interior = append(interior, fillSpan3655{lo, hi, x.pattern})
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
					t.Logf("actual producer records=%d coalesced fills=%d output block=%d logical=%d fill bytes=%d aligned mapped=%d delegated unaligned=%d physical distinct nodes=%d map bytes=%d pattern bytes=%d bounded calls=%d", count, len(fills), bs, p.Logical, fillBytes, mapped*uint64(bs), fillBytes-mapped*uint64(bs), len(nodes), mapBytes, dataBytes, buildCalls)
				})
			}
		})
	}
}
