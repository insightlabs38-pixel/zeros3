//go:build linux

package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"slices"
	"sort"
	"syscall"
	"testing"
)

const df2CorrectionMax = (1 << 18) - 1

type df2ProgramCost struct {
	RunHeaders, LiteralBytes, CorrectionBytes, Corrections, CoveredTokens int
}

// Change only the correction representation. For each match, retain a sparse
// stream of (gap, value) and a separate run-local predictor for the last
// correction. The inverse returns the original canonical GF7 program.
func df2Corrections(data []byte, tokens int, form string, inverse bool, source []repDFToken) ([]byte, df2ProgramCost, error) {
	if tokens < 1 || tokens > 1<<20 {
		return nil, df2ProgramCost{}, errDeflateTranslate
	}
	c := repWireReader{b: data}
	var result []byte
	var cost df2ProgramCost
	for tokens > 0 {
		start := c.pos
		run := int(c.uv(uint64(tokens*2 + 1)))
		count := run >> 1
		if count < 1 || c.err != nil {
			return nil, cost, errDeflateTranslate
		}
		tokens -= count
		if run&1 != 0 {
			c.uv(4095)
			c.uv(bitPatchMaxObject * 8)
			c.uv(4 << 20)
		}
		cost.RunHeaders += c.pos - start
		result = append(result, c.b[start:c.pos]...)
		start = c.pos
		switch {
		case run&1 == 0:
			for range count {
				c.uv(1<<32 - 1)
			}
			cost.LiteralBytes += c.pos - start
			result = append(result, c.b[start:c.pos]...)
		case inverse:
			n := int(c.uv(uint64(count)))
			pred := uint64(0)
			previousDistanceDelta := int64(0)
			left := count
			for range n {
				if c.err != nil || left <= 0 {
					return nil, cost, errDeflateTranslate
				}
				gap := int(c.uv(uint64(left - 1)))
				value := c.uv(df2CorrectionMax)
				if form == "predict" {
					value ^= pred
					pred = value
				}
				if form == "relative" && c.err == nil {
					if len(source) < count {
						return nil, cost, errDeflateTranslate
					}
					token := source[count-left+gap]
					delta := int64(value>>1) ^ -int64(value&1)
					delta += previousDistanceDelta
					previousDistanceDelta = delta
					if token.IsLiteral() || int64(token.Distance())+delta < 1 || int64(token.Distance())+delta > 32768 {
						return nil, cost, errDeflateTranslate
					}
					distance := token.Distance() + int(delta)
					code := sort.Search(len(repDFdistBase), func(i int) bool { return repDFdistBase[i] > distance }) - 1
					target := repDFMatch(token.Sym(), token.LenExtra(), code, uint32(distance-repDFdistBase[code]))
					value = uint64(uint32(token^target) >> 14)
				}
				if c.err != nil || value == 0 {
					return nil, cost, errDeflateTranslate
				}
				result = append(result, make([]byte, gap)...)
				result = binary.AppendUvarint(result, value)
				left -= gap + 1
			}
			result = append(result, make([]byte, left)...)
		default:
			cost.CoveredTokens += count
			gap, nonzero := 0, 0
			var events []byte
			pred := uint64(0)
			previousDistanceDelta := int64(0)
			for j := range count {
				value := c.uv(df2CorrectionMax)
				if value == 0 {
					gap++
					continue
				}
				nonzero++
				events = binary.AppendUvarint(events, uint64(gap))
				gap = 0
				if form == "predict" {
					value, pred = value^pred, value
				}
				if form == "relative" {
					if len(source) < count {
						return nil, cost, errDeflateTranslate
					}
					token := source[j]
					target := token ^ repDFToken(value<<14)
					if token.IsLiteral() || target.DistCode() > 29 {
						return nil, cost, errDeflateTranslate
					}
					delta := int64(target.Distance() - token.Distance())
					change := delta - previousDistanceDelta
					previousDistanceDelta = delta
					value = uint64(change<<1) ^ uint64(change>>63)
				}
				events = binary.AppendUvarint(events, value)
			}
			cost.CorrectionBytes += c.pos - start
			cost.Corrections += nonzero
			result = binary.AppendUvarint(result, uint64(nonzero))
			result = append(result, events...)
		}
		if c.err != nil {
			return nil, cost, errDeflateTranslate
		}
		if form == "relative" && run&1 != 0 {
			if len(source) < count {
				return nil, cost, errDeflateTranslate
			}
			source = source[count:]
		}
	}
	if c.pos != len(c.b) {
		return nil, cost, errDeflateTranslate
	}
	return result, cost, nil
}

