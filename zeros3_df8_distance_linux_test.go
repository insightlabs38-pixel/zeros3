//go:build linux

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"maps"
	"math"
	"math/bits"
	"os"
	"slices"
	"testing"
)

// A correction vector has positive progress through match ordinals and
// has no dependency on a source bit phase or source table.
func df8RestoreDistances(base []uint16, corrections []byte) ([]uint16, error) {
	out := slices.Clone(base)
	r := repWireReader{b: corrections}
	at := 0
	for r.pos < len(r.b) {
		if at >= len(out) {
			return nil, errDeflateTranslate
		}
		gap := r.uv(uint64(len(out) - at - 1))
		at += int(gap)
		folded := r.uv((32768 - 1) * 2)
		diff := int64(folded >> 1)
		if folded&1 != 0 {
			diff = ^diff
		}
		if r.err != nil || diff == 0 {
			return nil, errDeflateTranslate
		}
		distance := int64(out[at]) + diff
		if distance < 1 || distance > 32768 {
			return nil, errDeflateTranslate
		}
		out[at] = uint16(distance)
		at++
	}
	return out, nil
}

func TestDF8ExactTokenFactoring(t *testing.T) {
	for code := range repDFdistBase {
		for extra := range 1 << repDFdistExtr[code] {
			for _, length := range []repDFToken{repDFMatch(284, 31, code, uint32(extra)), repDFMatch(285, 0, code, uint32(extra))} {
				if length.Length() != 258 || translateMatchAtDistance(repDFToken(df8Shape(length)), length.Distance()) != length {
					t.Fatalf("lost exact spelling of token %08x", uint32(length))
				}
			}
		}
	}
	base := []uint16{32768, 1, 650, 10, 19, 5, 100}
	target := []uint16{1, 32768, 650, 30, 19, 5, 1}
	coded, edits := df8DistanceCorrection(base, target)
	if edits != 4 {
		t.Fatalf("want 4 edits, got %d", edits)
	}
	result, err := df8RestoreDistances(base, coded)
	mustOK(t, err)
	if !slices.Equal(result, target) || base[0] != 32768 {
		t.Fatal("did not preserve exact numeric distances or immutable base")
	}
	for _, bad := range [][]byte{{0}, {0, 0}, {7, 2}, {0, 2}, {0x80, 0, 1}, {0, 0xff}, {0, 0xff, 0xff, 0xff, 0xff}} {
		if _, err := df8RestoreDistances(base, bad); err == nil {
			t.Fatalf("accepted malformed vector %x", bad)
		}
	}
}

type df8DistancePairs struct {
	tokens, matched, matchedAfterTransition int
	eligibleMatches, changed, exact         int
	distPayload, patchPayload, basePayload  int64
	sumConditionalCounts                    int
	categories                              map[uint64]int
}

func df8ObserveMatchedDistances(t *testing.T, base, target *repDFStream, avg int, crossRelease bool) df8DistancePairs {
	t.Helper()
	cat := make(map[[32]byte][]uint16)
	for _, b := range base.Blocks {
		for _, span := range df8Spans(b.Tokens, avg, df8Shape) {
			tokens := b.Tokens[span.begin:span.end]
			id := sha256.Sum256(df8TokenBytes(tokens, df8Shape))
			if _, exists := cat[id]; !exists {
				cat[id] = df8Distances(tokens)
			}
		}
	}
	var d df8DistancePairs
	d.categories = make(map[uint64]int)
	used := make(map[[32]byte]bool)
	c := newCompressor(true)
	for _, b := range target.Blocks {
		for _, span := range df8Spans(b.Tokens, avg, df8Shape) {
			tokens := b.Tokens[span.begin:span.end]
			d.tokens += len(tokens)
			id := sha256.Sum256(df8TokenBytes(tokens, df8Shape))
			basis, ok := cat[id]
			if !ok {
				continue
			}
			values := df8Distances(tokens)
			if len(values) != len(basis) {
				t.Fatal("shape match changed match ordinals")
			}
			d.matched += len(tokens)
			if crossRelease {
				d.matchedAfterTransition += len(tokens)
			}
			d.eligibleMatches += len(values)
			for i, dist := range values {
				// Coarse exponent grouping prices a defined conditional model.
				// It remains a descriptive estimate over the observed matches.
				exponent := bits.Len16(basis[i]) - 1
				delta := int(dist) - int(basis[i]) + 32767
				d.categories[uint64(exponent)<<16|uint64(delta)]++
				d.sumConditionalCounts++
			}
			correction, changed := df8DistanceCorrection(basis, values)
			out, err := df8RestoreDistances(basis, correction)
			mustOK(t, err)
			if !slices.Equal(out, values) {
				t.Fatal("conditional prediction did not reproduce distances")
			}
			d.changed += changed
			if changed == 0 {
				d.exact += len(tokens)
			}
			p, _ := c.encodeIndependent(correction)
			d.patchPayload += int64(len(p))
			p, _ = c.encodeIndependent(df8DistancesBytes(tokens))
			d.distPayload += int64(len(p))
			if !used[id] {
				used[id] = true
				var raw []byte
				for _, v := range basis {
					raw = binary.AppendUvarint(raw, uint64(v))
				}
				p, _ = c.encodeIndependent(raw)
				d.basePayload += int64(len(p))
			}
		}
	}
	return d
}

