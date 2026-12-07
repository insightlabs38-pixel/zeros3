package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"
)

func TestMA461SeekModel(t *testing.T) {
	p, e := os.ReadFile(os.Getenv("MA461_INPUT"))
	mustOK(t, e)
	l := newAuthLab(t)
	l.put("mixed.zst", p)
	root, _ := reachRoot(t, l, "mixed.zst")
	sk, ok := seekOf(t, l.s, root).(*zsSeek)
	if !ok {
		t.Fatal("native zstd seeker absent")
	}
	raw, lastModel := -1, -1
	for i := len(sk.segs) - 1; i >= 0; i-- {
		sg := sk.segs[i]
		if sg.block < 0 {
			continue
		}
		k := sk.s.Frames[sg.frame].Blocks[sg.block]
		if k.Model {
			lastModel = i
		}
		if k.Type == repZSBlockRaw && lastModel > i {
			raw = i
			break
		}
	}
	if raw < 0 || lastModel < 0 {
		t.Fatal("native fixture has no raw → model transition")
	}
	t.Logf("selected raw segment %d, next modeled segment %d", raw, lastModel)
	for _, reach := range []bool{true, false} {
		t.Run(fmt.Sprintf("reach=%v", reach), func(t *testing.T) {
			zsIgnoreReach = !reach
			defer func() { zsIgnoreReach = false }()
			for _, r := range []struct {
				name   string
				pos, n int64
			}{
				{"raw-only", sk.segs[raw].off + 7, 4096},
				{"through-model", sk.segs[raw].off + 7, sk.segs[lastModel].off - sk.segs[raw].off + 1024},
				{"model-only", sk.segs[lastModel].off + 7, 4096},
			} {
				t.Run(r.name, func(t *testing.T) {
					r.n = min(r.n, int64(len(p))-r.pos)
					var pl, unit int64
					repSourceObserver = func(_ repReadStats, c repCodecTrace) { pl += c.PlainBytes; unit += c.UnitBytes }
					l.s.purgeReadCaches()
					l.s.rep.rc.Store(nil)
					v, e := seekRead(t, l.s, root, r.pos, r.n)
					repSourceObserver = nil
					mustOK(t, e)
					if !bytes.Equal(v, p[r.pos:r.pos+r.n]) {
						t.Fatal("range identity")
					}
					y := testing.Benchmark(func(b *testing.B) {
						b.ReportAllocs()
						for b.Loop() {
							v, e := seekRead(t, l.s, root, r.pos, r.n)
							if e != nil || !bytes.Equal(v, p[r.pos:r.pos+r.n]) {
								b.Fatalf("range %v", e)
							}
						}
					})
					t.Logf("MA461 %s reach=%v output_B=%d plain_B=%d unit_B=%d ns=%d alloc_B=%d alloc_n=%d", r.name, reach, r.n, pl, unit, y.NsPerOp(), y.AllocedBytesPerOp(), y.AllocsPerOp())
				})
			}
		})
	}
}
