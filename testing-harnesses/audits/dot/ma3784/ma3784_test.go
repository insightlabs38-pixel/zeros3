package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

var ma3784Range bool

func ma3784Fixture(t *testing.T, family string) ([]byte, repKind) {
	t.Helper()
	switch family {
	case "car1":
		return repTestCAR(repTestBlocks(64, 34<<10, 3784)), repKindCAR
	case "car2":
		bs := repTestBlocks(64, 34<<10, 3785)
		return repTestCARv2(repTestCAR(bs), bs), repKindCAR
	default:
		return b8Tar(t, b8Tree(7, 24), 1700000000), repKindConcat
	}
}

func TestMA3784NestedRange(t *testing.T) {
	defer func() { ma3784Range = false }()
	for _, family := range []string{"car1", "car2", "tar"} {
		t.Run(family, func(t *testing.T) {
			raw, kind := ma3784Fixture(t, family)
			if len(raw) < 400<<10 {
				t.Fatalf("fixture too small: %d", len(raw))
			}
			l := newAuthLab(t)
			baseKey := "base." + family
			l.put(baseKey, raw)
			mc := map[[32]byte][]byte{}
			root, _, e := l.s.repConstructMem(l.man(baseKey), bytes.NewReader(raw), nil, 0, true, mc)
			mustOK(t, e)
			rep, e := unmarshalRep(mc[root.Rep], repProdLimits)
			mustOK(t, e)
			if rep.Kind != kind {
				t.Fatalf("wrong source kind %d vs %d", rep.Kind, kind)
			}
			mustOK(t, l.s.repStageMem(root, mc))
			sha := sha256Sum(raw)
			old, e := l.s.authLoad(sha)
			mustOK(t, e)
			gen := uint64(1)
			if old != nil {
				gen = old.Gen + 1
			}
			base := &authRecord{SHA: sha, Size: int64(len(raw)), Gen: gen, Form: authFormRep, Root: root}
			_, _, e = l.s.authProveContext(context.Background(), base, nil, 0)
			mustOK(t, e)
			mustOK(t, l.s.authPublish(base))
			ref := []xdBaseRef{{sha, int64(len(raw))}}
			const unit = 32 << 10
			const frames = 16
			var target []byte
			progs := make([][]byte, 0, frames)
			spans := make([]int64, 0, frames)
			for j := range frames {
				off := (j * 198493) % (len(raw) - unit)
				p := binary.AppendUvarint(binary.AppendUvarint(binary.AppendUvarint([]byte{1}, 0), uint64(off)), unit)
				p = append(p, 0, 1, byte(j+23))
				progs = append(progs, p)
				spans = append(spans, unit+1)
				target = append(target, raw[off:off+unit]...)
				target = append(target, byte(j+23))
			}
			l.put("target.data", target)
			bodyHash := sha256Sum(target)
			blob := df106Envelope(int64(len(target)), bodyHash, ref, spans, progs)
			pieces, e := l.s.authWritePieces(context.Background(), blob)
			mustOK(t, e)
			old, e = l.s.authLoad(bodyHash)
			mustOK(t, e)
			gen = 1
			if old != nil {
				gen = old.Gen + 1
			}
			applied := &authRecord{SHA: bodyHash, Size: int64(len(target)), Gen: gen, Form: authFormDelta, Depth: 1, Bases: ref, Pieces: pieces}
			_, _, e = l.s.authProveContext(context.Background(), applied, nil, 0)
			mustOK(t, e)
			mustOK(t, l.s.authPublish(applied))
			read := gf2SignedReader(t, l)
			rounds, repeat := 5, 12
			if testRace || os.Getenv("MA3784_RACE") == "1" {
				rounds, repeat = 1, 4
			}
			for r := 0; r < rounds; r++ {
				arms := []int{0, 1, 2}
				if r%2 != 0 {
					arms = []int{2, 1, 0}
				}
				for _, a := range arms {
					ma3784Range = a == 1
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					start := time.Now()
					var demands, gets int64
					materialized := 0
					for j := range repeat {
						ctx := l.s.newAuthCtx()
						ctx.sparse = true
						ctx.structuredRange = true
						b, _, e := ctx.body(bodyHash, int64(len(target)), 1)
						mustOK(t, e)
						p := make([]byte, 4096)
						off := (j*34711 + 241) % (len(target) - len(p))
						mustOK(t, authReadFull(b, p, int64(off)))
						if !bytes.Equal(p, target[off:off+len(p)]) {
							t.Fatal("nested direct range bytes changed")
						}
						z, ok := ctx.open[sha].(*authRepBody)
						if !ok {
							t.Fatal("nested authentic representation base not entered")
						}
						if z.data != nil {
							materialized++
						}
						ctx.close()
						demands += ctx.fetched
						gets += ctx.st.pieceReads.Load()
					}
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&after)
					if !ma3784Range && materialized != repeat {
						t.Fatal("stock did not exercise materialization")
					}
					if ma3784Range && materialized != 0 {
						t.Fatal("candidate did not use native base ranges")
					}
					t.Logf("MA3784 price family=%s size=%d r=%d arm=%d ns=%d alloc=%d fetched=%d calls=%d materialized=%d", family, len(raw), r, a, ns, after.TotalAlloc-before.TotalAlloc, demands, gets, materialized)
				}
			}
			for _, on := range []bool{false, true} {
				ma3784Range = on
				cnt := l.s.auth.rangeReads.Load()
				fall := l.s.auth.fallbacks.Load()
				for _, off := range []int{0, unit - 27, 2*unit + 31, len(target) - 4096} {
					if p := read("target.data", off, 4096); !bytes.Equal(p, target[off:off+4096]) {
						t.Fatal("signed descendant bytes changed")
					}
				}
				if p := read("target.data", 0, 0); !bytes.Equal(p, target) {
					t.Fatal("whole signed descendant bytes changed")
				}
				if l.s.auth.rangeReads.Load()-cnt != 4 || l.s.auth.fallbacks.Load() != fall {
					t.Fatal("signed descendants did not use authoritative route")
				}
			}
			t.Logf("MA3784 exact: %s explicitly proved and published structural base and signed delta", fmt.Sprint(kind))
		})
	}
}
