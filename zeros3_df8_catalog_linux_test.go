//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"maps"
	"math/bits"
	"os"
	"slices"
	"strings"
	"testing"
)

const (
	df8RecordExact = iota + 1
	df8RecordShape
	df8RecordRule
)

type df8Definition struct {
	tag      byte
	count    int
	data     []byte
	children []uint32
}

type df8Book struct {
	defs []*df8Definition
	ids  map[[32]byte]uint32
}

func (b *df8Book) add(tag byte, count int, data []byte, children []uint32) uint32 {
	key := sha256.Sum256(append([]byte{tag}, data...))
	if id, ok := b.ids[key]; ok {
		return id
	}
	id := uint32(len(b.defs)) + 1
	b.ids[key] = id
	b.defs = append(b.defs, &df8Definition{tag: tag, count: count, data: data, children: children})
	return id
}

type df8Group struct {
	versions uint16
	witness  [8][]repDFToken
}

type df8Bank struct {
	exact, shape map[[32]byte]*df8Group
}

type df8Compressed struct {
	wire   []byte
	offset int
	stream *repDFStream
}

func df8BuildBank(inputs []df8Compressed, average int) df8Bank {
	bank := df8Bank{make(map[[32]byte]*df8Group), make(map[[32]byte]*df8Group)}
	for v, input := range inputs {
		for _, block := range input.stream.Blocks {
			for _, span := range df8Spans(block.Tokens, average, df8Shape) {
				phrase := block.Tokens[span.begin:span.end]
				add := func(records map[[32]byte]*df8Group, key [32]byte) {
					g := records[key]
					if g == nil {
						g = &df8Group{}
						records[key] = g
					}
					g.versions |= 1 << v
					if g.witness[v] == nil {
						g.witness[v] = phrase
					}
				}
				add(bank.exact, sha256.Sum256(df8TokenBytes(phrase, df8Exact)))
				add(bank.shape, sha256.Sum256(df8TokenBytes(phrase, df8Shape)))
			}
		}
	}
	return bank
}

type df8Use struct {
	definition uint32
	private    []byte
	count      int
	begin      int
	bitStart   int
	bitLen     int
	children   []df8Use
}

type df8ProtoFrame struct {
	phase  translateFrame
	raw    []byte
	uses   []df8Use
	packet []byte
}

type df8ProtoPlan struct {
	wireSize int
	header   []byte
	trailer  []byte
	tail     uint8
	pad      uint8
	frames   []df8ProtoFrame
}

func df8Packed(c *packCompressor, raw []byte) int {
	if len(raw) == 0 {
		return 0
	}
	enc, _ := c.encodeIndependent(raw)
	return len(enc)
}

func df8Leaf(b *df8Book, bank df8Bank, tokens []repDFToken, mode string, price func([]byte) int, targetBits int) df8Use {
	raw := df8TokenBytes(tokens, df8Exact)
	pick := df8Use{count: len(tokens), private: raw}
	best := price(raw)
	if targetBits > 0 {
		best = min(best, (targetBits+7)/8)
	}
	set := func(tag byte, definition, residual []byte, userMask uint16) {
		n := bits.OnesCount16(userMask)
		if n < 2 {
			return
		}
		// Charge an amortized leaf as an admission estimate. Full closure
		// accounting later pays the entire actual selected record.
		cost := (price(definition)+n-1)/n + price(residual) + 5
		if cost < best {
			best = cost
			pick = df8Use{definition: b.add(tag, len(tokens), definition, nil), private: residual, count: len(tokens)}
		}
	}
	if g := bank.exact[sha256.Sum256(raw)]; g != nil {
		set(df8RecordExact, raw, nil, g.versions)
	}
	if mode != "flat-exact" {
		shape := df8TokenBytes(tokens, df8Shape)
		g := bank.shape[sha256.Sum256(shape)]
		if g == nil || bits.OnesCount16(g.versions) < 2 {
			return pick
		}
		if mode != "relative-tape" {
			set(df8RecordShape, shape, df8DistancesBytes(tokens), g.versions)
		}
		if mode != "factor-private" {
			// Price actual same-shape variants seen in different versions.
			// Distinct candidates are capped by the registered history.
			dest := df8Distances(tokens)
			for _, witness := range g.witness {
				if witness == nil || len(witness) != len(tokens) {
					continue
				}
				base := df8Distances(witness)
				if len(base) != len(dest) {
					continue
				}
				correction, _ := df8DistanceCorrection(base, dest)
				set(df8RecordExact, df8TokenBytes(witness, df8Exact), correction, g.versions)
			}
		}
	}
	return pick
}

