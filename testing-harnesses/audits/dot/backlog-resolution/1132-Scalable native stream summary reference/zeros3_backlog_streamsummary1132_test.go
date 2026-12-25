package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/bits"
	"slices"
	"testing"
	"time"
)

type stream1132Bloom struct {
	bits  []byte
	k     uint
	known bool
}

func stream1132Mix(v uint64) uint64 {
	v ^= v >> 30
	v *= 0xbf58476d1ce4e5b9
	v ^= v >> 27
	v *= 0x94d049bb133111eb
	return v ^ (v >> 31)
}
func stream1132NewBloom(hs []uint64, budget int, capFPR bool) stream1132Bloom {
	n, m := float64(len(hs)), float64(budget*8)
	k := uint(max(1, min(8, int(math.Round(m/n*math.Ln2)))))
	fpr := math.Pow(1-math.Exp(-float64(k)*n/m), float64(k))
	if capFPR && fpr > .25 {
		return stream1132Bloom{}
	}
	s := stream1132Bloom{make([]byte, budget), k, true}
	for _, h := range hs {
		s.add(h)
	}
	return s
}
func (s stream1132Bloom) pos(h uint64, i uint) uint64 {
	v := stream1132Mix(h)
	step := bits.RotateLeft64(v, 31) | 1
	return (v + uint64(i)*step) % uint64(len(s.bits)*8)
}
func (s stream1132Bloom) add(h uint64) {
	for i := uint(0); i < s.k; i++ {
		p := s.pos(h, i)
		s.bits[p/8] |= 1 << uint(p%8)
	}
}
func (s stream1132Bloom) has(h uint64) bool {
	if !s.known {
		return true
	}
	for i := uint(0); i < s.k; i++ {
		p := s.pos(h, i)
		if s.bits[p/8]&(1<<uint(p%8)) == 0 {
			return false
		}
	}
	return true
}

func TestBacklogStreamSummary1132(t *testing.T) {
	// Synthetic controlled geometry: 4 disjoint cardinality classes ×512
	// segments, exact truth labels, no claimed real logs or native IO.
	type stats struct {
		segments, known, catalog, queryPairs, truePositive, falsePositive, falseNegative, neg, pass int
		build, query                                                                                time.Duration
	}
	type key struct {
		card, budget int
		kind         string
	}
	all := map[key]*stats{}
	for _, card := range []int{32, 256, 1024, 4096} {
		for seg := 0; seg < 512; seg++ {
			hs := make([]uint64, 0, card+2)
			hs = append(hs, streamHash([]byte("common")))
			if seg%128 == 0 {
				hs = append(hs, streamHash([]byte("rare")))
			}
			for i := 0; i < card; i++ {
				hs = append(hs, streamHash([]byte(fmt.Sprintf("series/%d/%d/%d", card, seg, i))))
			}
			slices.Sort(hs)
			hs = slices.Compact(hs)
			// 32 queries: common, rare, 15 guaranteed present in this segment,
			// and 15 distinct absent labels. Truth independently computed by exact set.
			queries := []uint64{streamHash([]byte("common")), streamHash([]byte("rare"))}
			for i := 0; i < 15; i++ {
				queries = append(queries, streamHash([]byte(fmt.Sprintf("series/%d/%d/%d", card, seg, i))), streamHash([]byte(fmt.Sprintf("absent/%d/%d", seg, i))))
			}
			for _, budget := range []int{32, 128, 512, 2048} {
				for _, kind := range []string{"golomb", "bloom-always", "bloom-capped"} {
					k := key{card, budget, kind}
					d := all[k]
					if d == nil {
						d = &stats{}
						all[k] = d
					}
					d.segments++
					at := time.Now()
					var known bool
					var f func(uint64) bool
					var wire any
					if kind == "golomb" {
						g, ok := newStreamSet(hs, budget)
						known = ok
						if ok {
							f = g.has
							wire = struct {
								N    int    `json:"n"`
								P    uint   `json:"p"`
								Bits []byte `json:"bits"`
							}{g.n, g.p, g.bits}
						}
					} else {
						b := stream1132NewBloom(hs, budget, kind == "bloom-capped")
						known = b.known
						if known {
							f = b.has
							wire = struct {
								K    uint   `json:"k"`
								Bits []byte `json:"bits"`
							}{b.k, b.bits}
						}
					}
					if !known {
						f = func(uint64) bool { return true }
					} else {
						d.known++
						encoded, e := json.Marshal(wire)
						if e != nil {
							t.Fatal(e)
						}
						d.catalog += len(encoded) + len(`,"series":`)
					}
					d.build += time.Since(at)
					at = time.Now()
					for _, h := range queries {
						_, truth := slices.BinarySearch(hs, h)
						got := f(h)
						d.queryPairs++
						if got {
							d.pass++
						}
						if truth && got {
							d.truePositive++
						}
						if !truth {
							d.neg++
							if got {
								d.falsePositive++
							}
						} else if !got {
							d.falseNegative++
						}
					}
					d.query += time.Since(at)
					// All small and first two large Golomb segments; deterministic
					// distributed sample thereafter avoids quadratic redundant scans.
					stride := 1
					if kind == "golomb" && len(hs) > 256 && seg >= 2 {
						stride = max(1, len(hs)/64)
					}
					for i := 0; i < len(hs); i += stride {
						if !f(hs[i]) {
							t.Fatal("lost member", k)
						}
					}
					if !f(hs[len(hs)-1]) {
						t.Fatal("lost last member", k)
					}
				}
			}
		}
	}
	for _, card := range []int{32, 256, 1024, 4096} {
		for _, budget := range []int{32, 128, 512, 2048} {
			for _, kind := range []string{"golomb", "bloom-always", "bloom-capped"} {
				k := key{card, budget, kind}
				d := all[k]
				if d.falseNegative != 0 {
					t.Fatal("false negative", k, d)
				}
				// Hypothetical index transfer per 32 MiB segment at 0.2% from the owner
				// measured stream range. Use aggregate mean query pass fraction, no I/O claim.
				index := float64(32<<20) * .002
				stock := float64(d.queryPairs) * index
				candidate := float64(d.pass)*index + float64(d.catalog*32)
				t.Logf("streamsummary1132 cardinality=%d budget=%d kind=%s segments=%d known=%d catalog_bytes=%d query_pairs=%d true_positive=%d false_positive=%d false_negative=%d negatives=%d pass=%d fp_rate=%.6f modeled_index_total_ratio=%.6f build_ns=%d query_ns=%d", card, budget, kind, d.segments, d.known, d.catalog, d.queryPairs, d.truePositive, d.falsePositive, d.falseNegative, d.neg, d.pass, float64(d.falsePositive)/float64(d.neg), candidate/stock, d.build.Nanoseconds(), d.query.Nanoseconds())
			}
		}
	}
}
