//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"slices"
	"testing"
	"time"
)

type df6UnitPosition struct{ unit, seq int }

func df6ExplicitTuples(t *testing.T, p df6Parsed) [][]repZSseqRec {
	t.Helper()
	tapes := make([][]repZSseqRec, 0, len(p.result.UnitSizes))
	for _, f := range p.result.Skeleton.Frames {
		for _, b := range f.Blocks {
			if !b.HasUnit() {
				continue
			}
			if b.Type == repZSBlockFallback || b.Model {
				t.Fatal("fields candidate requires an explicit verified decision unit")
			}
			r := bytes.NewReader(p.unit(len(tapes)))
			sequences, err := repZSreadTriples(r, int(b.NSeq))
			mustOK(t, err)
			if r.Len() != 0 {
				t.Fatal("unconsumed explicit sequence decisions")
			}
			tapes = append(tapes, sequences)
		}
	}
	return tapes
}

func df6SequenceAnchor(tapes []repZSseqRec, at int, offset bool) uint64 {
	var h uint64
	for _, x := range tapes[at : at+3] {
		value := uint64(x.ll)<<32 | uint64(x.ml)
		if offset {
			value = xdMix(value ^ uint64(x.of)*0x9e3779b97f4a7c15)
		}
		h = xdMix(h ^ value*0x94d049bb133111eb)
	}
	return h
}

func df6DecisionIndex(basis [][]repZSseqRec, offset bool) map[uint64][]df6UnitPosition {
	index := make(map[uint64][]df6UnitPosition)
	for k, pre := range basis {
		for j := 0; j+3 <= len(pre); j++ {
			key := df6SequenceAnchor(pre, j, offset)
			positions := index[key]
			pos := df6UnitPosition{k, j}
			if len(positions) < 4 {
				index[key] = append(positions, pos)
			} else {
				positions[3] = pos
			}
		}
	}
	return index
}

func df6AppendDecision(out []byte, tok repZSseqRec) []byte {
	out = binary.AppendUvarint(out, uint64(tok.ll))
	out = binary.AppendUvarint(out, uint64(tok.ml-3))
	return binary.AppendUvarint(out, uint64(tok.of))
}

func df6VarintSize(n uint64) int {
	var buf [10]byte
	return binary.PutUvarint(buf[:], n)
}

func df6EncodeUnit(basis [][]repZSseqRec, index map[uint64][]df6UnitPosition, target []repZSseqRec, correctOffsets bool) ([]byte, int, int) {
	var out []byte
	var copied, corrected int
	lit := 0
	emitLiterals := func(end int) {
		if end > lit {
			out = binary.AppendUvarint(out, uint64(end-lit)<<2)
			for _, tok := range target[lit:end] {
				out = df6AppendDecision(out, tok)
			}
		}
	}
	for at := 0; at+3 <= len(target); {
		found := index[df6SequenceAnchor(target, at, !correctOffsets)]
		var bestSource df6UnitPosition
		var bestN, bestSaving int
		var bestResidual []byte
		var bestChanges int
		for _, sp := range found {
			from := basis[sp.unit][sp.seq:]
			var residual []byte
			var rawBytes, lastChange, changes int
			var selectedCount, selectedSaving, selectedChanges, selectedResidualLen int
			for count := 0; count < min(len(from), len(target)-at, 4096); count++ {
				a, b := from[count], target[at+count]
				if a.ll != b.ll || a.ml != b.ml || !correctOffsets && a.of != b.of {
					break
				}
				rawBytes += df6VarintSize(uint64(b.ll)) + df6VarintSize(uint64(b.ml-3)) + df6VarintSize(uint64(b.of))
				if a.of != b.of {
					residual = binary.AppendUvarint(residual, uint64(count-lastChange))
					residual = binary.AppendVarint(residual, int64(b.of)-int64(a.of))
					lastChange, changes = count, changes+1
				}
				if count < 2 {
					continue
				}
				cost := df6VarintSize(uint64(count+1)<<2) + df6VarintSize(uint64(sp.unit)) + df6VarintSize(uint64(sp.seq))
				if changes > 0 {
					cost += len(residual) + df6VarintSize(uint64(changes))
				}
				if saving := rawBytes - cost; saving > selectedSaving || saving == selectedSaving && count+1 > selectedCount && saving > 0 {
					selectedCount, selectedSaving, selectedChanges, selectedResidualLen = count+1, saving, changes, len(residual)
				}
			}
			if selectedSaving > bestSaving || selectedSaving == bestSaving && selectedCount > bestN {
				bestN, bestSaving, bestSource, bestChanges = selectedCount, selectedSaving, sp, selectedChanges
				bestResidual = slices.Clone(residual[:selectedResidualLen])
			}
		}
		if bestN == 0 {
			at++
			continue
		}
		emitLiterals(at)
		tag := uint64(1)
		if bestChanges > 0 {
			tag = 2
		}
		out = binary.AppendUvarint(out, uint64(bestN)<<2|tag)
		out = binary.AppendUvarint(out, uint64(bestSource.unit))
		out = binary.AppendUvarint(out, uint64(bestSource.seq))
		if bestChanges > 0 {
			out = binary.AppendUvarint(out, uint64(bestChanges))
			out = append(out, bestResidual...)
		}
		copied += bestN
		corrected += bestChanges
		at += bestN
		lit = at
	}
	emitLiterals(len(target))
	return out, copied, corrected
}

