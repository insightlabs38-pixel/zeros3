package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"reflect"
	"runtime"
	"sort"
	"testing"
	"time"
)

type fillSpan3657 struct {
	lo, hi  uint64
	pattern [4]byte
}

func TestActualMixedPeriodicOverlay3681(t *testing.T) {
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
			wireRaw := map[uint64][]byte{}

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
					wireRaw[pos] = bytes.Clone(raw[at+ch : at+total])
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
					periods, reads, e := periodSummary3679(geo, root.ref, nodes, 4096, 1<<14)
					if e != nil || reads != len(nodes) {
						t.Fatal("actual distinct period summary", reads, len(nodes), e)
					}
					if _, _, e = periodSummary3679(geo, root.ref, nodes, reads-1, 1<<14); e == nil {
						t.Fatal("distinct-node budget not enforced")
					}
					if _, _, e = periodSummary3679(geo, root.ref, nodes, 4096, 1); e == nil {
						t.Fatal("retained row budget not enforced")
					}
					missing := map[volRef][]byte{}
					for ref, raw := range nodes {
						if ref != root.ref {
							missing[ref] = raw
						}
					}
					if _, _, e = periodSummary3679(geo, root.ref, missing, 4096, 1<<14); e == nil {
						t.Fatal("missing verified root accepted")
					}

					var summaryBytes uint64
					for _, q := range periods {
						summaryBytes += q.hi - q.lo
						if q.kind != volData {
							t.Fatal("actual aligned fill unexpected nondata")
						}
					}
					if summaryBytes != mapped*uint64(bs) {
						t.Fatal("period coverage", summaryBytes, mapped)
					}
					check := func(b uint64) {
						if b >= blocks {
							return
						}
						ref, base := root.ref, uint64(0)
						var row volRow
						var found bool
						for ref.n > 0 {
							n, e := parseVolNode(nodes[ref], geo, int(ref.level))
							if e != nil {
								t.Fatal(e)
							}
							if n.leaf {
								row, found = volFind(n.rows, b-base)
								break
							}
							cs := geo.span(n.level - 1)
							slot := (b - base) / cs
							c, ok := n.kid(int(slot))
							if !ok {
								break
							}
							ref, base = c.ref, base+slot*cs
						}
						for _, delta := range []uint64{0, uint64(bs) - 1} {
							at := b*uint64(bs) + delta
							i := sort.Search(len(periods), func(i int) bool { return periods[i].hi > at })
							present := i < len(periods) && periods[i].lo <= at
							if found != present {
								t.Fatal("native period occupancy", b)
							}
							if found {
								q := periods[i]
								phase := uint64(row.off) + (b-base-row.start)*uint64(bs) + delta
								got := (q.phase + at - q.lo) % uint64(q.clen)
								if q.sum != row.sum || q.clen != row.clen || got != phase || data[q.sum][got] != data[row.sum][phase] {
									t.Fatal("native exact physical phase", b, phase, got)
								}
							}
						}
					}
					if blocks <= 1<<16 {
						for b := uint64(0); b < blocks; b++ {
							check(b)
						}
					} else {
						for _, bound := range boundaries {
							q := bound / uint64(bs)
							for d := -3; d <= 3; d++ {
								if int64(q)+int64(d) >= 0 {
									check(uint64(int64(q) + int64(d)))
								}
							}
						}
					}
					t.Logf("actual periodic native base map logical=%d block=%d unique=%d compact physical-period spans=%d mapped=%d", p.Logical, bs, reads, len(periods), summaryBytes)
					// Real source raw/partial fill boundary blocks: assemble only the
					// independently identified touched blocks, never the giant image.
					blockBytes := uint64(bs)
					actualByte := func(at uint64) byte {
						for off, p := range wireRaw {
							if off <= at && at < off+uint64(len(p)) {
								return p[at-off]
							}
						}
						for _, f := range fills {
							if f.lo <= at && at < f.hi {
								return f.pattern[(at-f.lo)%4]
							}
						}
						return 0
					}
					affected := map[uint64]bool{}
					for off, p := range wireRaw {
						for b := off / blockBytes; b < (off+uint64(len(p))+blockBytes-1)/blockBytes; b++ {
							affected[b] = true
						}
					}
					for _, f := range fills {
						if f.lo%blockBytes != 0 {
							affected[f.lo/blockBytes] = true
						}
						if f.hi%blockBytes != 0 {
							affected[f.hi/blockBytes] = true
						}
					}
					keys := make([]uint64, 0, len(affected))
					for b := range affected {
						keys = append(keys, b)
					}
					sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
					var nativeEdits []volRow
					for _, b := range keys {
						chunk := make([]byte, bs)
						for j := range chunk {
							chunk[j] = actualByte(b*blockBytes + uint64(j))
						}
						id := sha256.Sum256(chunk)
						data[id] = chunk
						nativeEdits = append(nativeEdits, volRow{start: b, n: 1, sum: id, clen: uint32(bs), kind: volData, log: geo.blockLog})
					}
					mergedPeriod, e := mergePeriodOverlay3681(periods, nativeEdits, geo, 1<<14)
					if e != nil {
						t.Fatal(e)
					}
					// Later explicit zero/discard, then a genuine raw block replay at a
					// different address, retaining same physical bytes.
					zeroAt, holeAt := blocks/2, blocks/3
					control := []volRow{{start: zeroAt, n: 1, kind: volZero, log: geo.blockLog}, {start: holeAt, n: 1, kind: volHole, log: geo.blockLog}}
					sort.Slice(control, func(i, j int) bool { return control[i].start < control[j].start })
					mergedPeriod, e = mergePeriodOverlay3681(mergedPeriod, control, geo, 1<<14)
					if e != nil {
						t.Fatal(e)
					}
					last := nativeEdits[0]
					last.start = holeAt
					mergedPeriod, e = mergePeriodOverlay3681(mergedPeriod, []volRow{last}, geo, 1<<14)
					if e != nil {
						t.Fatal(e)
					}
					periodRead := func(at uint64) byte {
						i := sort.Search(len(mergedPeriod), func(i int) bool { return mergedPeriod[i].hi > at })
						if i >= len(mergedPeriod) || mergedPeriod[i].lo > at || mergedPeriod[i].kind != volData {
							return 0
						}
						q := mergedPeriod[i]
						return data[q.sum][(q.phase+at-q.lo)%uint64(q.clen)]
					}
					checkOverlay := func(b uint64) {
						if b >= blocks {
							return
						}
						for _, d := range []uint64{0, 1, blockBytes - 1} {
							at := b*blockBytes + d
							want := actualByte(at)
							if b == zeroAt {
								want = 0
							} else if b == holeAt {
								want = data[last.sum][d]
							}
							if got := periodRead(at); got != want {
								t.Fatal("exact periodic overlay byte", b, d, got, want)
							}
						}
					}
					if blocks <= 1<<16 {
						for b := uint64(0); b < blocks; b++ {
							checkOverlay(b)
						}
					} else {
						for _, bound := range boundaries {
							checkOverlay(bound / blockBytes)
							if bound >= blockBytes {
								checkOverlay(bound/blockBytes - 1)
							}
						}
						checkOverlay(zeroAt)
						checkOverlay(holeAt)
					}
					var baseRows []volRow
					if blocks <= 1<<16 {
						var expand func(volRef, uint64)
						expand = func(ref volRef, base uint64) {
							if ref.n == 0 {
								return
							}
							n, e := parseVolNode(nodes[ref], geo, int(ref.level))
							if e != nil {
								t.Fatal(e)
							}
							if n.leaf {
								for _, r := range n.rows {
									r.start += base
									baseRows = append(baseRows, r)
								}
							} else {
								span := geo.span(n.level - 1)
								for _, kid := range n.kids {
									expand(kid.ref, base+uint64(kid.slot)*span)
								}
							}
						}
						expand(root.ref, 0)
						stock := volMerge(volMerge(volMerge(baseRows, nativeEdits), control), []volRow{last})
						for b := uint64(0); b < blocks; b++ {
							r, ok := volFind(stock, b)
							for _, d := range []uint64{0, blockBytes - 1} {
								want := byte(0)
								if ok && r.kind == volData {
									phase := uint64(r.off) + (b-r.start)*blockBytes + d
									if phase < uint64(r.clen) {
										want = data[r.sum][phase]
									}
								}
								if periodRead(b*blockBytes+d) != want {
									t.Fatal("exact native volMerge overlay", b, d)
								}
							}
						}
					}
					t.Logf("actual native physical-period overlay block=%d compact final rows=%d actual boundary blocks=%d complete medium=%v", bs, len(mergedPeriod), len(nativeEdits), blocks <= 1<<16)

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

type periodRun3679 struct {
	lo, hi, phase uint64
	sum           [32]byte
	clen          uint32
	kind          uint8
}

func periodSummary3679(geo volGeo, root volRef, nodes map[volRef][]byte, nodeBudget, rowBudget int) ([]periodRun3679, int, error) {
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
		raw, ok := nodes[ref]
		if !ok || sha256.Sum256(raw) != ref.sum || len(raw) != int(ref.n) {
			return cached{}, fmt.Errorf("node digest")
		}
		n, e := parseVolNode(raw, geo, int(ref.level))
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
	return out.runs, reads, e
}
func mergePeriodOverlayStock3681(base []periodRun3679, overlay []volRow, geo volGeo, limit int) ([]periodRun3679, error) {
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
	bs := uint64(geo.block())
	i := 0
	var previous uint64
	for j, r := range overlay {
		lo, hi := r.start*bs, r.end()*bs
		if lo >= hi || j > 0 && lo < previous {
			return nil, fmt.Errorf("overlay order")
		}
		previous = hi
		for i < len(base) && base[i].hi <= lo {
			if e := add(base[i]); e != nil {
				return nil, e
			}
			i++
		}
		if i < len(base) && base[i].lo < lo {
			if e := add(clip(base[i], base[i].lo, lo)); e != nil {
				return nil, e
			}
		}
		for i < len(base) && base[i].hi <= hi {
			i++
		}
		if i < len(base) && base[i].lo < hi {
			tail := clip(base[i], hi, base[i].hi)
			base = append([]periodRun3679{tail}, base[i+1:]...)
			i = 0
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
	for ; i < len(base); i++ {
		if e := add(base[i]); e != nil {
			return nil, e
		}
	}
	return out, nil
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
func TestPeriodOverlayLinear3681(t *testing.T) {
	g, e := (VolumeGeometry{Block: 4096}).geo()
	if e != nil {
		t.Fatal(e)
	}
	rng := rand.New(rand.NewSource(3681))
	ids := make([][32]byte, 8)
	for i := range ids {
		ids[i] = sha256.Sum256([]byte{byte(i)})
	}
	compare := func(base []periodRun3679, ov []volRow, limit int) {
		a, e := mergePeriodOverlayStock3681(base, ov, g, limit)
		b, f := mergePeriodOverlay3681(base, ov, g, limit)
		if fmt.Sprint(e) != fmt.Sprint(f) || !reflect.DeepEqual(a, b) {
			t.Fatalf("different exact sweep old=%v new=%v errors=%v/%v", a, b, e, f)
		}
	}
	for k := 0; k < 4096; k++ {
		var b []periodRun3679
		var v []volRow
		var p uint64
		for i := 0; i < rng.Intn(70); i++ {
			p += uint64(rng.Intn(4)) * 4096
			n := uint64(rng.Intn(16)+1) * 4096
			kind := uint8(volData)
			if rng.Intn(3) == 0 {
				kind = volZero
			}
			q := periodRun3679{lo: p, hi: p + n, kind: kind}
			if kind == volData {
				q.sum = ids[rng.Intn(len(ids))]
				q.clen = uint32((rng.Intn(16) + 1) * 4096)
				q.phase = uint64(rng.Intn(int(q.clen/4096))) * 4096
			}
			b = append(b, q)
			p += n
		}
		p = 0
		for i := 0; i < rng.Intn(70); i++ {
			p += uint64(rng.Intn(3))
			n := uint64(rng.Intn(8) + 1)
			kind := uint8(rng.Intn(3))
			r := volRow{start: p, n: n, kind: kind, log: 12}
			if kind == volData {
				r.sum = ids[rng.Intn(len(ids))]
				r.clen = uint32((n + 1) * 4096)
				r.off = uint32(rng.Intn(2) * 4096)
			}
			v = append(v, r)
			p += n
		}
		compare(b, v, 1<<14)
		compare(b, v, rng.Intn(10)+1)
	}
	// 8K base fragments each bisected by later raw/control rows, worst-case legacy tail-copy pressure.
	var base []periodRun3679
	var ov []volRow
	for i := 0; i < 8192; i++ {
		b := uint64(i) * 4
		base = append(base, periodRun3679{lo: b * 4096, hi: (b + 3) * 4096, kind: volData, clen: 65536, sum: ids[i%len(ids)]})
		ov = append(ov, volRow{start: b + 1, n: 1, kind: volHole, log: 12})
	}
	compare(base, ov, 1<<15)
	run := func(old bool) (uint64, time.Duration) {
		var a, z runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&a)
		st := time.Now()
		for i := 0; i < 3; i++ {
			var x []periodRun3679
			var e error
			if old {
				x, e = mergePeriodOverlayStock3681(base, ov, g, 1<<15)
			} else {
				x, e = mergePeriodOverlay3681(base, ov, g, 1<<15)
			}
			if e != nil || len(x) != 16384 {
				t.Fatal(e, len(x))
			}
		}
		runtime.ReadMemStats(&z)
		return (z.TotalAlloc - a.TotalAlloc) / 3, time.Since(st) / 3
	}
	old, ot := run(true)
	new, nt := run(false)
	t.Logf("controlled8192 split pressure exact old/new allocations=%d/%d CPU-wall=%v/%v", old, new, ot, nt)
}
