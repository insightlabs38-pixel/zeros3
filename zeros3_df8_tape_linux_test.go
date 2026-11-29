//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"testing"
	"time"
)

type df8TapePhrase struct {
	page, bit int
	positions []int
}

type df8Tape struct {
	pages [][]byte
	parts map[uint32]df8TapePhrase
	table translateSourceBlock
}

func df8DecisionTape(t *testing.T, catalog *df8Physical, adaptive bool) df8Tape {
	t.Helper()
	tape := df8Tape{pages: make([][]byte, len(catalog.pages)), parts: make(map[uint32]df8TapePhrase),
		table: translateSourceBlock{Lit: repDFfixedLitL, Dist: repDFfixedDstL}}
	if adaptive {
		tape.table = df8TapeCodebook(t, catalog)
	}
	for _, id := range slices.Sorted(maps.Keys(catalog.locators)) {
		loc := catalog.locators[id]
		def := catalog.book.defs[id-1]
		if def.tag != df8RecordExact {
			t.Fatal("the fixed compatibility tape requires typed exact leaves")
		}
		tokens, err := df8DecodeTokens(def.data, def.count, math.MaxUint32)
		mustOK(t, err)
		var raw bytes.Buffer
		w := repDFNewStreamWriter(&raw)
		mustOK(t, w.Resume(&repDFBlock{Kind: repDFDynamic, LitLens: tape.table.Lit, DistLens: tape.table.Dist}))
		positions := make([]int, len(tokens)+1)
		for i, token := range tokens {
			positions[i] = int(w.BitPos())
			mustOK(t, translateWriteToken(w, token))
		}
		positions[len(tokens)] = int(w.BitPos())
		// The legacy GF7 reader consumes only the indexed token span.
		// A synthetic end symbol and pad make each leaf byte-aligned.
		mustOK(t, w.End())
		mustOK(t, w.Finish(0, uint8((8-w.BitPos()%8)%8)))
		tape.parts[id] = df8TapePhrase{page: loc.Page, bit: 8 * len(tape.pages[loc.Page]), positions: positions}
		tape.pages[loc.Page] = append(tape.pages[loc.Page], raw.Bytes()...)
	}
	return tape
}

// A static synthetic table is built from the selected definitions only.
// Reuse the existing length-limited native heap construction.
func df8TapeCodebook(t *testing.T, catalog *df8Physical) translateSourceBlock {
	t.Helper()
	lit, dist := make([]uint32, 286), make([]uint32, 30)
	lit[256] = 1
	for id := range catalog.locators {
		def := catalog.book.defs[id-1]
		tokens, err := df8DecodeTokens(def.data, def.count, math.MaxUint32)
		mustOK(t, err)
		for _, token := range tokens {
			lit[token.Sym()]++
			if !token.IsLiteral() {
				dist[token.DistCode()]++
			}
		}
	}
	build := func(c []uint32) []uint8 {
		out := make([]uint8, len(c))
		tree := make([]hcBrotliz3_huffNode, 2*len(c)+2)
		hcBrotliz3_createHuffmanTree(c, 15, tree, out)
		return out
	}
	if len(catalog.locators) == 0 {
		return translateSourceBlock{Lit: repDFfixedLitL, Dist: repDFfixedDstL}
	}
	hasDistance := slices.ContainsFunc(dist, func(n uint32) bool { return n != 0 })
	var distanceLengths []uint8
	if hasDistance {
		distanceLengths = build(dist)
	}
	// Resume expects a nonempty distance array; an unused fixed array
	// is valid for an all-literal catalog.
	if len(distanceLengths) == 0 {
		distanceLengths = repDFfixedDstL
	}
	lens := translateSourceBlock{Lit: build(lit), Dist: distanceLengths}
	if !repDFValidLengths(lens.Lit, false) || !repDFValidLengths(lens.Dist, true) {
		t.Fatal("invalid synthetic decision codebook")
	}
	return lens
}

