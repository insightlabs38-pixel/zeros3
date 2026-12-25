package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type t315row struct {
	loc, program   int
	raw, published int
	prefix         []int
	prices         []int64
	meta, total    int64
	enc            time.Duration
}

func t315Panel(t *testing.T, name string, a, b []byte) {
	x, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	src := xdSrc{sha: sha256.Sum256(a), data: a}
	target := sha256.Sum256(b)
	var rows []t315row
	comp := newBlockCompressor(true, 0)
	for _, loc := range []int{32, 0, 16, 64, 128} {
		ops := xdFromDw(x.MatchLocal(b, loc))
		for _, program := range []int{32768, 131072, 262144} {
			at := time.Now()
			blob, refs, e := xdEncodeOpsPol([]xdSrc{src}, ops, b, target, xdEncOpts{span: 1 << 20, program: int64(program), coding: true, resid: true, demote: true})
			if e != nil {
				t.Fatal(e)
			}
			if len(refs) == 0 {
				continue
			}
			h, more, e := xdParseHeader(blob)
			if e != nil || more {
				t.Fatal(e)
			}
			rawPrefix := make([]int, 0, len(h.frames))
			for _, f := range h.frames {
				rawPrefix = append(rawPrefix, int(f.poff+f.plen))
			}
			pub, e := xdRecodeFrames(blob, []xdSrc{src}, xdCoders{static: true}, 0, 0)
			if e != nil {
				t.Fatal(e)
			}
			nativeWall := time.Since(at)
			price106Verify(t, blob, a, b)
			price106Verify(t, pub, a, b)
			row := t315row{loc: loc, program: program, raw: len(blob), published: len(pub), prefix: rawPrefix, enc: nativeWall}
			ends := authPieceEnds(pub)
			var ps []authPiece
			seen := map[[32]byte]bool{}
			start := 0
			for _, end := range ends {
				p := pub[start:end]
				sum := sha256.Sum256(p)
				ps = append(ps, authPiece{sum, int64(len(p))})
				if !seen[sum] {
					wire, _ := comp.encode(p)
					row.prices = append(row.prices, int64(len(wire))+packRecordBytes)
					seen[sum] = true
				}
				start = end
			}
			rec := authRecord{SHA: target, Size: int64(len(b)), Gen: 1, Form: authFormDelta, Depth: 1, Sketch: make([]uint64, 16), Pieces: ps, Bases: refs}
			metadata, e := rec.marshal()
			if e != nil {
				t.Fatal(e)
			}
			row.meta = int64(len(metadata))
			row.total = row.meta
			for _, p := range row.prices {
				row.total += p
			}
			rows = append(rows, row)
			t.Logf("family=%s loc=%d program=%d raw=%d published=%d frames=%d pieces=%d actual_independent_component_bytes=%d charged_meta=%d price=%d encode=%s", name, loc, program, row.raw, row.published, len(rawPrefix), len(row.prices), row.total-row.meta, row.meta, row.total, nativeWall)
		}
	}
	if len(rows) < 2 {
		t.Fatal("actual delta alternatives not found")
	}
	for _, reverse := range []bool{false, true} {
		rs := slices.Clone(rows)
		if reverse {
			slices.Reverse(rs)
		}
		best := rs[0].total
		var rejected, wrong, earlyWrong, rawRemaining, fullCuts, priceRemaining int
		for _, r := range rs[1:] {
			// Retrospective raw emission threshold against actual independently
			// encoded final incumbent. This is not a valid global lower bound.
			for i, p := range r.prefix {
				if int64(p) > best {
					rejected++
					rawRemaining += len(r.prefix) - i - 1
					if r.total < best {
						wrong++
						if i+1 < len(r.prefix) {
							earlyWrong++
						}
						t.Logf("raw_not_lower_bound family=%s reverse=%t loc=%d program=%d incumbent=%d raw_prefix=%d final_price=%d remaining_frames=%d", name, reverse, r.loc, r.program, best, p, r.total, len(r.prefix)-i-1)
					}
					break
				}
			}
			// Isolated, same-base, storage-only comparison after full encoding:
			// nonnegative final uniquely priced pieces are an oracle lower bound
			// for that restricted scope only. It cannot skip encoder work.
			subtotal := r.meta
			for i, p := range r.prices {
				subtotal += p
				if subtotal > best {
					if r.total < best {
						t.Fatal("nonnegative isolated bound")
					}
					fullCuts++
					priceRemaining += len(r.prices) - 1 - i
					break
				}
			}
			best = min(best, r.total)
		}
		t.Logf("family=%s reverse=%t actual_trials=%d best_isolated_price=%d raw_threshold_reject=%d wrong_winner=%d wrong_while_frames_remain=%d remaining_frames_claimed=%d exact_isolated_postencode_price_cut=%d remaining_piece_prices=%d", name, reverse, len(rs), best, rejected, wrong, earlyWrong, rawRemaining, fullCuts, priceRemaining)
	}
}
func TestBacklogTrial315(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	a, b := "f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185"
	t.Run("source", func(t *testing.T) {
		t315Panel(t, "source", pred91Read(t, filepath.Join(root, "wholetrace47/corpus", a+".go.txt")), pred91Read(t, filepath.Join(root, "wholetrace47/corpus", b+".go.txt")))
	})
	t.Run("elf", func(t *testing.T) {
		t315Panel(t, "elf-type", pred91ELF(t, filepath.Join(root, "exe71", a, "zeros3"), ".go.type"), pred91ELF(t, filepath.Join(root, "exe71", b, "zeros3"), ".go.type"))
	})
	for _, c := range []struct{ name, a, b, ext string }{{"gateway", "ref72-structured/gateway-crd/01", "ref72-structured/gateway-crd/05", ".yaml"}, {"cldr", "ref64-structured/cldr-dates/01", "ref64-structured/cldr-dates/02", ".json"}} {
		t.Run(c.name, func(t *testing.T) {
			a, b := pred91Directory(t, filepath.Join(root, c.a), filepath.Join(root, c.b), c.ext, 4<<20)
			t315Panel(t, c.name, a, b)
		})
	}
	fmt.Println("Scope: isolated exact stored component comparisons only; optimizer closure sharing and read objective remain separate.")
}
