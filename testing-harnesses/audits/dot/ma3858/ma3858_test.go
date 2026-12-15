package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"runtime"
	"testing"
	"time"
)

var ma3858Mode int

func TestMA3858StructuralBreakEven(t *testing.T) {
	defer func() { ma3858Mode = 0 }()
	for _, family := range []string{"car1", "car2", "tar"} {
		t.Run(family, func(t *testing.T) {
			var raw []byte
			kind := repKindCAR
			if family == "tar" {
				raw = b8Tar(t, b8Tree(7, 24), 1700000100)
				kind = repKindConcat
			} else {
				blocks := repTestBlocks(64, 34<<10, 3814)
				raw = repTestCAR(blocks)
				if family == "car2" {
					raw = repTestCARv2(raw, blocks)
				}
			}
			size := int64(len(raw))
			l := newAuthLab(t)
			key := "current." + family
			l.put(key, raw)
			mc := map[[32]byte][]byte{}
			root, _, e := l.s.repConstructMem(l.man(key), bytes.NewReader(raw), nil, 0, true, mc)
			mustOK(t, e)
			rep, e := unmarshalRep(mc[root.Rep], repProdLimits)
			mustOK(t, e)
			if rep.Kind != kind {
				t.Fatal("unexpected producer fallback")
			}
			mustOK(t, l.s.repStageMem(root, mc))
			sha := sha256Sum(raw)
			rec, e := l.s.authLoad(sha)
			mustOK(t, e)
			gen := uint64(1)
			if rec != nil {
				gen = rec.Gen + 1
			}
			base := &authRecord{SHA: sha, Size: size, Gen: gen, Form: authFormRep, Root: root}
			_, _, e = l.s.authProveContext(context.Background(), base, nil, 0)
			mustOK(t, e)
			mustOK(t, l.s.authPublish(base))
			var sequential, roaming [][2]int64
			for a := int64(0); a < size; a += 64 << 10 {
				sequential = append(sequential, [2]int64{a, min(64<<10, size-a)})
			}
			for i := range 64 {
				roaming = append(roaming, [2]int64{(int64(i) * 198371) % (size - 4096), 4096})
			}
			spray := make([][2]int64, 0, 128)
			for i := range 128 {
				spray = append(spray, [2]int64{(int64(i) * 109117) % (size - 128), 128})
			}
			cluster := make([][2]int64, 128)
			for i := range cluster {
				cluster[i] = [2]int64{2048 + int64(i%3)*128, 128}
			}
			shapes := []struct {
				name  string
				spans [][2]int64
				short bool
			}{
				{"small", [][2]int64{{size / 3, 4096}}, true},
				{"near-whole", [][2]int64{{333, size - 666}}, false},
				{"full-64KiB", sequential, false},
				{"roaming", roaming, false},
				{"spray-16KiB", spray, true},
				{"clustered-16KiB", cluster, true},
			}
			work := func(segments [][2]int64, out []byte, short bool) (int64, bool) {
				ctx := l.s.newAuthCtx()
				ctx.ranged = true
				ctx.sparse = true
				ctx.structuredRange = short
				defer ctx.close()
				a, _, e := ctx.body(sha, size, 1)
				mustOK(t, e)
				b, ok := a.(*authRepBody)
				if !ok {
					t.Fatal("real Authoritative rep body was not entered")
				}
				for _, p := range segments {
					dst := out[:p[1]]
					mustOK(t, authReadFull(b, dst, p[0]))
					if !bytes.Equal(dst, raw[p[0]:p[0]+p[1]]) {
						t.Fatal("direct exact bytes differ")
					}
				}
				if cap(b.ma3858Data) > 256<<10 {
					t.Fatal("unbounded retained verified extent")
				}
				return ctx.fetched, b.data != nil
			}
			outs := make([]byte, size)
			for _, warm := range []bool{false, true} {
				cap := int64(0)
				if warm {
					cap = 32 << 20
				}
				l.s.SetAuthorityCache(cap)
				if warm {
					ma3858Mode = 0
					_, material := work(shapes[0].spans, outs, true)
					if !material || len(l.s.authCacheGet("obj:"+hex.EncodeToString(sha[:]))) != len(raw) {
						t.Fatal("warm body never admitted")
					}
				}
				for _, shape := range shapes {
					rounds := 5
					if testRace {
						rounds = 1
					}
					for i := range rounds {
						for a := range 3 {
							arm := [3]int{0, 3, 4}[(a+i)%3]
							ma3858Mode = arm
							var x, y runtime.MemStats
							runtime.ReadMemStats(&x)
							start := time.Now()
							fetched, whole := work(shape.spans, outs, shape.short)
							ns := time.Since(start).Nanoseconds()
							runtime.ReadMemStats(&y)
							if whole != (arm == 0 || (arm >= 2 && !shape.short) || (arm >= 3 && warm)) {
								t.Fatal("materialization path not exercised")
							}
							t.Logf("MA3858 price name=%s warm=%t shape=%s round=%d arm=%d ns=%d alloc=%d fetch=%d calls=%d", family, warm, shape.name, i, arm, ns, y.TotalAlloc-x.TotalAlloc, fetched, len(shape.spans))
						}
					}
				}
			}
			t.Logf("MA3858 exact: %s validated cold and primed structural-base reads", family)
		})
	}
}
