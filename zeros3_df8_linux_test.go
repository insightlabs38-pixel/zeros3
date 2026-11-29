//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"maps"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type df8Fixture struct {
	family, name, wire, plain string
}

func df8Fixtures(t *testing.T, split string) map[string][]df8Fixture {
	t.Helper()
	raw, err := os.ReadFile("testing-harnesses/deep-frontier/DF8/fixtures.tsv")
	mustOK(t, err)
	out := make(map[string][]df8Fixture)
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		p := strings.Split(line, "\t")
		if len(p) != 7 {
			t.Fatal("invalid DF8 fixture manifest")
		}
		if p[0] == split {
			out[p[1]] = append(out[p[1]], df8Fixture{p[1], p[2], p[5], p[6]})
		}
	}
	return out
}

func (f df8Fixture) original(t *testing.T, root string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, f.name))
	mustOK(t, err)
	wire := sha256.Sum256(raw)
	if hex.EncodeToString(wire[:]) != f.wire {
		t.Fatalf("wrong wire for %s", f.name)
	}
	return raw
}

func (f df8Fixture) read(t *testing.T, root string) ([]byte, int, *repDFStream) {
	t.Helper()
	raw := f.original(t, root)
	start, st, err := splitTranslationGzip(raw)
	mustOK(t, err)
	f.prove(t, raw, start, st)
	return raw, start, st
}

func (f df8Fixture) prove(t *testing.T, raw []byte, start int, st *repDFStream) {
	t.Helper()
	plain := sha256.Sum256(st.Plain)
	if hex.EncodeToString(plain[:]) != f.plain {
		t.Fatalf("native parser disagrees with independent inflate for %s", f.name)
	}
	var out bytes.Buffer
	out.Grow(len(raw))
	out.Write(raw[:start])
	w := repDFNewStreamWriter(&out)
	for _, block := range st.Blocks {
		if w.BitPos() != block.StartBit {
			t.Fatalf("invalid native block start in %s", f.name)
		}
		mustOK(t, w.Begin(&block))
		if block.Kind == repDFStored {
			mustOK(t, w.Stored(&block, st.Plain[block.PlainOff:block.PlainOff+block.PlainLen]))
		} else {
			for _, token := range block.Tokens {
				mustOK(t, translateWriteToken(w, token))
			}
			mustOK(t, w.End())
		}
		if w.BitPos() != block.EndBit {
			t.Fatalf("invalid native block extent in %s", f.name)
		}
	}
	mustOK(t, w.Finish(st.TailPadBits, st.TailPadLen))
	out.Write(raw[start+st.Consumed:])
	if !bytes.Equal(out.Bytes(), raw) {
		t.Fatalf("native token replay differs for %s", f.name)
	}
	st.Plain = nil
}

const df8ShapeMask = (1 << 14) - 1

func df8Shape(t repDFToken) uint32 { return uint32(t) & df8ShapeMask }

func df8NumericShape(t repDFToken) uint32 {
	if t.IsLiteral() {
		return uint32(t)
	}
	return 256 + uint32(t.Length()-3)
}

func df8Exact(t repDFToken) uint32 { return uint32(t) }

type df8Span struct{ begin, end int }

// A bounded content-dependent split over the trailing eight decisions.
// A forced maximum may shift a boundary even in equal substrings.
func df8Spans[T any](seq []T, avg int, key func(T) uint32) []df8Span {
	var out []df8Span
	var rolling uint64
	var at int
	for i, v := range seq {
		rolling = (rolling << 8) + uint64(byte(dwDcore_mix64(uint64(key(v))+0xa0761d6478bd642f)))
		n := i + 1 - at
		if n >= max(8, avg/4) && (n >= avg*4 || dwDcore_mix64(rolling)&uint64(avg-1) == 0) {
			out = append(out, df8Span{at, i + 1})
			at = i + 1
		}
	}
	if at < len(seq) {
		out = append(out, df8Span{at, len(seq)})
	}
	return out
}

func df8TokenBytes(tokens []repDFToken, project func(repDFToken) uint32) []byte {
	data := make([]byte, 0, 2*len(tokens))
	for _, token := range tokens {
		data = binary.AppendUvarint(data, uint64(project(token)))
	}
	return data
}