func df2SourceTokens(t *testing.T, packet df2Packet, tables []translateSourceBlock, load func(int, int) ([]byte, error)) []repDFToken {
	t.Helper()
	c := repWireReader{b: packet.data}
	var tokens []repDFToken
	for left := packet.frame.Header.NTokens; left > 0; {
		run := int(c.uv(uint64(left*2 + 1)))
		count := run >> 1
		if count < 1 || c.err != nil {
			t.Fatal("invalid compiler run")
		}
		left -= count
		if run&1 == 0 {
			for range count {
				c.uv(1<<32 - 1)
			}
			continue
		}
		index := int(c.uv(uint64(len(tables) - 1)))
		off := int(c.uv(bitPatchMaxObject * 8))
		bits := int(c.uv(4 << 20))
		if c.err != nil || len(tables) == 0 {
			t.Fatal("invalid compiler source reference")
		}
		l, lOK := repDFbuildDecoder(tables[index].Lit)
		d, dOK := repDFbuildDecoder(tables[index].Dist)
		if !lOK || !dOK {
			t.Fatal("invalid compiler Huffman tables")
		}
		raw, err := load(off/8, (off+bits+7)/8-off/8)
		mustOK(t, err)
		r := repDFbitReader{data: raw}
		_, err = r.bits(uint(off % 8))
		mustOK(t, err)
		for range count {
			tok, err := translateNext(&r, l, d)
			mustOK(t, err)
			tokens = append(tokens, tok)
			c.uv(df2CorrectionMax)
		}
		if r.bitPos() != int64(off%8+bits) {
			t.Fatal("invalid compiler source span")
		}
	}
	if c.err != nil || c.pos != len(c.b) {
		t.Fatal("invalid compiler packed program")
	}
	return tokens
}

type df2Packet struct {
	data  []byte
	frame translateFrame
}

func df2Packets(t *testing.T, base, target []byte, mode string) ([]df2Packet, []byte, *deflateTranslatePlan) {
	t.Helper()
	data := make(map[[32]byte][]byte)
	var basis []repMember
	for at := 0; at < len(base); at += 64 << 10 {
		piece := base[at:min(at+64<<10, len(base))]
		basis = append(basis, repMember{Role: repStored, SHA: sha256.Sum256(piece), Size: int64(len(piece))})
	}
	index, _, _ := gf7Compile(t, base, target, mode, basis, func(program []byte) [32]byte {
		id := sha256.Sum256(program)
		data[id] = program
		return id
	})
	p, err := parseDeflateTranslate(index)
	mustOK(t, err)
	var packets []df2Packet
	for _, f := range p.index.Frames {
		packets = append(packets, df2Packet{data[f.Program], f})
	}
	return packets, index, p
}

func df2FilePack(t *testing.T, rows [][]byte) (int64, int64, int64) {
	t.Helper()
	l := newAuthLab(t)
	b, err := l.s.newPackBuilder(tierHot, newCompressor(true), len(rows))
	mustOK(t, err)
	defer b.Abort()
	seen := make(map[[32]byte]bool)
	for _, row := range rows {
		if len(row) <= repDirectMax {
			if len(row) > 0 {
				gf2AddPackRecord(b, seen, row)
			}
			continue
		}
		// Oversized standalone control blobs need a digest directory just
		// like any other multi-record result. Charge it in the same pack.
		sum := sha256.Sum256(row)
		directory := append([]byte{1}, sum[:]...)
		for at := 0; at < len(row); at += 64 << 10 {
			piece := row[at:min(len(row), at+64<<10)]
			id := gf2AddPackRecord(b, seen, piece)
			directory = append(directory, id[:]...)
			directory = binary.AppendUvarint(directory, uint64(len(piece)))
		}
		gf2AddPackRecord(b, seen, directory)
	}
	path, entries, err := b.Finish()
	mustOK(t, err)
	defer os.Remove(path)
	fi, err := os.Stat(path)
	mustOK(t, err)
	var payload int64
	for _, e := range entries {
		payload += int64(e.stored)
	}
	return fi.Sys().(*syscall.Stat_t).Blocks * 512, fi.Size(), payload
}