func (d df8DistancePairs) conditionalEntropy() float64 {
	var totals [16]int
	for key, value := range d.categories {
		totals[key>>16] += value
	}
	var result float64
	for key, value := range d.categories {
		prob := float64(value) / float64(totals[key>>16])
		result -= float64(value) / float64(d.sumConditionalCounts) * math.Log2(prob)
	}
	return result
}

func TestDF8DevelopmentDistanceConditioning(t *testing.T) {
	root := os.Getenv("ZEROS3_DF8_DEVELOPMENT")
	if root == "" {
		t.Skip("requires pinned curl and Lua archives")
	}
	fixtures := df8Fixtures(t, "development")
	for _, family := range slices.Sorted(maps.Keys(fixtures)) {
		t.Run(family, func(t *testing.T) {
			var versions []*repDFStream
			for _, pin := range fixtures[family] {
				_, _, stream := pin.read(t, root)
				versions = append(versions, stream)
			}
			for _, width := range []int{32, 128, 512} {
				df8FieldCoverage(t, family, versions, width)
				for k, to := range versions[1:] {
					sources := []int{0}
					if k > 0 {
						sources = append(sources, k)
					}
					for _, j := range sources {
						x := df8ObserveMatchedDistances(t, versions[j], to, width, family == "curl" && j < 2 && k+1 >= 2)
						df8LogDistances(t, family, fixtures[family][j].name, fixtures[family][k+1].name, width, x)
					}
				}
			}
		})
	}
}

func df8LogDistances(t *testing.T, family, from, to string, width int, d df8DistancePairs) {
	t.Helper()
	df0Log(t, "DF8_CONDITIONAL", map[string]any{"family": family, "from": from, "to": to, "mean_boundary": width,
		"tokens": d.tokens, "matched_shape_tokens": d.matched, "matched_all_distances_tokens": d.exact,
		"matched_shape_tokens_across_transition": d.matchedAfterTransition,
		"eligible_match_decisions":               d.eligibleMatches, "changed_distance_decisions": d.changed,
		"packed_private_distances": d.distPayload, "packed_private_corrections": d.patchPayload,
		"packed_detached_distance_basis": d.basePayload, "delta_entropy_given_base_log_distance": d.conditionalEntropy()})
}

type df8FieldOccurrence struct {
	versions uint16
	uses     int
	terms    int
	packed   int64
}

func df8FieldCoverage(t *testing.T, family string, versions []*repDFStream, avg int) {
	t.Helper()
	distance := make(map[[32]byte]df8FieldOccurrence)
	literal := make(map[[32]byte]df8FieldOccurrence)
	c := newCompressor(true)
	add := func(table map[[32]byte]df8FieldOccurrence, raw []byte, count, version int) {
		if len(raw) == 0 {
			return
		}
		id := sha256.Sum256(raw)
		found := table[id]
		if found.uses == 0 {
			found.terms = count
			found.packed = int64(df8Packed(c, raw))
		}
		found.versions |= 1 << version
		found.uses++
		table[id] = found
	}
	var distanceTerms, litTerms, literalRuns int
	for version, st := range versions {
		for _, b := range st.Blocks {
			dists := df8Distances(b.Tokens)
			distanceTerms += len(dists)
			for _, segment := range df8Spans(dists, avg, func(v uint16) uint32 { return uint32(v) }) {
				var raw []byte
				for _, v := range dists[segment.begin:segment.end] {
					raw = binary.AppendUvarint(raw, uint64(v))
				}
				add(distance, raw, segment.end-segment.begin, version)
			}
			run := make([]byte, 0, 64)
			emit := func() {
				litTerms += len(run)
				if len(run) >= 8 {
					literalRuns++
					add(literal, run, len(run), version)
				}
				run = run[:0]
			}
			for _, token := range b.Tokens {
				if token.IsLiteral() {
					run = append(run, byte(token.Sym()))
				} else {
					emit()
				}
			}
			emit()
		}
	}
	log := func(kind string, total int, data map[[32]byte]df8FieldOccurrence) {
		witnessed := make([]int, len(versions)+1)
		var all, unique, repeated int64
		for _, x := range data {
			n := bits.OnesCount16(x.versions)
			for k := 1; k <= n; k++ {
				witnessed[k] += x.terms * x.uses
			}
			all += x.packed * int64(x.uses)
			unique += x.packed
			if n >= 2 {
				repeated += x.packed
			}
		}
		df0Log(t, "DF8_FIELD_RUNS", map[string]any{"family": family, "field": kind, "versions": len(versions),
			"mean_distance_boundary": avg, "terms_all": total, "literal_runs_ge8": literalRuns, "distinct": len(data),
			"terms_with_min_version_support": witnessed, "individually_packed_occurrences": all,
			"individually_packed_unique": unique, "individually_packed_shared_definitions": repeated})
	}
	log("literal-runs", litTerms, literal)
	log("distances-match-ordinal", distanceTerms, distance)
}