func df8TapeCorrect(t *testing.T, def *df8Definition, use df8Use, packet []byte) []byte {
	t.Helper()
	tokens, err := df8DecodeTokens(def.data, def.count, math.MaxUint32)
	mustOK(t, err)
	tokens = tokens[use.begin : use.begin+use.count]
	source := df8Distances(tokens)
	dest, err := df8RestoreDistances(source, use.private)
	mustOK(t, err)
	var events []byte
	var n, gap, prior, at int
	for _, token := range tokens {
		if token.IsLiteral() {
			gap++
			continue
		}
		delta := int(dest[at]) - int(source[at])
		at++
		if delta == 0 {
			gap++
			continue
		}
		events = binary.AppendUvarint(events, uint64(gap))
		events = binary.AppendVarint(events, int64(delta-prior))
		n, gap, prior = n+1, 0, delta
	}
	return append(binary.AppendUvarint(packet, uint64(n)), events...)
}

// The source address space is a concatenation of independent synthetic
// decision pages. It holds neither the original gzip bytes nor plaintext.
func df8TapeAuthority(t *testing.T, catalog *df8Physical, tape df8Tape, v int, target df0Object, manifest manifestV1) (*compiledAuthCandidate, error) {
	t.Helper()
	plan := catalog.plans[v]
	idx := translateIndex{Size: len(target.raw), Header: plan.header, HeaderLen: len(plan.header),
		DeflateLen: len(target.raw) - len(plan.header) - 8, Trailer: plan.trailer,
		Pad: plan.pad, Tail: plan.tail, Root: sha256.Sum256(target.raw),
		SourceTables: []translateSourceBlock{tape.table}}
	out := &compiledAuthCandidate{kind: repKindDeflateTranslate, records: make(map[[32]byte][]byte)}
	var members []repMember
	add := func(raw []byte) [32]byte {
		sum := sha256.Sum256(raw)
		out.records[sum] = raw
		members = append(members, repMember{Role: repStored, SHA: sum, Size: int64(len(raw))})
		return sum
	}
	source := func(raw []byte) {
		idx.Sources = append(idx.Sources, add(raw))
		idx.SourceSizes = append(idx.SourceSizes, len(raw))
		idx.BaseSize += len(raw)
	}
	makeOffsets := func(pages map[int]bool) map[int]int {
		out := make(map[int]int, len(pages))
		at := 0
		for _, page := range slices.Sorted(maps.Keys(pages)) {
			out[page] = at * 8
			at += len(tape.pages[page])
		}
		return out
	}
	makePacket := func(frame df8ProtoFrame, offsets map[int]int) []byte {
		packet := []byte{1}
		for _, use := range frame.uses {
			if use.definition == 0 {
				packet = binary.AppendUvarint(packet, uint64(use.count)<<1)
				packet = append(packet, use.private...)
				continue
			}
			loc := tape.parts[use.definition]
			packet = binary.AppendUvarint(packet, uint64(use.count)<<1|1)
			packet = append(packet, 0) // one synthetic source codebook
			begin, end := loc.positions[use.begin], loc.positions[use.begin+use.count]
			packet = binary.AppendUvarint(packet, uint64(offsets[loc.page]+loc.bit+begin))
			packet = binary.AppendUvarint(packet, uint64(end-begin))
			packet = df8TapeCorrect(t, catalog.book.defs[use.definition-1], use, packet)
		}
		return packet
	}

	allPages := make(map[int]bool)
	for id := range catalog.used[v] {
		allPages[tape.parts[id].page] = true
	}
	probe := makeOffsets(allPages)
	active := make([]bool, len(plan.frames))
	used := make(map[int]bool)
	price := newCompressor(true)
	for i, f := range plan.frames {
		if f.phase.Raw {
			continue
		}
		packet := makePacket(f, probe)
		if len(packet) > translateMaxFramePacket || df8Packed(price, packet) >= df8Packed(price, f.raw) {
			continue
		}
		active[i] = true
		for _, use := range f.uses {
			if use.definition != 0 {
				used[tape.parts[use.definition].page] = true
			}
		}
	}
	source(make([]byte, 10))
	offsets := makeOffsets(used)
	var tapePacked, tapeLogical int
	for _, page := range slices.Sorted(maps.Keys(used)) {
		raw := tape.pages[page]
		source(raw)
		tapePacked += df8Packed(price, raw)
		tapeLogical += len(raw)
	}
	source(make([]byte, 8))
	if idx.BaseSize > bitPatchMaxObject || len(idx.Sources) > bitPatchMaxSourceRecords {
		return nil, fmt.Errorf("%w: detached tape has %d bytes and %d parts", errRepLimit, idx.BaseSize, len(idx.Sources))
	}

	var rawFrames, packetPacked int
	for i, frame := range plan.frames {
		f, packet := frame.phase, frame.raw
		if active[i] {
			packet = makePacket(frame, offsets)
			if len(packet) > translateMaxFramePacket {
				t.Fatal("canonical relocation increased native program beyond bound")
			}
		} else {
			f.Raw, f.Header = true, repIRBlockMeta{}
			rawFrames++
		}
		packetPacked += df8Packed(price, packet)
		f.Program = add(packet)
		idx.Frames = append(idx.Frames, f)
	}
	df0Log(t, "DF8_TAPE_COST", map[string]any{"key": target.key, "tape_candidate_pages": len(allPages), "tape_used_pages": len(used),
		"tape_packed": tapePacked, "tape_logical": tapeLogical, "packet_packed": packetPacked, "raw_frames": rawFrames,
		"total_frames": len(plan.frames)})
	raw, err := json.Marshal(idx)
	mustOK(t, err)
	recipe := binary.LittleEndian.AppendUint32(nil, 10)
	recipe = append(recipe, translateRelativeMode)
	recipe = append(recipe, xdDeflate(raw, packPriceLevel)...)
	if len(recipe) > repDirectMax || len(raw) > 4<<20 {
		return nil, fmt.Errorf("%w: detached index is %d B on disk and %d B expanded", errRepLimit, len(recipe), len(raw))
	}
	if _, err := parseDeflateTranslate(recipe); err != nil {
		return nil, err
	}
	rep := repObject{Kind: repKindDeflateTranslate, Size: int64(len(target.raw)), Members: members, Recipe: recipe}
	wire, err := rep.marshal()
	mustOK(t, err)
	id := sha256.Sum256(wire)
	out.records[id] = wire
	out.root = &repRoot{Rep: id, ObjSHA: idx.Root, ObjSize: int64(idx.Size), ManifestUUID: manifest.ManifestUUID}
	return out, nil
}