func df2PacketDictionary(t *testing.T, input, basis []byte) []byte {
	t.Helper()
	dict := basis[max(0, len(basis)-(32<<10)):]
	var out bytes.Buffer
	w, err := flate.NewWriterDict(&out, 6, dict)
	mustOK(t, err)
	_, err = w.Write(input)
	mustOK(t, err)
	mustOK(t, w.Close())
	r := flate.NewReaderDict(bytes.NewReader(out.Bytes()), dict)
	got, err := io.ReadAll(io.LimitReader(r, int64(len(input))+1))
	mustOK(t, err)
	mustOK(t, r.Close())
	if !bytes.Equal(got, input) {
		t.Fatal("dictionary changed the program")
	}
	id := sha256.Sum256(basis)
	packet := append([]byte{1}, id[:]...)
	packet = binary.AppendUvarint(packet, uint64(len(input)))
	return append(packet, out.Bytes()...)
}

func df2DictionaryCandidates(input []byte, index int, previous []df2Packet, sketches [][]uint64) []int {
	var candidates []int
	for k := max(0, index-1); k < min(len(previous), index+2); k++ {
		if !previous[k].frame.Raw {
			candidates = append(candidates, k)
		}
	}
	if len(previous) == 0 {
		return candidates
	}
	type match struct{ index, hits int }
	var ranked []match
	features := authFeatures(input, 8)
	for i, sketch := range sketches {
		if slices.Contains(candidates, i) {
			continue
		}
		hits := 0
		for _, f := range features {
			if _, ok := slices.BinarySearch(sketch, f); ok {
				hits++
			}
		}
		if hits > 0 {
			ranked = append(ranked, match{i, hits})
		}
	}
	slices.SortStableFunc(ranked, func(a, b match) int { return b.hits - a.hits })
	for _, m := range ranked[:min(2, len(ranked))] {
		candidates = append(candidates, m.index)
	}
	return candidates
}

func df2PanelIndex(t *testing.T, plan *deflateTranslatePlan, records [][]byte) []byte {
	t.Helper()
	idx := plan.index
	idx.Frames = slices.Clone(idx.Frames)
	for i, frame := range idx.Frames {
		frame.Program = sha256.Sum256(records[i])
		idx.Frames[i] = frame
	}
	data, err := json.Marshal(idx)
	mustOK(t, err)
	wire := append(binary.LittleEndian.AppendUint32(nil, uint32(plan.baseOffset)), plan.mode)
	return append(wire, xdDeflate(data, packPriceLevel)...)
}