func df8Frames(inputs []df8Compressed, bank df8Bank, b *df8Book, avg int, mode string, rawSpans bool) []df8ProtoPlan {
	price := newCompressor(true)
	pack := func(raw []byte) int { return df8Packed(price, raw) }
	plans := make([]df8ProtoPlan, len(inputs))
	for i, input := range inputs {
		st, raw := input.stream, input.wire
		p := &plans[i]
		p.wireSize, p.header = len(raw), raw[:input.offset]
		p.trailer, p.tail, p.pad = raw[len(raw)-8:], st.TailPadBits, st.TailPadLen
		for _, block := range st.Blocks {
			f := df8ProtoFrame{phase: translateFrame{Start: int(block.StartBit), End: int(block.EndBit)}}
			f.raw = translateRawBlock(raw[input.offset:], f.phase.Start, f.phase.End)
			f.phase.Sum = sha256.Sum256(f.raw)
			if len(block.Tokens) > 0 {
				f.phase.Header = repIRBlockMeta{Final: block.Final, Kind: block.Kind,
					HLIT: block.HLIT, HDIST: block.HDIST, HCLEN: block.HCLEN, CLLens: block.CLLens, CLSyms: block.CLSyms, NTokens: len(block.Tokens)}
				bitAt := int(block.StartBit) + 3 + block.HeaderBits
				lit, dist := translateTokenLengths(block)
				for _, span := range df8Spans(block.Tokens, avg, df8Shape) {
					tokens := block.Tokens[span.begin:span.end]
					var bitLen int
					if rawSpans {
						for _, token := range tokens {
							bitLen += translateTokenBits(token, lit, dist)
						}
					}
					u := df8Leaf(b, bank, tokens, mode, pack, bitLen)
					if rawSpans && u.definition == 0 {
						u.bitStart, u.bitLen, u.private = bitAt, bitLen, nil
					}
					bitAt += bitLen
					previous := len(f.uses) - 1
					if previous >= 0 && u.definition == 0 && f.uses[previous].definition == 0 {
						before := &f.uses[previous]
						before.count += u.count
						before.bitLen += u.bitLen
						before.private = append(before.private, u.private...)
					} else {
						f.uses = append(f.uses, u)
					}
				}
				for i := range f.uses {
					u := &f.uses[i]
					if u.bitLen > 0 {
						u.private = df8ExactBitSpan(raw[input.offset:], u.bitStart, u.bitLen)
					}
				}
			}
			p.frames = append(p.frames, f)
		}
	}
	return plans
}

// The stored tile starts at phase zero. Neighboring frame bits remain
// outside the exact copied interval.
func df8ExactBitSpan(wire []byte, start, n int) []byte {
	out := make([]byte, (n+7)/8)
	shift := start % 8
	for i := range out {
		pos := start/8 + i
		out[i] = wire[pos] >> shift
		if shift > 0 && pos+1 < len(wire) {
			out[i] |= wire[pos+1] << (8 - shift)
		}
	}
	if n%8 != 0 {
		out[len(out)-1] &= byte(1<<(n%8) - 1)
	}
	return out
}

func df8RuleIDs(uses []df8Use) ([]byte, []uint32) {
	raw, ids := []byte(nil), make([]uint32, 0, len(uses))
	for _, use := range uses {
		if use.definition == 0 {
			return nil, nil
		}
		ids = append(ids, use.definition)
		raw = binary.AppendUvarint(raw, uint64(use.definition))
	}
	return raw, ids
}

