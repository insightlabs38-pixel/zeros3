package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"testing"
	"time"
)

func TestLR282NativeParquetBatch(t *testing.T) {
	har := os.Getenv("MA492_DATA")
	dict, paths := os.Getenv("MA522_DATA"), os.Getenv("MA550_DATA")
	if har == "" || dict == "" || paths == "" {
		t.Fatal("require pinned actual files")
	}
	for _, path := range []string{
		filepath.Join(har, "har-561-zstd.parquet"),
		filepath.Join(dict, "gisette-dict-1024-snappy-v2.parquet"),
		filepath.Join(paths, "go-src-paths-duckdb.parquet"),
		filepath.Join(paths, "curl-paths-arrow.parquet"),
	} {
		t.Run(filepath.Base(path), func(t *testing.T) {
			input, e := os.ReadFile(path)
			mustOK(t, e)
			const span int64 = 4096
			if len(input) > 8<<20 {
				t.Fatal("study whole input exceeds fixed cap")
			}
			l := newAuthLab(t)
			l.put("native", input)
			root, _, e := l.s.repConstructAt(l.man("native"), nil, nil, 0, true)
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			call, e := (&repEnv{Limits: repProdLimits, Src: src}).open(root.Rep)
			mustOK(t, e)
			if call.Rep.Kind != repKindParquet {
				t.Fatal("native Parquet not selected")
			}
			recipe, e := repSCparquetReadRecipe(call)
			src.close()
			mustOK(t, e)

			whole, e := seekRead(t, l.s, root, 0, int64(len(input)))
			mustOK(t, e)
			if !bytes.Equal(input, whole) {
				t.Fatal("whole replay not exact")
			}
			full := sha256.Sum256(input)
			whole = nil
			t.Logf("LR282 file=%s input=%x root=%x sourceB=%d", filepath.Base(path), full, root.Rep, len(input))
			for _, shape := range []string{"localized", "spread", "two-clusters"} {
				var offsets [128]int64
				gen := rand.New(rand.NewSource(282))
				end := int64(len(input)) - span
				for i := range offsets {
					if shape == "spread" {
						offsets[i] = gen.Int63n(end + 1)
					} else if shape == "two-clusters" {
						base := end / 5
						if i%2 == 1 {
							base = end * 3 / 5
						}
						offsets[i] = base + gen.Int63n(min(1<<15, end-base)+1)
					} else {
						region := min(int64(32<<10), end)
						offsets[i] = end/3 + gen.Int63n(region+1)
					}
				}
				for _, n := range []int{16, 32, 48, 64, 96, 128} {
					for _, mode := range []string{"windows", "cover", "whole", "union", "geometry"} {
						lr282Geometry(t, filepath.Base(path), shape, mode, offsets[:n], span, int64(len(input)), recipe, len(call.Rep.Recipe))
					}
					for r := 0; r < 4; r++ {
						order := []string{"windows", "cover", "geometry", "whole", "union", "alias"}
						if r%2 == 1 {
							order = []string{"alias", "union", "whole", "geometry", "cover", "windows"}
						}
						for _, mode := range order {
							runtime.GC()
							var before, after runtime.MemStats
							runtime.ReadMemStats(&before)
							pc, start := ma483CPU(t), time.Now()
							var all []byte
							var parts []lr282Interval
							switch mode {
							case "whole":
								all, e = seekRead(t, l.s, root, 0, int64(len(input)))
								mustOK(t, e)
								if len(all) != len(input) {
									t.Fatal("whole replay length differs")
								}
							case "cover", "union", "geometry":
								if mode == "geometry" {
									parts = lr282Partition(offsets[:n], span, recipe, len(call.Rep.Recipe))
								} else {
									parts = lr282Intervals(offsets[:n], span, mode == "cover")
								}
								for i := range parts {
									p := &parts[i]
									p.buf, e = seekRead(t, l.s, root, p.lo, p.hi-p.lo)
									mustOK(t, e)
									if int64(len(p.buf)) != p.hi-p.lo {
										t.Fatal("interval replay length differs")
									}
								}
							}
							for _, off := range offsets[:n] {
								var got []byte
								switch mode {
								case "whole":
									got = all[off : off+span]
								case "cover", "union", "geometry":
									i := sort.Search(len(parts), func(i int) bool { return parts[i].hi > off })
									if i == len(parts) || off < parts[i].lo || off+span > parts[i].hi {
										t.Fatal("interval does not cover original")
									}
									p := &parts[i]
									got = p.buf[off-p.lo : off-p.lo+span]
								default:
									got, e = seekRead(t, l.s, root, off, span)
									mustOK(t, e)
								}
								if !bytes.Equal(got, input[off:off+span]) {
									t.Fatal("exact range bytes differ")
								}
							}
							wall, cpu := time.Since(start), ma483CPU(t)-pc
							runtime.ReadMemStats(&after)
							if mode == "whole" && sha256.Sum256(all) != full {
								t.Fatal("whole body digest changed")
							}
							declared := int64(n) * span
							requests := n
							if mode == "whole" {
								declared = int64(len(input))
								requests = 1
							}
							if mode == "cover" || mode == "union" || mode == "geometry" {
								declared = 0
								requests = len(parts)
								for _, p := range parts {
									declared += p.hi - p.lo
								}
							}
							t.Logf("LR282 file=%s shape=%s n=%d round=%d mode=%s cpuNS=%d wallNS=%d allocB=%d allocs=%d exact=%d reconstructedLogical=%d calls=%d", filepath.Base(path), shape, n, r, mode, cpu.Nanoseconds(), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, n, declared, requests)
						}
					}
				}
			}
		})
	}
}