func df2RunProgramPanel(t *testing.T, family string, objects []df0Object) {
	t.Helper()
	for _, anchor := range []string{"adjacent", "oldest"} {
		if anchor == "oldest" && len(objects) == 2 {
			continue
		}
		var previous []df2Packet
		var sketches [][]uint64
		var independentHistory, sharedHistory, admittedHistory [][]byte
		retained := make(map[[32]byte]bool)
		for i := 1; i < len(objects); i++ {
			baseIndex := i - 1
			if anchor == "oldest" {
				baseIndex = 0
			}
			base, target := objects[baseIndex].raw, objects[i].raw
			packets, index, plan := df2Packets(t, base, target, "distance-corrected")
			exact, indexExact, _ := df2Packets(t, base, target, "exact")
			program := map[string][][]byte{"incumbent": {index}, "sparse": {index}, "predict": {index}, "relative": {index}, "share": {index}, "share-closure": {index}, "exact-distance": {indexExact}, "hybrid": {index}}
			var rawBlocks, rawBytes, bits, headers, dependencyBytes, referenced, hybridFrames, admitted int
			var admittedRows [][]byte
			dependencies := make(map[[32]byte][]byte)
			cost := df2ProgramCost{}
			load := func(off, n int) ([]byte, error) { return base[plan.baseOffset+off : plan.baseOffset+off+n], nil }
			bitCfg := gf2MatchConfig{alignments: 8, stride: 8, minimum: 12, extendBack: true, relative: true}
			bitIndex := gf2IndexSource(base, bitCfg)
			for j, p := range packets {
				want := gf7RawBlock(target[plan.index.HeaderLen:len(target)-8], p.frame.Start, p.frame.End)
				var patch []byte
				for off := 0; off < len(want); off += bitPatchFrameSize {
					piece := want[off:min(off+bitPatchFrameSize, len(want))]
					wire, _ := gf2FrameProgram(base, piece, bitIndex, bitCfg)
					loadBits := func(at, n int) ([]byte, error) { return base[at : at+n], nil }
					got, err := bitPatchApplyFrame(wire, len(piece), len(base), loadBits)
					mustOK(t, err)
					if !bytes.Equal(got, piece) {
						t.Fatal("bit-span mode changed compressed bits")
					}
					patch = gf2Field(patch, wire)
				}
				patch = append([]byte{1}, patch...)
				patchPrice := packPriceLen(patch)
				old := append([]byte{0}, p.data...)
				if patchPrice < packPriceLen(old) {
					program["hybrid"] = append(program["hybrid"], patch)
					hybridFrames++
				} else {
					program["hybrid"] = append(program["hybrid"], old)
				}
				program["incumbent"] = append(program["incumbent"], p.data)
				bits += p.frame.End - p.frame.Start
				if p.frame.Raw {
					rawBlocks++
					rawBytes += len(p.data)
					admittedRows = append(admittedRows, p.data)
					for _, mode := range []string{"sparse", "predict", "relative", "share", "share-closure"} {
						program[mode] = append(program[mode], p.data)
					}
					continue
				}
				headers += len(repIRencodeBlockMeta(nil, &p.frame.Header, 0))
				source := df2SourceTokens(t, p, plan.index.SourceTables, load)
				for _, mode := range []string{"sparse", "predict", "relative"} {
					encoded, work, err := df2Corrections(p.data, p.frame.Header.NTokens, mode, false, source)
					mustOK(t, err)
					decoded, _, err := df2Corrections(encoded, p.frame.Header.NTokens, mode, true, source)
					mustOK(t, err)
					if !bytes.Equal(decoded, p.data) {
						t.Fatal("correction transform changed incumbent program")
					}
					got, err := translateReplayFrame(decoded, p.frame, plan.index.SourceTables, load, true)
					mustOK(t, err)
					if !bytes.Equal(got, want) {
						t.Fatal("replayed compressed frame differs")
					}
					if mode == "sparse" {
						cost.RunHeaders += work.RunHeaders
						cost.LiteralBytes += work.LiteralBytes
						cost.CoveredTokens += work.CoveredTokens
						cost.Corrections += work.Corrections
						cost.CorrectionBytes += work.CorrectionBytes
					}
					// One byte for an explicit per-frame encoding discriminator.
					encoded = append([]byte{1}, encoded...)
					original := append([]byte{0}, p.data...)
					if packPriceLen(encoded) >= packPriceLen(original) {
						encoded = original
					}
					program[mode] = append(program[mode], encoded)
				}
				residual := append([]byte{0}, p.data...)
				admittedPacket := residual
				direct := packPriceLen(residual)
				admittedPrice := direct
				var parent []byte
				for _, k := range df2DictionaryCandidates(p.data, j, previous, sketches) {
					candidate := df2PacketDictionary(t, p.data, previous[k].data)
					price := packPriceLen(candidate)
					if price < packPriceLen(residual) {
						residual, parent = candidate, previous[k].data
					}
					// Only dictionaries already retained as independently usable
					// packets can be free. No additional graph edge is hidden.
					if retained[sha256.Sum256(previous[k].data)] && price < admittedPrice {
						admittedPrice, admittedPacket = price, candidate
					}
				}
				if admittedPrice < direct {
					admitted++
					admittedRows = append(admittedRows, admittedPacket)
				} else {
					retained[sha256.Sum256(p.data)] = true
					// Leave the independent packet's exact digest available to later targets.
					admittedRows = append(admittedRows, p.data)
				}
				if parent != nil {
					referenced++
					dependencies[sha256.Sum256(parent)] = parent
				}
				program["share"] = append(program["share"], residual)
				program["share-closure"] = append(program["share-closure"], residual)
			}
			for _, p := range exact {
				program["exact-distance"] = append(program["exact-distance"], p.data)
			}
			ids := make([][32]byte, 0, len(dependencies))
			for id := range dependencies {
				ids = append(ids, id)
			}
			slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
			for _, id := range ids {
				parent := dependencies[id]
				dependencyBytes += len(parent)
				program["share-closure"] = append(program["share-closure"], parent)
			}
			for _, mode := range []string{"sparse", "predict", "relative", "share", "share-closure", "hybrid"} {
				program[mode][0] = df2PanelIndex(t, plan, program[mode][1:])
			}
			admittedHistory = append(admittedHistory, df2PanelIndex(t, plan, admittedRows))
			admittedHistory = append(admittedHistory, admittedRows...)
			sizes := make(map[string][3]int64)
			for _, mode := range []string{"incumbent", "sparse", "predict", "relative", "share", "share-closure", "exact-distance", "hybrid"} {
				allocated, file, payload := df2FilePack(t, program[mode])
				sizes[mode] = [3]int64{allocated, file, payload}
			}
			independentHistory = append(independentHistory, program["incumbent"]...)
			sharedHistory = append(sharedHistory, program["share-closure"]...)
			sizes["history-incumbent"] = df2PackNumbers(t, independentHistory)
			sizes["history-shared"] = df2PackNumbers(t, sharedHistory)
			sizes["history-share-admission"] = df2PackNumbers(t, admittedHistory)
			df0Log(t, "DF2PROGRAM", map[string]any{"family": family, "target": i, "anchor": anchor, "basis": baseIndex,
				"bits": bits, "raw_frames": rawBlocks, "raw_frame_bytes": rawBytes, "frames": len(packets), "uncompressed_header_metadata": headers, "index_wire": len(index),
				"program": cost, "packs_allocated_file_payload": sizes, "shared_parent_records": len(ids), "shared_parent_logical_bytes": dependencyBytes, "shared_frames": referenced, "hybrid_frames": hybridFrames, "admitted_shared_frames": admitted})
			previous = packets
			sketches = make([][]uint64, len(packets))
			for j, p := range packets {
				if !p.frame.Raw {
					sketches[j] = authFeatures(p.data, 8)
				}
			}
		}
	}
}