func df8Ranges(uses []df8Use) []df8Span {
	var out []df8Span
	at := 0
	for at < len(uses) {
		if uses[at].definition == 0 {
			out = append(out, df8Span{at, at + 1})
			at++
			continue
		}
		end := at + 1
		for end < len(uses) && uses[end].definition != 0 {
			end++
		}
		for _, span := range df8Spans(uses[at:end], 8, func(u df8Use) uint32 { return u.definition }) {
			out = append(out, df8Span{at + span.begin, at + span.end})
		}
		at = end
	}
	return out
}

func df8PromoteRules(plans []df8ProtoPlan, b *df8Book) {
	counts := make(map[[32]byte]uint16)
	for v := range plans {
		for _, frame := range plans[v].frames {
			for _, span := range df8Ranges(frame.uses) {
				if span.end-span.begin >= 3 {
					body, _ := df8RuleIDs(frame.uses[span.begin:span.end])
					counts[sha256.Sum256(body)] |= 1 << v
				}
			}
		}
	}
	for v := range plans {
		for i := range plans[v].frames {
			f := &plans[v].frames[i]
			var factored []df8Use
			for _, span := range df8Ranges(f.uses) {
				children := f.uses[span.begin:span.end]
				body, ids := df8RuleIDs(children)
				if len(children) < 3 || bits.OnesCount16(counts[sha256.Sum256(body)]) < 2 {
					factored = append(factored, children...)
					continue
				}
				count := 0
				for _, child := range children {
					count += child.count
				}
				id := b.add(df8RecordRule, count, body, ids)
				factored = append(factored, df8Use{definition: id, count: count, children: children})
			}
			f.uses = factored
		}
	}
}

func df8UsePayload(out []byte, use df8Use) []byte {
	if len(use.children) == 0 {
		out = binary.AppendUvarint(out, uint64(len(use.private)))
		return append(out, use.private...)
	}
	for _, child := range use.children {
		out = df8UsePayload(out, child)
	}
	return out
}

func df8Packet(uses []df8Use) []byte {
	var out []byte
	for _, use := range uses {
		out = binary.AppendUvarint(out, uint64(use.definition))
		if use.definition == 0 {
			form := uint64(use.count) << 1
			if use.bitLen > 0 {
				form |= 1
			}
			out = binary.AppendUvarint(out, form)
			if use.bitLen > 0 {
				out = binary.AppendUvarint(out, uint64(use.bitLen))
			}
		}
		out = df8UsePayload(out, use)
	}
	return out
}

func df8DefWire(def *df8Definition) []byte {
	out := []byte{def.tag}
	out = binary.AppendUvarint(out, uint64(def.count))
	return append(out, def.data...)
}

func df8VisitDefinitions(b *df8Book, ids map[uint32]bool, id uint32) {
	if id == 0 || ids[id] {
		return
	}
	ids[id] = true
	for _, child := range b.defs[id-1].children {
		df8VisitDefinitions(b, ids, child)
	}
}

type df8Locator struct {
	Page, Start, Size int
}

type df8Directory struct {
	Frames        []translateFrame
	Header, End   []byte
	Tail, Padding uint8
	WireSHA       [32]byte
	Pages         [][32]byte
	Locators      map[uint32]df8Locator
}

type df8Physical struct {
	plans        []df8ProtoPlan
	book         df8Book
	pages        [][]byte
	locators     map[uint32]df8Locator
	used         []map[uint32]bool
	floatPrice   int
	closurePrice int64
	definitions  int
	rules        int
}