func df8RunTape(t *testing.T, split, env string, average int) {
	root := os.Getenv(env)
	if root == "" {
		t.Skip("requires pinned DF8 input")
	}
	meta := df8Fixtures(t, split)
	for _, family := range slices.Sorted(maps.Keys(meta)) {
		t.Run(family, func(t *testing.T) {
			var input []df8Compressed
			var objects []df0Object
			for i, f := range meta[family] {
				raw, off, st := f.read(t, root)
				input = append(input, df8Compressed{raw, off, st})
				objects = append(objects, df0Object{key: fmt.Sprintf("version/%02d", i), raw: raw})
			}
			for _, n := range []int{2, len(input)} {
				t.Run(fmt.Sprintf("n%d", n), func(t *testing.T) {
					for _, lane := range []string{"detached-tape", "detached-tape-anchor-cdc", "detached-incumbent-runs", "detached-incumbent-adjacent", "detached-neighbor-frames", "detached-overlap-runs", "detached-overlap-shared"} {
						t.Run(lane, func(t *testing.T) {
							df8TapeHistory(t, family, lane, input[:n], objects[:n], average)
						})
					}
				})
			}
		})
	}
}

func df8TapeHistory(t *testing.T, family, lane string, input []df8Compressed, objects []df0Object, average int) {
	t.Helper()
	df8NativeHistory(t, family, lane, objects, func(ctx context.Context, l *authLab) {
		start, cpu := time.Now(), fb13CPU()
		var catalog df8Physical
		var tape df8Tape
		switch lane {
		case "detached-incumbent-runs", "detached-incumbent-adjacent", "detached-neighbor-frames", "detached-overlap-runs", "detached-overlap-shared":
			catalog = df8IncumbentCatalog(t, input, lane)
			tape = df8DecisionTape(t, &catalog, true)
		default:
			catalog = df8CatalogPlan(input, average, "relative-tape")
			tape = df8DecisionTape(t, &catalog, false)
		}
		for i, object := range objects {
			if i == 0 && lane == "detached-tape-anchor-cdc" {
				continue
			}
			c, err := df8TapeAuthority(t, &catalog, tape, i, object, l.man(object.key))
			if err != nil {
				df0Log(t, "DF8_CONTROL_REFUSAL", map[string]any{"family": family, "lane": lane, "key": object.key, "error": err.Error()})
				continue
			}
			df8AssertDetached(t, l, objects, c)
			df0Log(t, "DF8_CONTROL_PHASE", map[string]any{"family": family, "lane": lane, "key": object.key, "phase": "compile",
				"wall_ns": time.Since(start).Nanoseconds(), "cpu_ns": (fb13CPU() - cpu).Nanoseconds()})
			start, cpu = time.Now(), fb13CPU()
			mustOK(t, l.s.stageCompiledAuthority(ctx, c, 0))
			rec := &authRecord{SHA: c.root.ObjSHA, Size: c.root.ObjSize, Gen: 1, Form: authFormRep, Root: c.root}
			_, _, err = l.s.authProveContext(ctx, rec, nil, 0)
			mustOK(t, err)
			df0Log(t, "DF8_CONTROL_PHASE", map[string]any{"family": family, "lane": lane, "key": object.key, "phase": "stage-and-proof",
				"wall_ns": time.Since(start).Nanoseconds(), "cpu_ns": (fb13CPU() - cpu).Nanoseconds()})
			mustOK(t, l.s.authPublish(rec))
			start, cpu = time.Now(), fb13CPU()
		}
	})
}