type lr282Interval struct {
	lo, hi int64
	buf    []byte
}

func lr282Intervals(off []int64, n int64, cover bool) []lr282Interval {
	if cover {
		lo, hi := off[0], off[0]
		for _, v := range off[1:] {
			lo = min(lo, v)
			hi = max(hi, v)
		}
		return []lr282Interval{{lo: lo, hi: hi + n}}
	}
	ord := append([]int64(nil), off...)
	sort.Slice(ord, func(i, j int) bool { return ord[i] < ord[j] })
	parts := []lr282Interval{{lo: ord[0], hi: ord[0] + n}}
	for _, x := range ord[1:] {
		end := &parts[len(parts)-1]
		if x <= end.hi {
			end.hi = max(end.hi, x+n)
		} else {
			parts = append(parts, lr282Interval{lo: x, hi: x + n})
		}
	}
	return parts
}

func lr282Geometry(t *testing.T, file, shape, mode string, off []int64, span, size int64, r *repPQRecipe, recipeB int) {
	var parts []lr282Interval
	switch mode {
	case "union", "cover":
		parts = lr282Intervals(off, span, mode == "cover")
	case "geometry":
		parts = lr282Partition(off, span, r, recipeB)
	case "whole":
		parts = []lr282Interval{{lo: 0, hi: size}}
	default:
		for _, i := range off {
			parts = append(parts, lr282Interval{lo: i, hi: i + span})
		}
	}
	var plain, packed, logical int64
	var segs int
	for _, p := range parts {
		logical += p.hi - p.lo
		i := sort.Search(len(r.Segs), func(i int) bool { q := &r.Segs[i]; return q.Off+q.Total > p.lo })
		seen := map[int]bool{}
		add := func(j int) {
			if seen[j] {
				return
			}
			seen[j] = true
			q := &r.Segs[j]
			segs++
			if q.Comp == repPQCompNone {
				plain += q.Total
			} else {
				packed += q.Total
			}
		}
		for j := i; j < len(r.Segs) && r.Segs[j].Off < p.hi; j++ {
			q := &r.Segs[j]
			if q.Total > 0 {
				add(j)
				if q.Kind == repPQSegData && q.DictSeg >= 0 && q.DictSeg < len(r.Segs) {
					add(q.DictSeg)
				}
			}
		}
	}
	t.Logf("LR282 geom file=%s shape=%s n=%d mode=%s calls=%d recipeB=%d segments=%d expandedPlain=%d expandedPacked=%d logical=%d", file, shape, len(off), mode, len(parts), recipeB, segs, plain, packed, logical)
}

// Partition already-overlap-merged ordered spans. Freeze a small byte-equivalent
// relative work model before holdout: partly delivered pages still replay in
// full, compressed data/dict bodies are priced fourfold, opaque/frame segments
// are cheaper. This is an experimental objective, not calibrated I/O or policy.
func lr282Partition(offsets []int64, span int64, r *repPQRecipe, recipeBytes int) []lr282Interval {
	runs := lr282Intervals(offsets, span, false)
	n := len(runs)
	if n < 2 {
		return runs
	}
	const coverLimit int64 = 1 << 20
	// Partition arcs grow monotonically from the same start. Visit each
	// discovered segment at most once per start, including dependent dicts.
	var dist [129]int64
	var last [129]uint8
	const inf int64 = 1 << 60
	for k := n - 1; k >= 0; k-- {
		dist[k] = inf
	}
	seen := make([]uint8, len(r.Segs))
	for k := 0; k < n; k++ {
		a := runs[k].lo
		at := sort.Search(len(r.Segs), func(i int) bool { x := r.Segs[i]; return x.Off+x.Total > a })
		epoch := uint8(k + 1)
		weight := int64(12<<10) + 3*int64(recipeBytes)
		add := func(j int) {
			if seen[j] == epoch {
				return
			}
			seen[j] = epoch
			q := &r.Segs[j]
			switch q.Kind {
			case repPQSegData, repPQSegDict:
				if q.Comp != repPQCompNone {
					weight += 4*q.Total + 8*int64(q.Present)
				} else {
					weight += q.Total + 8*int64(q.Present)
				}
			default:
				weight += q.Total/8 + 128
			}
		}
		for j := k; j < n; j++ {
			b := runs[j].hi
			if j > k && b-a > coverLimit {
				break
			}
			for at < len(r.Segs) && r.Segs[at].Off < b {
				q := &r.Segs[at]
				if q.Total > 0 {
					add(at)
					if q.Kind == repPQSegData && q.DictSeg >= 0 && q.DictSeg < len(r.Segs) {
						add(q.DictSeg)
					}
				}
				at++
			}
			v := dist[k] + weight + (b-a)/8
			if v < dist[j+1] {
				dist[j+1], last[j+1] = v, uint8(k)
			}
		}
	}
	out := make([]lr282Interval, 0, n)
	for j := n; j > 0; {
		i := int(last[j])
		// Preserve original interval endpoints until reconstruction is done.
		out = append(out, lr282Interval{lo: runs[i].lo, hi: runs[j-1].hi})
		j = i
	}
	slices.Reverse(out)
	return out
}