func df6DecodeUnit(basis [][]repZSseqRec, program []byte, expected int) ([]byte, map[int]bool, error) {
	r := bytes.NewReader(program)
	var decisions []repZSseqRec
	used := make(map[int]bool)
	for len(decisions) < expected {
		op, err := repZSreadMinimalUvarint(r)
		if err != nil || op>>2 == 0 || op>>2 > uint64(expected-len(decisions)) {
			return nil, nil, errRepMismatch
		}
		n := int(op >> 2)
		if op&3 == 0 {
			triples, err := repZSreadTriples(r, n)
			if err != nil {
				return nil, nil, err
			}
			decisions = append(decisions, triples...)
			continue
		}
		if op&3 == 3 {
			return nil, nil, errRepMismatch
		}
		u, err := repZSreadMinimalUvarint(r)
		if err != nil || u >= uint64(len(basis)) {
			return nil, nil, errRepMismatch
		}
		pos, err := repZSreadMinimalUvarint(r)
		if err != nil || n > len(basis[u]) || pos > uint64(len(basis[u])-n) {
			return nil, nil, errRepMismatch
		}
		start := len(decisions)
		decisions = append(decisions, basis[u][int(pos):int(pos)+n]...)
		used[int(u)] = true
		if op&3 == 1 {
			continue
		}
		changes, err := repZSreadMinimalUvarint(r)
		if err != nil || changes == 0 || changes > uint64(n) {
			return nil, nil, errRepMismatch
		}
		pos = 0
		for i := uint64(0); i < changes; i++ {
			step, err := repZSreadMinimalUvarint(r)
			if err != nil || step >= uint64(n) || i > 0 && step == 0 || pos+step >= uint64(n) {
				return nil, nil, errRepMismatch
			}
			pos += step
			delta, err := binary.ReadVarint(r)
			if err != nil || delta < -1<<32 || delta > 1<<32 {
				return nil, nil, errRepMismatch
			}
			tok := &decisions[start+int(pos)]
			offset := int64(tok.of) + delta
			if offset < 1 || offset > 1<<32-1 {
				return nil, nil, errRepMismatch
			}
			tok.of = uint32(offset)
		}
	}
	if r.Len() != 0 {
		return nil, nil, errRepMismatch
	}
	var out []byte
	for _, tok := range decisions {
		out = df6AppendDecision(out, tok)
	}
	return out, used, nil
}

func TestDF6NormalizedDecisionResiduals(t *testing.T) {
	root := os.Getenv("ZEROS3_DF6_DEVELOPMENT")
	if root == "" {
		t.Skip("requires DF6 development package archives")
	}
	dev := df6Fixtures(t, "dev")
	for _, family := range []string{"jq", "zstd"} {
		t.Run(family, func(t *testing.T) {
			var exact []df6Parsed
			var modeled []df6Parsed
			var wire [][]byte
			for _, f := range dev[family] {
				raw := f.read(t, root)
				p, err := prepareZstdWindowProjection(t.Context(), raw)
				mustOK(t, err)
				wire = append(wire, p.wire)
				exact = append(exact, df6Parse(t, p.wire, true))
				modeled = append(modeled, df6Parse(t, p.wire, false))
			}
			for _, pair := range [][2]int{{0, 1}, {1, 2}, {0, 2}} {
				source, target := pair[0], pair[1]
				old, current := exact[source], exact[target]
				form := df6ExplicitTuples(t, old)
				recon := df6ExplicitTuples(t, current)
				for _, correct := range []bool{false, true} {
					cpu, start := fb13CPU(), time.Now()
					index := df6DecisionIndex(form, !correct)
					retained := map[int]bool{}
					var budget, baseline, model, sourceBytes, residualBytes int64
					var copied, changed, selected int
					var rebuilt bytes.Buffer
					for i, target := range recon {
						program, count, correction := df6EncodeUnit(form, index, target, correct)
						got, used, err := df6DecodeUnit(form, program, len(target))
						mustOK(t, err)
						if !bytes.Equal(got, current.unit(i)) {
							t.Fatal("normalized program did not reconstruct its entire canonical decision unit")
						}
						rebuilt.Write(got)
						rawPrice := packPriceLen(got)
						sharePrice := packPriceLen(program)
						baseline += rawPrice + packRecordBytes
						model += packPriceLen(modeled[pair[1]].unit(i)) + packRecordBytes
						if sharePrice < rawPrice {
							selected++
							budget += sharePrice + packRecordBytes
							residualBytes += int64(len(program))
							copied += count
							changed += correction
							for j := range used {
								retained[j] = true
							}
						} else {
							budget += rawPrice + packRecordBytes
						}
					}
					for j := range retained {
						sourceBytes += packPriceLen(old.unit(j)) + packRecordBytes
					}
					var replay bytes.Buffer
					_, err := repZSReplay(&replay, current.result.Raw, bytes.NewReader(rebuilt.Bytes()),
						bytes.NewReader(current.plain), repZstdLimits())
					mustOK(t, err)
					if sha256.Sum256(replay.Bytes()) != sha256.Sum256(wire[pair[1]]) {
						t.Fatal("phased reconstruction changed the entropy-coded output")
					}
					df0Log(t, "DF6UNITS", map[string]any{"family": family, "pair": pair, "offset_corrections": correct,
						"parts": len(recon), "parts_selected": selected, "sequences_copied": copied, "offsets_changed": changed,
						"explicit_packed_bytes": baseline, "modeled_packed_bytes": model, "selected_packed_bytes": budget,
						"extra_source_packed_bytes": sourceBytes, "residual_raw_bytes": residualBytes,
						"wall_ns": time.Since(start).Nanoseconds(), "cpu_ns": (fb13CPU() - cpu).Nanoseconds()})
				}
			}
		})
	}
}