func df8SelectFrames(s *df8Physical) {
	c := newCompressor(true)
	s.used = make([]map[uint32]bool, len(s.plans))
	usedIn := make(map[uint32]uint16)
	for i, p := range s.plans {
		for _, f := range p.frames {
			m := make(map[uint32]bool)
			for _, use := range f.uses {
				df8VisitDefinitions(&s.book, m, use.definition)
			}
			for id := range m {
				usedIn[id] |= 1 << i
			}
		}
	}
	for i := range s.plans {
		s.used[i] = make(map[uint32]bool)
		for j := range s.plans[i].frames {
			f := &s.plans[i].frames[j]
			if len(f.uses) == 0 {
				f.phase.Raw, f.packet = true, f.raw
				continue
			}
			f.packet = df8Packet(f.uses)
			est := df8Packed(c, f.packet)
			free := est
			m := make(map[uint32]bool)
			for _, use := range f.uses {
				df8VisitDefinitions(&s.book, m, use.definition)
			}
			for id := range m {
				def := s.book.defs[id-1]
				users := bits.OnesCount16(usedIn[id])
				est += (df8Packed(c, df8DefWire(def))+users-1)/users + 4
			}
			wireCost := df8Packed(c, f.raw)
			s.floatPrice += min(wireCost, free)
			if est >= wireCost {
				f.phase.Raw, f.packet = true, f.raw
				f.phase.Header = repIRBlockMeta{}
			} else {
				for id := range m {
					s.used[i][id] = true
				}
			}
		}
	}
}

func df8GroupPages(s *df8Physical) {
	s.locators = make(map[uint32]df8Locator)
	groups := make(map[uint16][]uint32)
	masks := make(map[uint32]uint16)
	for i, ids := range s.used {
		for id := range ids {
			masks[id] |= 1 << i
		}
	}
	for id, mask := range masks {
		groups[mask] = append(groups[mask], id)
	}
	for _, mask := range slices.Sorted(maps.Keys(groups)) {
		ids := groups[mask]
		slices.Sort(ids)
		var record []byte
		for _, id := range ids {
			def := s.book.defs[id-1]
			data := df8DefWire(def)
			if len(record) > 0 && len(record)+len(data) > 32<<10 {
				s.pages = append(s.pages, record)
				record = nil
			}
			s.locators[id] = df8Locator{Page: len(s.pages), Start: len(record), Size: len(data)}
			record = append(record, data...)
			s.definitions++
			if def.tag == df8RecordRule {
				s.rules++
			}
		}
		if len(record) > 0 {
			s.pages = append(s.pages, record)
		}
	}
}

func df8CatalogPlan(inputs []df8Compressed, average int, mode string) df8Physical {
	mode, fixed := strings.CutSuffix(mode, "-page-cut")
	mode, rawSpans := strings.CutSuffix(mode, "-bit-spans")
	s := df8Physical{book: df8Book{ids: make(map[[32]byte]uint32)}}
	bank := df8BuildBank(inputs, average)
	s.plans = df8Frames(inputs, bank, &s.book, average, mode, rawSpans)
	if mode == "hierarchical" {
		df8PromoteRules(s.plans, &s.book)
		df8PromoteRules(s.plans, &s.book)
	}
	if fixed {
		df8SelectFixedPages(&s)
	} else {
		df8SelectFrames(&s)
		df8GroupPages(&s)
	}
	return s
}

