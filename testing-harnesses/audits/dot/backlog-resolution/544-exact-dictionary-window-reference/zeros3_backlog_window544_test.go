package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type window544Stat struct {
	calls, keys, maxKeys int
	elapsed              time.Duration
}

var window544Candidate bool
var window544Stats window544Stat

func window544Better(sum int, k xdBlockKey, best int, bk xdBlockKey) bool {
	return sum > best || sum == best && sum > 0 && (k.base < bk.base || k.base == bk.base && k.blk < bk.blk)
}
func window544Stock(score map[xdBlockKey]int, nb int64) (best int, bk xdBlockKey) {
	for k := range score {
		for _, s := range []int64{k.blk, k.blk - nb + 1} {
			if s < 0 {
				continue
			}
			sum := 0
			for j := s; j < s+nb; j++ {
				sum += score[xdBlockKey{k.base, j}]
			}
			c := xdBlockKey{k.base, s}
			if window544Better(sum, c, best, bk) {
				best, bk = sum, c
			}
		}
	}
	return
}
func window544Sorted(score map[xdBlockKey]int, nb int64) (best int, bk xdBlockKey) {
	keys := make([]xdBlockKey, 0, len(score))
	for k := range score {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b xdBlockKey) int {
		if a.base != b.base {
			if a.base < b.base {
				return -1
			}
			return 1
		}
		if a.blk < b.blk {
			return -1
		}
		if a.blk > b.blk {
			return 1
		}
		return 0
	})
	for start := 0; start < len(keys); {
		end := start + 1
		for end < len(keys) && keys[end].base == keys[start].base {
			end++
		}
		// These are precisely the two sorted streams of starts the stock scan
		// evaluates. Each stream admits and removes each block at most once.
		for _, shift := range []int64{0, nb - 1} {
			lo, hi, sum := start, start, 0
			for _, k := range keys[start:end] {
				s := k.blk - shift
				if s < 0 {
					continue
				}
				for hi < end && keys[hi].blk < s+nb {
					sum += score[keys[hi]]
					hi++
				}
				for lo < hi && keys[lo].blk < s {
					sum -= score[keys[lo]]
					lo++
				}
				c := xdBlockKey{k.base, s}
				if window544Better(sum, c, best, bk) {
					best, bk = sum, c
				}
			}
		}
		start = end
	}
	return
}
func window544Choose(score map[xdBlockKey]int, nb int64) (int, xdBlockKey) {
	at := time.Now()
	var best int
	var key xdBlockKey
	if window544Candidate {
		best, key = window544Sorted(score, nb)
	} else {
		best, key = window544Stock(score, nb)
	}
	window544Stats.calls++
	window544Stats.keys += len(score)
	window544Stats.maxKeys = max(window544Stats.maxKeys, len(score))
	window544Stats.elapsed += time.Since(at)
	return best, key
}
func TestBacklogWindow544Exact(t *testing.T) {
	r := rand.New(rand.NewPCG(544, 2))
	for rep := 0; rep < 1000; rep++ {
		m := map[xdBlockKey]int{}
		n := r.IntN(500)
		for i := 0; i < n; i++ {
			m[xdBlockKey{r.IntN(4), int64(r.IntN(10000))}] = r.IntN(16) + 1
		}
		nb := int64(1 + r.IntN(128))
		a, k := window544Stock(m, nb)
		b, l := window544Sorted(m, nb)
		if a != b || k != l {
			t.Fatalf("exact score/tie mismatch %d %v vs %d %v", a, k, b, l)
		}
	}
	for _, n := range []int{16, 256, 4096, 65536} {
		for _, dense := range []bool{false, true} {
			m := map[xdBlockKey]int{}
			for i := 0; i < n; i++ {
				k := int64(i / 4)
				if !dense {
					k *= 13
				}
				m[xdBlockKey{i % 4, k}] = i%17 + 1
			}
			for i := 0; i < 3; i++ {
				a := time.Now()
				x, k := window544Stock(m, 32)
				stock := time.Since(a)
				a = time.Now()
				y, l := window544Sorted(m, 32)
				alt := time.Since(a)
				if x != y || k != l {
					t.Fatal("exact score", n, dense)
				}
				t.Logf("score_n=%d dense=%v rep=%d stock=%s sorted=%s", n, dense, i, stock, alt)
			}
		}
	}
}
func TestBacklogWindow544Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	read := func(p string) []byte {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	for _, f := range []struct {
		name  string
		paths []string
	}{{"Go", []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"}}, {"ELF", []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"}}, {"DEX", []string{"dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-24.dex", "dex111-corpus/calendar-25.dex"}}} {
		t.Run(f.name, func(t *testing.T) {
			a, b, c := read(f.paths[0]), read(f.paths[1]), read(f.paths[2])
			x, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
			if e != nil {
				t.Fatal(e)
			}
			p := x.Match(c)
			y, e := dwDcoreBuildIndex([][]byte{b}, dwDcoreDefaultParams())
			if e != nil {
				t.Fatal(e)
			}
			q := y.Match(c)
			for _, reuse := range []bool{false, true} {
				ops := p
				if reuse {
					ops = compose536Refine(p, q, c, 1)
				} else {
					ops, _ = authRefine(p, y, 1)
				}
				srcs := []xdSrc{{sha256.Sum256(a), a}, {sha256.Sum256(b), b}}
				cfg := xdEncOpts{span: 1 << 20, program: 32 << 10, coding: true, resid: true, demote: true, dict: true}
				var expected []byte
				for rep := 0; rep < 2; rep++ {
					for _, alt := range []bool{rep%2 == 1, rep%2 == 0} {
						window544Candidate = alt
						window544Stats = window544Stat{}
						at, cpu := time.Now(), compose536CPU()
						blob, _, _, e := xdEncodeFramed(srcs, xdFromDw(ops), c, sha256.Sum256(c), cfg.span, cfg.program, cfg)
						if e != nil {
							t.Fatal(e)
						}
						wall, spent := time.Since(at), compose536CPU()-cpu
						stats := window544Stats
						if expected == nil {
							expected = bytes.Clone(blob)
						} else if !bytes.Equal(expected, blob) {
							t.Fatal("complete native program bytes changed")
						}
						compose536Verify(t, blob, c, srcs)
						t.Logf("family=%s reused_pair_program=%v rep=%d sorted=%v envelope=%d actual_window_calls=%d total_score_keys=%d max_score_keys=%d window_wall=%s total_cpu=%s total_wall=%s", f.name, reuse, rep, alt, len(blob), stats.calls, stats.keys, stats.maxKeys, stats.elapsed, spent, wall)
					}
				}
			}
		})
	}
}
