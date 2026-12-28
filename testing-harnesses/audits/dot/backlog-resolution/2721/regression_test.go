package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogDisabledDemote2721(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	cur, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	recent, e := os.ReadFile("/tmp/zs-base231/zeros3.go")
	must(e)
	old, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-df70-source/zeros3.go")
	must(e)
	compiler, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src/cmd/compile/internal/ssa/rewriteAMD64.go")
	must(e)
	const n = 256 << 10
	for _, panel := range []struct {
		name         string
		base, target []byte
	}{{"recent", recent[:n], cur[:n]}, {"older", old[:n], cur[:n]}, {"compiler", compiler[:n], cur[3*n : 4*n]}} {
		for _, loc := range []int{0, 64} {
			ix, e := dwDcoreBuildIndex([][]byte{panel.base}, dwDcoreLocalParams([]int{loc}))
			must(e)
			ops := xdFromDw(ix.MatchLocal(panel.target, loc))
			bases := []xdSrc{{sha256.Sum256(panel.base), panel.base}}
			sum := sha256.Sum256(panel.target)
			for _, demote := range []bool{false, true} {
				o := xdEncOpts{coding: true, resid: true, demote: demote}
				want, refs, layout, e := xdEncodeFramedStock2721(bases, ops, panel.target, sum, 64<<10, 0, o)
				must(e)
				for rep := 0; rep < 4; rep++ {
					for j := 0; j < 2; j++ {
						arm := (rep + j) % 2
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						var got []byte
						var r []xdBaseRef
						var l [][]xdOp
						if arm == 0 {
							got, r, l, e = xdEncodeFramedStock2721(bases, ops, panel.target, sum, 64<<10, 0, o)
						} else {
							got, r, l, e = xdEncodeFramed(bases, ops, panel.target, sum, 64<<10, 0, o)
						}
						must(e)
						wall := time.Since(at)
						runtime.ReadMemStats(&b)
						if !bytes.Equal(got, want) || !reflect.DeepEqual(refs, r) || !reflect.DeepEqual(layout, l) {
							t.Fatal("exact producer bytes", panel.name, loc, demote)
						}
						h, more, e := xdParseHeader(got)
						must(e)
						if more || h.sha != sum || h.total != int64(len(got)) {
							t.Fatal("complete header")
						}
						var decoded []byte
						for i, f := range h.frames {
							q, e := xdDecodeFrame(&h, i, got[f.poff:f.poff+f.plen])
							must(e)
							for _, op := range q {
								if op.base < 0 {
									decoded = append(decoded, op.lit...)
									continue
								}
								if h.bases[op.base].SHA != bases[0].sha {
									t.Fatal("base identity")
								}
								v := panel.base[op.off : op.off+op.n]
								if op.res == nil {
									decoded = append(decoded, v...)
								} else {
									for j, x := range v {
										decoded = append(decoded, x+op.res[j])
									}
								}
							}
						}
						if !bytes.Equal(decoded, panel.target) {
							t.Fatal("exact native decoded target")
						}
						t.Logf("actual family=%s loc=%d demote=%v rep=%d arm=%d ops=%d envelope=%d wall=%s alloc=%d", panel.name, loc, demote, rep, arm, len(ops), len(got), wall, b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
		}
	}
}