func df8Distances(tokens []repDFToken) []uint16 {
	var out []uint16
	for _, token := range tokens {
		if !token.IsLiteral() {
			out = append(out, uint16(token.Distance()))
		}
	}
	return out
}

func df8DistancesBytes(tokens []repDFToken) []byte {
	var out []byte
	for _, token := range tokens {
		if !token.IsLiteral() {
			out = binary.AppendUvarint(out, uint64(token.Distance()))
		}
	}
	return out
}

func df8DistanceCorrection(base, target []uint16) ([]byte, int) {
	var out []byte
	var count, prev int
	for i, distance := range target {
		delta := int(distance) - int(base[i])
		if delta == 0 {
			continue
		}
		out = binary.AppendUvarint(out, uint64(i-prev))
		out = binary.AppendVarint(out, int64(delta))
		prev, count = i+1, count+1
	}
	return out, count
}

func df8Entropy(hist []int) float64 {
	var total int
	for _, v := range hist {
		total += v
	}
	var result float64
	for _, v := range hist {
		if v > 0 {
			p := float64(v) / float64(total)
			result -= p * math.Log2(p)
		}
	}
	return result
}

type df8Occurrence struct {
	versions  uint16
	uses      int
	decisions int
}

type df8Projection struct {
	name string
	fn   func(repDFToken) uint32
}

func df8Coverage(t *testing.T, family string, versions []*repDFStream, avg int, cut func(repDFToken) uint32) {
	t.Helper()
	projections := []df8Projection{{"full", df8Exact}, {"typed-shape", df8Shape}, {"numeric-shape", df8NumericShape}}
	tables := make([]map[[32]byte]df8Occurrence, len(projections))
	for i := range tables {
		tables[i] = make(map[[32]byte]df8Occurrence)
	}
	var total int
	for v, version := range versions {
		for _, b := range version.Blocks {
			for _, span := range df8Spans(b.Tokens, avg, cut) {
				tokens := b.Tokens[span.begin:span.end]
				total += len(tokens)
				for i, p := range projections {
					key := sha256.Sum256(df8TokenBytes(tokens, p.fn))
					o := tables[i][key]
					o.versions |= 1 << v
					o.uses++
					o.decisions = len(tokens)
					tables[i][key] = o
				}
			}
		}
	}
	for i, p := range projections {
		supported := make([]int, len(versions)+1)
		for _, o := range tables[i] {
			for n := 1; n <= len(versions); n++ {
				if bits.OnesCount16(o.versions) >= n {
					supported[n] += o.decisions * o.uses
				}
			}
		}
		df0Log(t, "DF8_COVERAGE", map[string]any{"family": family, "versions": len(versions),
			"mean_boundary": avg, "projection": p.name, "distinct": len(tables[i]), "total": total,
			"decisions_with_min_version_support": supported})
	}
}

