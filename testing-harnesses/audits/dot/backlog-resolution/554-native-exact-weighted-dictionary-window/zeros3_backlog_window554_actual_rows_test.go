package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func window554SortBetter(sum int, k xdBlockKey, best int, bk xdBlockKey) bool {
	return sum > best || sum == best && sum > 0 && (k.base < bk.base || k.base == bk.base && k.blk < bk.blk)
}
func window554SortMap(score map[xdBlockKey]int, nb int64) (best int, bk xdBlockKey) {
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
				if window554SortBetter(sum, c, best, bk) {
					best, bk = sum, c
				}
			}
		}
		start = end
	}
	return
}

func TestBacklogWindow554ActualRows(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct {
		name  string
		paths []string
	}{
		{"Go", []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"}},
		{"ELF", []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"}},
		{"DEX", []string{"dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-24.dex", "dex111-corpus/calendar-25.dex"}},
	} {
		t.Run(f.name, func(t *testing.T) {
			data := make([][]byte, 3)
			for i, p := range f.paths {
				b, e := os.ReadFile(filepath.Join(root, p))
				if e != nil {
					t.Fatal(e)
				}
				data[i] = b
			}
			var frames []xdEncFrame
			for i := 0; i < 4; i++ {
				off := i * len(data[2]) / 4
				b := data[2][off:min(off+32<<10, len(data[2]))]
				frames = append(frames, xdEncFrame{prog: b, lits: [][2]int{{0, len(b)}}})
			}
			x := xdBuildDictIndex(frames, data[:2])
			var maps []map[xdBlockKey][]int32
			keys := 0
			for i := range frames {
				by := x.blocks(x.need(&frames[i]), 1<<10)
				maps = append(maps, by)
				keys += len(by)
			}
			if keys == 0 {
				t.Fatal("no actual gram geometry")
			}
			scoreMap := func(by map[xdBlockKey][]int32) map[xdBlockKey]int {
				m := make(map[xdBlockKey]int, len(by))
				for k, l := range by {
					m[k] = len(l)
				}
				return m
			}
			type result struct {
				v int
				k xdBlockKey
			}
			var want []result
			for _, by := range maps {
				v, k := stock548(scoreMap(by), 32)
				want = append(want, result{v, k})
			}
			for rep := 0; rep < 5; rep++ {
				for off := 0; off < 3; off++ {
					arm := (off + rep) % 3
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for i, by := range maps {
						var v int
						var k xdBlockKey
						switch arm {
						case 0:
							v, k = stock548(scoreMap(by), 32)
						case 1:
							v, k = window554SortMap(scoreMap(by), 32)
						case 2:
							rows := make([]xdWindowScore, 0, len(by))
							for k, l := range by {
								rows = append(rows, xdWindowScore{k, len(l)})
							}
							v, k = xdBestDictionaryWindow(rows, 32)
						}
						if (result{v, k}) != want[i] {
							t.Fatal("actual score exact", f.name, arm, i)
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&z)
					t.Logf("actual_literal_frame_geometry family=%s rep=%d arm=%d keys=%d allocated=%d malloc=%d score_wall=%s", f.name, rep, arm, keys, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, wall)
				}
			}
		})
	}
}
