package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

type inv514Range struct{ lo, hi, src int64 }

func reverse514(t *testing.T, x *dwDcoreIndex, base, target []byte, loc, minCopy int) []dwDcoreOp {
	t.Helper()
	var ranges []inv514Range
	for _, o := range x.MatchLocal(base, loc) {
		if o.Base < 0 {
			continue
		}
		if o.Base != 0 || o.TPos < 0 || o.Off < 0 || o.N <= 0 || o.TPos+o.N > int64(len(base)) || o.Off+o.N > int64(len(target)) {
			t.Fatal("native reverse copy geometry")
		}
		if !bytes.Equal(base[o.TPos:o.TPos+o.N], target[o.Off:o.Off+o.N]) {
			t.Fatal("native reverse copy identity")
		}
		ranges = append(ranges, inv514Range{o.Off, o.Off + o.N, o.TPos})
	}
	slices.SortFunc(ranges, func(a, b inv514Range) int {
		if a.lo < b.lo {
			return -1
		}
		if a.lo > b.lo {
			return 1
		}
		if a.hi > b.hi {
			return -1
		}
		if a.hi < b.hi {
			return 1
		}
		if a.src < b.src {
			return -1
		}
		if a.src > b.src {
			return 1
		}
		return 0
	})
	var ops []dwDcoreOp
	emit := func(o dwDcoreOp) {
		if n := len(ops); n > 0 {
			last := &ops[n-1]
			if last.Base < 0 && o.Base < 0 {
				last.N += o.N
				last.Lit = target[last.TPos : last.TPos+last.N]
				return
			}
			if last.Base == o.Base && o.Base >= 0 && last.Off+last.N == o.Off {
				last.N += o.N
				return
			}
		}
		ops = append(ops, o)
	}
	pos := int64(0)
	i := 0
	end := int64(len(target))
	for pos < end {
		bestHi := pos
		var bestOff int64
		for i < len(ranges) && ranges[i].lo <= pos {
			r := ranges[i]
			if r.hi > bestHi {
				bestHi = r.hi
				bestOff = r.src + pos - r.lo
			}
			i++
		}
		if bestHi-pos >= int64(minCopy) {
			emit(dwDcoreOp{TPos: pos, N: bestHi - pos, Base: 0, Off: bestOff})
			pos = bestHi
			continue
		}
		next := end
		if i < len(ranges) {
			next = ranges[i].lo
		}
		if next <= pos {
			t.Fatal("interval sweep progress")
		}
		emit(dwDcoreOp{TPos: pos, N: next - pos, Base: -1, Lit: target[pos:next]})
		pos = next
	}
	return ops
}
func cpu514() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogTargetIndex514(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	fam := []struct {
		n      string
		bases  []string
		target string
	}{
		{"Go", []string{"wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"}, "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"},
		{"ELF", []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf"}, "elf116-corpus/rg-15.1.0.elf"},
		{"DEX", []string{"dex111-corpus/loop-20300.dex", "dex111-corpus/loop-20301.dex", "dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-24.dex"}, "dex111-corpus/loop-20302.dex"},
	}
	read := func(path string) []byte {
		b, e := os.ReadFile(filepath.Join(root, path))
		if e != nil {
			t.Fatal(e)
		}
		return b[:min(len(b), 4<<20)]
	}
	for _, f := range fam {
		target := read(f.target)
		var bases [][]byte
		for _, p := range f.bases {
			bases = append(bases, read(p))
		}
		for _, loc := range []int{0, 64} {
			prm := dwDcoreDefaultParams()
			if loc > 0 {
				prm = dwDcoreLocalParams([]int{loc})
			}
			for rep := 0; rep < 3; rep++ {
				for _, rev := range []bool{rep%2 == 1, rep%2 == 0} {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					var x *dwDcoreIndex
					var e error
					var buildCPU, matchCPU, encodeCPU time.Duration
					var builds int
					var bytesTotal, best int
					best = int(^uint(0) >> 1)
					if rev {
						at := cpu514()
						x, e = dwDcoreBuildIndex([][]byte{target}, prm)
						buildCPU += cpu514() - at
						builds++
						if e != nil {
							t.Fatal(e)
						}
					}
					for i, base := range bases {
						if !rev {
							at := cpu514()
							x, e = dwDcoreBuildIndex([][]byte{base}, prm)
							buildCPU += cpu514() - at
							builds++
							if e != nil {
								t.Fatal(e)
							}
						}
						at := cpu514()
						var ops []dwDcoreOp
						if rev {
							ops = reverse514(t, x, base, target, loc, max(prm.MinCopy, loc))
						} else {
							ops = x.MatchLocal(target, loc)
						}
						mc := cpu514() - at
						matchCPU += mc
						var copied int64
						var pos int64
						for _, o := range ops {
							if o.TPos != pos || o.N <= 0 {
								t.Fatal("exact output order")
							}
							pos += o.N
							if o.Base >= 0 {
								copied += o.N
							}
						}
						if pos != int64(len(target)) {
							t.Fatal("complete target program")
						}
						opts := xdEncOpts{span: 1 << 20, program: 32 << 10, coding: true, resid: true, demote: true, dict: true}
						at = cpu514()
						blob, _, _, e := xdEncodeFramed([]xdSrc{{sha256.Sum256(base), base}}, xdFromDw(ops), target, sha256.Sum256(target), opts.span, opts.program, opts)
						ec := cpu514() - at
						encodeCPU += ec
						if e != nil {
							t.Fatal(e)
						}
						check514(t, blob, base, target)
						bytesTotal += len(blob)
						best = min(best, len(blob))
						t.Logf("pair family=%s loc=%d rep=%d reverse=%t base=%d source_bytes=%d target_bytes=%d copied=%d ops=%d envelope=%d match_cpu=%s encode_cpu=%s", f.n, loc, rep, rev, i, len(base), len(target), copied, len(ops), len(blob), mc, ec)
					}
					runtime.ReadMemStats(&b)
					t.Logf("group family=%s loc=%d rep=%d reverse=%t bases=%d builds=%d build_cpu=%s match_cpu=%s encode_cpu=%s alloc=%d best_envelope=%d total_envelope=%d", f.n, loc, rep, rev, len(bases), builds, buildCPU, matchCPU, encodeCPU, b.TotalAlloc-a.TotalAlloc, best, bytesTotal)
				}
			}
		}
	}
}