func df8MaterializeCatalog(t *testing.T, lane string, input []df8Compressed, s *df8Physical, roots []int) {
	t.Helper()
	l := newAuthLab(t)
	pack, err := l.s.newPackBuilder(tierHot, newCompressor(true), 1024)
	mustOK(t, err)
	defer pack.Abort()
	seen := map[[32]byte]bool{}
	pages := map[int][32]byte{}
	var dirs [][32]byte
	var indexBytes int
	for _, i := range roots {
		p := &s.plans[i]
		d := df8Directory{Header: p.header, End: p.trailer, Tail: p.tail, Padding: p.pad,
			WireSHA: sha256.Sum256(input[i].wire), Locators: map[uint32]df8Locator{}}
		numbers := map[int]int{}
		for _, id := range slices.Sorted(maps.Keys(s.used[i])) {
			loc := s.locators[id]
			slot, ok := numbers[loc.Page]
			if !ok {
				ref, written := pages[loc.Page]
				if !written {
					ref = gf2AddPackRecord(pack, seen, s.pages[loc.Page])
					pages[loc.Page] = ref
				}
				slot = len(d.Pages)
				numbers[loc.Page] = slot
				d.Pages = append(d.Pages, ref)
			}
			loc.Page = slot
			d.Locators[id] = loc
		}
		for _, frame := range p.frames {
			f := frame.phase
			f.Program = gf2AddPackRecord(pack, seen, frame.packet)
			d.Frames = append(d.Frames, f)
		}
		wire, err := json.Marshal(d)
		mustOK(t, err)
		wire = xdDeflate(wire, packPriceLevel)
		indexBytes += len(wire)
		var ids [][32]byte
		start := 0
		for _, end := range authPieceEnds(wire) {
			ids = append(ids, gf2AddPackRecord(pack, seen, wire[start:end]))
			start = end
		}
		var directoryRoot []byte
		for _, id := range ids {
			directoryRoot = append(directoryRoot, id[:]...)
		}
		dirs = append(dirs, gf2AddPackRecord(pack, seen, directoryRoot))
	}
	path, entries, err := pack.Finish()
	mustOK(t, err)
	_, err = l.s.publishPack(tierHot, path, entries)
	mustOK(t, err)
	l.offline(func() {})
	for i, dir := range dirs {
		want := input[roots[i]].wire
		var data []byte
		list, err := l.s.casRead(dir)
		mustOK(t, err)
		if len(list) == 0 || len(list)%32 != 0 {
			t.Fatal("invalid detached directory root")
		}
		for off := 0; off < len(list); off += 32 {
			id := [32]byte(list[off : off+32])
			part, err := l.s.casRead(id)
			mustOK(t, err)
			data = append(data, part...)
		}
		read, err := xdInflate(data, 4<<20)
		mustOK(t, err)
		var d df8Directory
		mustOK(t, json.Unmarshal(read, &d))
		got, err := df8ReplayCatalog(d, l.s.casRead)
		mustOK(t, err)
		if !bytes.Equal(got, want) {
			t.Fatalf("native pack prototype changed wire for %s", lane)
		}
		if i == len(dirs)-1 {
			for _, width := range []int{4096, 65536} {
				for _, point := range []int{0, len(want) / 2, len(want) - width} {
					if point < 0 || point+width > len(want) {
						continue
					}
					part, work, err := df8ReplayCatalogRange(d, point, width, l.s.casRead)
					mustOK(t, err)
					if !bytes.Equal(part, want[point:point+width]) {
						t.Fatal("detached catalog range changed target bytes")
					}
					df0Log(t, "DF8_CATALOG_RANGE", map[string]any{"lane": lane, "width": width, "offset": point,
						"frames": work.frames, "definition_pages": work.pages, "rules": work.rules, "depth": work.maxDepth,
						"definition_bytes": work.definitionBytes, "program_bytes": work.programBytes})
				}
			}
		}
	}
	total, packed, _ := fb13Allocation(t, l.dir)
	df0Log(t, "DF8_CATALOG_PACK", map[string]any{"lane": lane, "roots": roots, "allocated": total, "pack_bytes": packed,
		"rule_count": s.rules, "definition_count": s.definitions, "pages_written": len(pages), "encoded_directory_bytes": indexBytes,
		"free_definition_private_payload": s.floatPrice, "charged_fixed_catalog": s.closurePrice})
}

func TestDF8DevelopmentCatalog(t *testing.T) {
	root := os.Getenv("ZEROS3_DF8_DEVELOPMENT")
	if root == "" {
		t.Skip("requires pinned curl and Lua archives")
	}
	fixtures := df8Fixtures(t, "development")
	for _, family := range slices.Sorted(maps.Keys(fixtures)) {
		t.Run(family, func(t *testing.T) {
			var inputs []df8Compressed
			for _, f := range fixtures[family] {
				wire, off, st := f.read(t, root)
				inputs = append(inputs, df8Compressed{wire, off, st})
			}
			for _, average := range []int{32, 128, 512} {
				for _, mode := range []string{"flat-exact", "factor-private", "factor-relative", "hierarchical"} {
					t.Run(fmt.Sprintf("%d/%s", average, mode), func(t *testing.T) {
						catalog := df8CatalogPlan(inputs, average, mode)
						all := make([]int, len(inputs))
						for k := range all {
							all[k] = k
						}
						df8MaterializeCatalog(t, mode, inputs, &catalog, all)
						df8MaterializeCatalog(t, mode, inputs, &catalog, all[len(inputs)-1:])
					})
				}
			}
		})
	}
}