func TestDF2ProgramPanel(t *testing.T) {
	root := os.Getenv("ZEROS3_DF0_INPUT")
	typescript := os.Getenv("ZEROS3_DF2_TYPESCRIPT")
	if root == "" || typescript == "" {
		t.Skip("requires pinned DF0 fixture roots")
	}
	t.Run("curl", func(t *testing.T) {
		df2RunProgramPanel(t, "curl", df2Inputs(t, "curl", root, "curl-8.10.0.tar.gz", "curl-8.10.1.tar.gz", "curl-8.11.0.tar.gz", "curl-8.11.1.tar.gz"))
	})
	t.Run("typescript", func(t *testing.T) {
		df2RunProgramPanel(t, "typescript", df2Inputs(t, "typescript", typescript, "1/package.tgz", "2/package.tgz"))
	})
}

func TestDF2Corrections(t *testing.T) {
	const tokens = 7
	program := []byte{15, 0, 0, 32, 0, 0, 73, 73, 0, 0, 120}
	for _, mode := range []string{"sparse", "predict"} {
		t.Run(mode, func(t *testing.T) {
			encoded, _, err := df2Corrections(program, tokens, mode, false, nil)
			mustOK(t, err)
			decoded, _, err := df2Corrections(encoded, tokens, mode, true, nil)
			mustOK(t, err)
			if !bytes.Equal(decoded, program) {
				t.Fatal("program differs")
			}
			for n := range len(encoded) {
				if _, _, err := df2Corrections(encoded[:n], tokens, mode, true, nil); err == nil {
					t.Fatalf("accepted truncation at %d", n)
				}
			}
			for _, invalid := range [][]byte{{0}, {15, 0, 0, 32, 8}, {15, 0, 0, 32, 2, 6, 1}, {15, 0, 0, 32, 1, 0, 0}, append(slices.Clone(encoded), 0)} {
				if _, _, err := df2Corrections(invalid, tokens, mode, true, nil); err == nil {
					t.Fatalf("accepted invalid program %x", invalid)
				}
			}
		})
	}
}