func df8AssertDetached(t *testing.T, l *authLab, objects []df0Object, candidate *compiledAuthCandidate) {
	t.Helper()
	original := make(map[[32]byte]bool)
	for _, o := range objects {
		for _, c := range l.man(o.key).Chunks {
			digest, err := decodeHexSHA256(c.SHA256)
			mustOK(t, err)
			original[digest] = true
		}
	}
	r, err := unmarshalRep(candidate.records[candidate.root.Rep], repProdLimits)
	mustOK(t, err)
	p, err := parseDeflateTranslate(r.Recipe)
	mustOK(t, err)
	for _, id := range p.index.Sources {
		if original[id] {
			t.Fatal("a detached source record still depends on original compressed CDC")
		}
	}
}

func TestDF8DetachedTapeDevelopment(t *testing.T) {
	df8RunTape(t, "development", "ZEROS3_DF8_DEVELOPMENT", 128)
}

func df8IncumbentCatalog(t *testing.T, input []df8Compressed, lane string) df8Physical {
	t.Helper()
	out := df8Physical{book: df8Book{ids: make(map[[32]byte]uint32)}, plans: make([]df8ProtoPlan, len(input))}
	out.used = make([]map[uint32]bool, len(input))
	catalogs := make(map[int]translateCatalog)
	price := newCompressor(true)
	for i, object := range input {
		p, st, wire := &out.plans[i], object.stream, object.wire
		p.wireSize, p.header, p.trailer = len(wire), wire[:object.offset], wire[len(wire)-8:]
		p.tail, p.pad = st.TailPadBits, st.TailPadLen
		out.used[i] = make(map[uint32]bool)
		if i == 0 && lane != "detached-neighbor-frames" {
			for _, block := range st.Blocks {
				p.frames = append(p.frames, df8RawProtoFrame(wire[object.offset:], block))
			}
			continue
		}
		sources := []int{0}
		switch lane {
		case "detached-incumbent-adjacent":
			sources = []int{i - 1}
		case "detached-neighbor-frames":
			sources = nil
			if i > 0 {
				sources = append(sources, i-1)
			}
			if i+1 < len(input) {
				sources = append(sources, i+1)
			}
		}
		for _, j := range sources {
			if _, ok := catalogs[j]; !ok {
				catalogs[j] = translateCatalogOf(input[j].stream, df8ShapeMask)
			}
		}
		for _, block := range st.Blocks {
			f := df8RawProtoFrame(wire[object.offset:], block)
			if len(block.Tokens) > 0 {
				best := df8Packed(price, f.raw)
				pick := -1
				var data []byte
				for _, j := range sources {
					packet, stats := translateCompileBlockMode(block, catalogs[j], input[j].stream, df8ShapeMask, true)
					if stats.Matched == 0 || len(packet) > translateMaxFramePacket {
						continue
					}
					if bytes := df8Packed(price, packet); bytes < best {
						data, pick, best = packet, j, bytes
					}
				}
				if pick >= 0 {
					f.uses = df8IncumbentUses(t, input[pick].stream, catalogs[pick], &out.book, block.Tokens, data, (lane == "detached-overlap-runs" || lane == "detached-overlap-shared"))
					f.phase.Header = repIRBlockMeta{Final: block.Final, Kind: block.Kind,
						HLIT: block.HLIT, HDIST: block.HDIST, HCLEN: block.HCLEN, CLLens: block.CLLens, CLSyms: block.CLSyms,
						NTokens: len(block.Tokens)}
					f.phase.Raw = false
					for _, u := range f.uses {
						if u.definition != 0 {
							out.used[i][u.definition] = true
						}
					}
				}
			}
			p.frames = append(p.frames, f)
		}
	}
	if lane == "detached-overlap-shared" {
		df8AttachBasisChoices(&out, input[0])
	}
	df8GroupPages(&out)
	return out
}