func df8AnalyzeObject(t *testing.T, fixture df8Fixture, raw []byte, gzipHead int, st *repDFStream) {
	t.Helper()
	var dynBits, codeBits, literalBits, lengthBits, distanceBits, eobBits int64
	var nStored, nFixed, nDynamic, storedBits, alternate258, default258, literals, matches int
	literalCounts, lengthCounts, distanceCounts := make([]int, 256), make([]int, 259), make([]int, 32769)
	var fullCost, splitCost int64
	for _, b := range st.Blocks {
		if b.Kind == repDFStored {
			nStored++
			storedBits += int(b.EndBit - b.StartBit)
			continue
		}
		if b.Kind == repDFDynamic {
			nDynamic++
			dynBits += int64(b.HeaderBits)
		} else {
			nFixed++
		}
		lens, dlens := translateTokenLengths(b)
		eobBits += int64(lens[256])
		for _, token := range b.Tokens {
			if token.IsLiteral() {
				literalCounts[token.Sym()]++
				literals++
				literalBits += int64(lens[token.Sym()])
				continue
			}
			matches++
			d := token.Distance()
			n := token.Length()
			lengthCounts[n]++
			distanceCounts[d]++
			if n == 258 {
				if token.Sym() == 285 {
					default258++
				} else {
					alternate258++
				}
			}
			sym, dc := token.Sym(), token.DistCode()
			lengthBits += int64(lens[sym] + repDFlenExtra[sym-257])
			codeBits += int64(dlens[dc])
			distanceBits += int64(repDFdistExtr[dc])
		}
		fullCost += packPriceLen(df8TokenBytes(b.Tokens, df8Exact))
		splitCost += packPriceLen(df8TokenBytes(b.Tokens, df8Shape)) + packPriceLen(df8DistancesBytes(b.Tokens))
	}
	wireBits := int64(len(raw)) * 8
	structure := int64((gzipHead+8)*8) + int64(st.TailPadLen) + int64(storedBits) + int64(3*(nFixed+nDynamic)) + dynBits + eobBits
	if got := structure + literalBits + lengthBits + codeBits + distanceBits; got != wireBits {
		t.Fatalf("bit costs for %s: %d != %d", fixture.name, got, wireBits)
	}
	df0Log(t, "DF8_OBJECT", map[string]any{"family": fixture.family, "name": fixture.name,
		"wire_bytes": len(raw), "stored_blocks": nStored, "fixed_blocks": nFixed, "dynamic_blocks": nDynamic,
		"alternate_length258": alternate258, "canonical_length258": default258, "literals": literals, "matches": matches,
		"literal_bits": literalBits, "length_bits": lengthBits, "distance_code_bits": codeBits, "distance_extra_bits": distanceBits,
		"dynamic_description_bits": dynBits, "block_other_and_envelope_bits": structure - dynBits,
		"literal_entropy_per_literal": df8Entropy(literalCounts), "length_entropy_per_match": df8Entropy(lengthCounts),
		"numeric_distance_entropy_per_match": df8Entropy(distanceCounts), "packed_full_tape": fullCost,
		"packed_factor_tapes": splitCost})
}

func TestDF8DevelopmentCharacterization(t *testing.T) {
	root := os.Getenv("ZEROS3_DF8_DEVELOPMENT")
	if root == "" {
		t.Skip("requires pinned curl and Lua archives")
	}
	meta := df8Fixtures(t, "development")
	for _, family := range slices.Sorted(maps.Keys(meta)) {
		t.Run(family, func(t *testing.T) {
			var versions []*repDFStream
			for _, f := range meta[family] {
				raw, gzipHead, st := f.read(t, root)
				df8AnalyzeObject(t, f, raw, gzipHead, st)
				versions = append(versions, st)
			}
			for _, avg := range []int{32, 128, 512} {
				df8Coverage(t, family, versions, avg, df8Shape)
			}
		})
	}
}

// Diagnose whether the whole-block restart constraint is responsible
// for the narrow phrase portfolio. Stored blocks stay as hard splits,
// and concatenation never crosses a gzip member or an object.
func TestDF8CrossBlockSensitivity(t *testing.T) {
	split, root := "development", os.Getenv("ZEROS3_DF8_DEVELOPMENT")
	if confirm := os.Getenv("ZEROS3_DF8_CONFIRMATION"); confirm != "" {
		split, root = "confirmation", confirm
	}
	if root == "" {
		t.Skip("requires pinned DF8 inputs")
	}
	meta := df8Fixtures(t, split)
	for _, family := range slices.Sorted(maps.Keys(meta)) {
		t.Run(family, func(t *testing.T) {
			var blocks, members []*repDFStream
			for _, f := range meta[family] {
				wire := f.original(t, root)
				start, parsed, err := splitTranslationGzip(wire)
				if errors.Is(err, repDFErrLimit) {
					continue
				}
				mustOK(t, err)
				f.prove(t, wire, start, parsed)
				joined := &repDFStream{}
				var sequence []repDFToken
				for _, b := range parsed.Blocks {
					if b.Kind == repDFStored {
						if len(sequence) > 0 {
							joined.Blocks = append(joined.Blocks, repDFBlock{Tokens: sequence})
							sequence = nil
						}
					} else {
						sequence = append(sequence, b.Tokens...)
					}
				}
				if len(sequence) > 0 {
					joined.Blocks = append(joined.Blocks, repDFBlock{Tokens: sequence})
				}
				blocks = append(blocks, parsed)
				members = append(members, joined)
			}
			if len(members) < 2 {
				t.Skip("only one release within the existing token cap")
			}
			for _, width := range []int{32, 128, 512} {
				df8Coverage(t, family+"-blocks", blocks, width, df8Shape)
				df8Coverage(t, family+"-member", members, width, df8Shape)
			}
		})
	}
}
