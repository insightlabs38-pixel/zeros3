package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type anchorMemo2719 struct {
	known, present []uint64
	hits, misses   int
}

func matchStep2719(x *dwDcoreIndex, t []byte, loc int, memo *anchorMemo2719) []dwDcoreOp {
	const w = dwDcoreStepWindow
	var ops []dwDcoreOp
	start := 0
	var dc dwDcore_diags
	emitLit := func(end int) {
		if end > start {
			ops = append(ops, dwDcoreOp{TPos: int64(start), N: int64(end - start), Base: -1, Lit: t[start:end]})
		}
	}
	hb, hoff, hend := -1, int64(0), 0 // previous COPY: base, base end, target end
	var src []byte
	for i := 0; ; {
		var ahead []byte // the base after the previous COPY's diagonal at i
		a := hoff + int64(i-hend)
		if a < int64(len(src)) {
			ahead = src[a:]
		}
		j, nearby, anchor := nextStep2719(x, t[i:], ahead, src[min(hoff, int64(len(src))):], i, memo)
		if j < 0 {
			break
		}
		i, a = i+j, a+int64(j)
		h := dwDcore_stepHash(t[i:])
		n, back, bi, off := 0, 0, 0, int64(0)
		if nearby {
			n, back, off = x.near(t, i, start, hb, a, hoff)
			bi = hb
		}
		if anchor {
			hint := int64(-1)
			if hb >= 0 {
				hint = x.starts[hb] + a
			}
			if fn, fback, fbi, foff := x.bestStep(t, i, start, h, hint, loc, &dc); fn > n+loc && fn >= loc {
				if hb >= 0 {
					if j := x.resumes(t, i, i-fback+fn, src, a, hoff); j > 0 {
						i += j
						continue
					}
				}
				n, back, bi, off = fn, fback, fbi, foff
			}
		}
		if n < x.p.MinCopy {
			i++
			continue
		}
		s := i - back
		emitLit(s)
		if k := len(ops); k > 0 && ops[k-1].Base == bi && ops[k-1].Off+ops[k-1].N == off && start == s {
			ops[k-1].N += int64(n)
		} else {
			ops = append(ops, dwDcoreOp{TPos: int64(s), N: int64(n), Base: bi, Off: off})
		}
		i = s + n
		start = i
		dc = dwDcore_diags{} // backward extents were bounded by the old start
		hb, hoff, hend, src = bi, off+int64(n), i, x.bases[bi]
	}
	emitLit(len(t))
	return ops
}

func nextStep2719(x *dwDcoreIndex, t, ahead, resume []byte, base int, memo *anchorMemo2719) (i int, nearby, anchor bool) {
	bloom, shift := x.bloom, x.bshift
	var rv uint64
	resumable := len(resume) >= 8
	if resumable {
		rv = binary.LittleEndian.Uint64(resume)
	}
	for ; i+dwDcoreStepWindow <= len(t); i++ {
		w := t[i : i+dwDcoreStepWindow]
		v := binary.LittleEndian.Uint64(w)
		nearby = resumable && rv == v || i+8 <= len(ahead) && binary.LittleEndian.Uint64(ahead[i:i+8]) == v
		idx := base + i
		word, bit := idx>>6, uint(idx&63)
		mask := uint64(1) << bit
		if memo.known[word]&mask != 0 {
			memo.hits++
			anchor = memo.present[word]&mask != 0
		} else {
			h := dwDcore_stepHash(w)
			m := dwDcore_stepBits(h)
			anchor = bloom[h>>shift]&m == m
			memo.known[word] |= mask
			if anchor {
				memo.present[word] |= mask
			}
			memo.misses++
		}
		if nearby || anchor {
			return i, nearby, anchor
		}
	}
	return -1, false, false
}

func TestBacklogAnchorMemo2719(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	current, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	recent, e := os.ReadFile("/tmp/zs-base231/zeros3.go")
	must(e)
	old, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-df70-source/zeros3.go")
	must(e)
	different, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src/cmd/compile/internal/ssa/rewriteAMD64.go")
	must(e)
	const n = 512 << 10
	panels := []struct {
		name         string
		base, target []byte
	}{{"recent", recent[:n], current[:n]}, {"older", old[:n], current[:n]}, {"unrelated", different[:min(len(different), n)], current[3*n : 4*n]}}
	locs := []int{32, 64, 128, 256}
	for _, panel := range panels {
		x, e := dwDcoreBuildIndex([][]byte{panel.base}, dwDcoreLocalParams(locs))
		must(e)
		if x.step == 0 {
			t.Fatal("not stepped")
		}
		var want [][]dwDcoreOp
		for _, l := range locs {
			want = append(want, x.MatchLocal(panel.target, l))
		}
		for rep := 0; rep < 5; rep++ {
			for j := 0; j < 2; j++ {
				arm := (j + rep) % 2
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				at := time.Now()
				var got [][]dwDcoreOp
				var memo anchorMemo2719
				if arm == 1 {
					memo.known = make([]uint64, (len(panel.target)+63)/64)
					memo.present = make([]uint64, len(memo.known))
				}
				for _, l := range locs {
					if arm == 0 {
						got = append(got, x.MatchLocal(panel.target, l))
					} else {
						got = append(got, matchStep2719(x, panel.target, l, &memo))
					}
				}
				wall := time.Since(at)
				runtime.ReadMemStats(&m1)
				if !reflect.DeepEqual(got, want) {
					t.Fatal("native exact ops", panel.name, arm)
				}
				for _, ops := range got {
					var reconstructed []byte
					for _, op := range ops {
						if op.Base < 0 {
							reconstructed = append(reconstructed, op.Lit...)
						} else {
							reconstructed = append(reconstructed, panel.base[op.Off:op.Off+op.N]...)
						}
					}
					if !bytes.Equal(reconstructed, panel.target) {
						t.Fatal("exact reconstruction")
					}
				}
				t.Logf("actual family=%s rep=%d arm=%d target=%d wall=%s alloc=%d memo hits=%d misses=%d", panel.name, rep, arm, len(panel.target), wall, m1.TotalAlloc-m0.TotalAlloc, memo.hits, memo.misses)
			}
		}
	}
}