// Let the original visible source itself use its chosen detached
// definitions. Every root reconstructs independently from the shared
// pages, so this creates no version-to-version reference cycle.
func df8AttachBasisChoices(c *df8Physical, input df8Compressed) {
	p := &c.plans[0]
	for i, block := range input.stream.Blocks {
		f := &p.frames[i]
		var copied int
		for lo := 0; lo < len(block.Tokens); lo += 1024 {
			tokens := block.Tokens[lo:min(lo+1024, len(block.Tokens))]
			body := df8TokenBytes(tokens, df8Exact)
			key := sha256.Sum256(append([]byte{df8RecordExact}, body...))
			id := c.book.ids[key]
			use := df8Use{definition: id, count: len(tokens)}
			if id == 0 {
				use.private = body
			} else {
				c.used[0][id] = true
				copied += len(tokens)
			}
			f.uses = append(f.uses, use)
		}
		if copied > 0 {
			f.phase.Raw = false
			f.phase.Header = repIRBlockMeta{Final: block.Final, Kind: block.Kind, HLIT: block.HLIT, HDIST: block.HDIST,
				HCLEN: block.HCLEN, CLLens: block.CLLens, CLSyms: block.CLSyms, NTokens: len(block.Tokens)}
		}
	}
}

func df8RawProtoFrame(wire []byte, b repDFBlock) df8ProtoFrame {
	f := translateFrame{Start: int(b.StartBit), End: int(b.EndBit), Raw: true}
	raw := translateRawBlock(wire, f.Start, f.End)
	f.Sum = sha256.Sum256(raw)
	return df8ProtoFrame{phase: f, raw: raw}
}

func df8IncumbentUses(t *testing.T, basis *repDFStream, catalog translateCatalog, book *df8Book, target []repDFToken, packet []byte, aligned bool) []df8Use {
	t.Helper()
	r := repWireReader{b: packet}
	var out []df8Use
	for at := 0; at < len(target); {
		encoded := r.uv(uint64((len(target)-at)*2 + 1))
		count := int(encoded >> 1)
		if count == 0 || r.err != nil {
			t.Fatal("incumbent compiler emitted invalid decision count")
		}
		dest := target[at : at+count]
		at += count
		if encoded&1 == 0 {
			for _, token := range dest {
				if repDFToken(r.uv(math.MaxUint32)) != token || r.err != nil {
					t.Fatal("incumbent inline decision differs")
				}
			}
			out = append(out, df8Use{count: count, private: df8TokenBytes(dest, df8Exact)})
			continue
		}
		block := int(r.uv(uint64(len(basis.Blocks) - 1)))
		start, width := int(r.uv(bitPatchMaxObject*8)), int(r.uv(translateMaxFrameBits))
		offsets := catalog.positions[block]
		first, found := slices.BinarySearch(offsets, start)
		if r.err != nil || !found || first+count >= len(offsets) || offsets[first+count]-start != width {
			t.Fatal("incumbent source window does not identify exact decisions")
		}
		input := basis.Blocks[block].Tokens[first : first+count]
		events := int(r.uv(uint64(count)))
		for range events {
			r.uv(uint64(count))
			r.uv(4 * 32767)
		}
		for lo := 0; lo < count; {
			hi := min(lo+1024, count)
			origin := 0
			var definition []repDFToken
			if aligned {
				absolute := first + lo
				start := absolute - absolute%1024
				all := basis.Blocks[block].Tokens
				width := min(1024, len(all)-start)
				origin = absolute - start
				hi = min(lo+width-origin, count)
				definition = all[start : start+width]
			} else {
				definition = input[lo:hi]
			}
			a, b := input[lo:hi], dest[lo:hi]
			for i, w := range a {
				if df8Shape(w) != df8Shape(b[i]) {
					t.Fatal("incumbent copy changes detached literal or length choice")
				}
			}
			body := df8TokenBytes(definition, df8Exact)
			sparse, _ := df8DistanceCorrection(df8Distances(a), df8Distances(b))
			out = append(out, df8Use{definition: book.add(df8RecordExact, len(definition), body, nil), begin: origin, count: hi - lo, private: sparse})
			lo = hi
		}
	}
	if r.err != nil || r.pos != len(packet) {
		t.Fatal("incumbent trailing or malformed compiled bytes")
	}
	return out
}