// A structural-unit boundary is a maximum, not a requirement that two
// versions' unit starts align. This probe charges the physical records
// and the virtual descriptor to preserve each canonical unit digest.
func df6SplitTape(unit []byte, avg int) [][]byte {
	var parts [][]byte
	var h uint64
	start := 0
	for i, b := range unit {
		h = h<<1 + xdMix(uint64(b)+1)
		n := i + 1 - start
		if n >= avg/3 && (h&uint64(avg-1) == 0 || n >= avg*4) {
			parts = append(parts, unit[start:i+1])
			start, h = i+1, 0
		}
	}
	if start < len(unit) {
		parts = append(parts, unit[start:])
	}
	return parts
}

func TestDF6ModeledUnitChunking(t *testing.T) {
	root := os.Getenv("ZEROS3_DF6_DEVELOPMENT")
	if root == "" {
		t.Skip("requires DF6 development package archives")
	}
	dev := df6Fixtures(t, "dev")
	for _, family := range []string{"jq", "zstd"} {
		var history []df6Parsed
		for _, fixture := range dev[family] {
			raw := fixture.read(t, root)
			proj, err := prepareZstdWindowProjection(t.Context(), raw)
			mustOK(t, err)
			history = append(history, df6Parse(t, proj.wire, false))
		}
		for _, versions := range [][]int{{0, 1, 2}, {1, 2}} {
			for _, avg := range []int{0, 512, 2048, 8192} {
				records := make(map[[32]byte]int64)
				descriptors := make(map[[32]byte]int64)
				var total, duplicateBytes int64
				var ineligible int
				for _, version := range versions {
					stream := history[version]
					for i := range stream.result.UnitSizes {
						unit := stream.unit(i)
						parts := [][]byte{unit}
						if avg > 0 {
							parts = df6SplitTape(unit, avg)
						}
						if len(parts) > 1 {
							desc := &repDesc{Size: int64(len(unit))}
							for _, part := range parts {
								desc.Refs = append(desc.Refs, repChunkRef{SHA: sha256.Sum256(part), Len: uint32(len(part))})
							}
							if desc.validate() != nil {
								ineligible++ // charge the format-extension estimate separately
							}
							meta := desc.appendTo(nil)
							digest := sha256.Sum256(unit)
							descriptors[digest] = int64(len(meta)) + 32
						}
						for _, part := range parts {
							sum := sha256.Sum256(part)
							price := packPriceLen(part) + packRecordBytes
							if old, ok := records[sum]; ok {
								duplicateBytes += old
							} else {
								records[sum] = price
								total += price
							}
						}
					}
				}
				var metadata int64
				for _, cost := range descriptors {
					metadata += cost
				}
				df0Log(t, "DF6UNIT_FRAGMENT", map[string]any{"family": family, "versions": versions, "chunk_average": avg,
					"record_count": len(records), "descriptor_count": len(descriptors), "record_bytes": total,
					"descriptor_bytes": metadata, "sum_packed_plus_metadata": total + metadata, "shared_record_bytes": duplicateBytes,
					"ineligible_in_native_descriptor_layout": ineligible})
			}
		}
	}
}