func TestDF8DetachedTapeExactTransfer(t *testing.T) {
	root := os.Getenv("ZEROS3_DF8_DEVELOPMENT")
	if root == "" {
		t.Skip("requires pinned Lua archives")
	}
	var objects []df0Object
	var input []df8Compressed
	for i, f := range df8Fixtures(t, "development")["lua"][:2] {
		raw, off, stream := f.read(t, root)
		objects = append(objects, df0Object{key: fmt.Sprintf("version/%02d", i), raw: raw})
		input = append(input, df8Compressed{raw, off, stream})
	}
	l := newAuthLab(t)
	mustOK(t, l.s.ensureFeature(agFeature))
	for _, o := range objects {
		l.put(o.key, o.raw)
	}
	target := objects[1]
	native := []detachedDeflateInput{{manifest: l.man(objects[0].key), wire: input[0].wire},
		{manifest: l.man(target.key), wire: input[1].wire}}
	candidates, err := prepareDetachedDeflate(t.Context(), native)
	mustOK(t, err)
	c := candidates[1]
	df8AssertDetached(t, l, objects, c)
	mustOK(t, l.s.stageCompiledAuthority(t.Context(), c, 0))
	record := &authRecord{SHA: c.root.ObjSHA, Size: c.root.ObjSize, Gen: 1, Form: authFormRep, Root: c.root}
	_, _, err = l.s.authProveContext(t.Context(), record, nil, 0)
	mustOK(t, err)
	mustOK(t, l.s.authPublish(record))
	dst := newAuthLab(t)
	var transfer bytes.Buffer
	mustOK(t, l.s.ExportAuthorityClosure(record.SHA, &transfer))
	mustOK(t, dst.s.ImportAuthorityClosure(&transfer))
	_, _, err = dst.s.authProveContext(t.Context(), mustLoad(t, dst.s, record.SHA), nil, 0)
	mustOK(t, err)
	layout, err := l.s.repClosureOf(record.Root)
	mustOK(t, err)
	rr, err := unmarshalRep(c.records[c.root.Rep], repProdLimits)
	mustOK(t, err)
	parsed, err := parseDeflateTranslate(rr.Recipe)
	mustOK(t, err)
	if len(parsed.index.Sources) < 3 {
		t.Fatal("fixture did not transfer an independent decision page")
	}
	wanted := parsed.index.Sources[1]
	fault := map[string]bool{hex.EncodeToString(wanted[:]): true}
	graph, err := l.s.discoverAuthorityRepair(t.Context(), "b", fault, scopedRepairMaxGraphWork)
	mustOK(t, err)
	if len(layout.chunks) < 2 || len(graph.candidates) != 1 {
		t.Fatalf("detached records failed existing discovery: %d closure chunks, %d repair candidates", len(layout.chunks), len(graph.candidates))
	}
	if binary := os.Getenv("ZEROS3_DF8_OLD_READER"); binary != "" {
		_, err = l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
		mustOK(t, err)
		l.close()
		out, stderr, exit := runZeros3CLI(t, binary, "verify", "-deep", "-store", l.dir)
		if exit != 0 {
			t.Fatalf("previous reader failed detached exact proof: %d %s %s", exit, out, stderr)
		}
		df0Log(t, "DF8_OLD_READER", map[string]any{"status": exit, "detached_graph": true})
	}
}
