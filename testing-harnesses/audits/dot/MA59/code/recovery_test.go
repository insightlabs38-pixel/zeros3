package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"runtime"
	"slices"
	"testing"
)

func TestMA59TargetReadRecovery(t *testing.T) {
	old := runtime.GOMAXPROCS(0)
	t.Cleanup(func() { runtime.GOMAXPROCS(old) })
	for _, shape := range []string{"delta", "sparse"} {
		for _, n := range []int{1, 4} {
			t.Run(fmt.Sprintf("%s/workers-%d", shape, n), func(t *testing.T) {
				runtime.GOMAXPROCS(n)
				l := newAuthLab(t)
				seed := b5Text(5900, 192<<10)
				var sums [4][32]byte
				for i := range sums {
					data := b5Mutate(seed, 5901+uint64(i), 5+2*i)
					if shape == "sparse" {
						v := make([]byte, 2<<20)
						copy(v[64<<10:], data[:96<<10])
						copy(v[1408<<10:], data[96<<10:])
						data = v
					}
					l.put(fmt.Sprintf("corpus-%d", i), data)
					sums[i] = sha256.Sum256(data)
				}
				ctx := t.Context()
				p := df24Policy(OptimizePolicy{Profile: "mixed"}).norm()
				p.Locality = []int{0, 32}
				p.SparseFiles = shape == "sparse"
				mult := 2
				if shape == "sparse" {
					mult = 1
				}
				build := func(p OptimizePolicy) (*rgGraph, *authMigrator, int32, []int32) {
					t.Helper()
					g, err := l.s.rgBuild(ctx, p)
					mustOK(t, err)
					m := &authMigrator{ctx: ctx, s: l.s, pol: p.AuthPolicy, wc: newAuthWinCache(authPlanWinCacheMax),
						idx: &authIdxCache{budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}}
					a := make([]int32, 0, 3)
					for _, sum := range sums {
						v, ok := g.idx[sum]
						if !ok {
							t.Fatalf("native manifest digest absent: %x", sum)
						}
						a = append(a, v)
					}
					return g, m, a[0], a[1:]
				}
				run := func(g *rgGraph, m *authMigrator, v int32, bases []int32) {
					t.Helper()
					comp := newCompressor(!p.PriceCurrentStorage)
					if shape == "sparse" {
						g.disc = &DiscoveryStats{}
						mustOK(t, g.sparseOpts(ctx, m, g.nodes[v], bases, comp))
					} else {
						mustOK(t, g.memOptsPar(ctx, m, v, rgCandSet{singles: bases}, comp))
					}
				}
				ref, rm, rv, rb := build(df24NoCache(p))
				run(ref, rm, rv, rb)
				if ref.encs != 3*mult || len(ref.nodes[rv].opts) < 3 {
					t.Fatalf("expected authentic trials and multiple viable options: trials=%d options=%d", ref.encs, len(ref.nodes[rv].opts))
				}
				// Prewarm a legitimate positive pair. It must still hit while the other two pairs are unavailable.
				pre, pm, pv, pb := build(p)
				run(pre, pm, pv, pb[:1])
				if pre.pc == nil || pre.pc.st.OptionMisses != 1 || pre.encs != mult {
					t.Fatalf("single positive seed failed: %v, encodes %d", pre.pc, pre.encs)
				}
				got, gm, gv, gb := build(p)
				// Model a completed flight from a contemporaneous transient local read error. No store bytes change.
				var failed authWinFlight
				failed.done, failed.err = make(chan struct{}), io.ErrUnexpectedEOF
				close(failed.done)
				k := authWinKey{sums[0], 0, -1}
				gm.wc.flight[k] = &failed
				run(got, gm, gv, gb)
				delete(gm.wc.flight, k)
				if gm.gaps != 1 || got.encs != 0 || got.pc.st.OptionHits != 1 || got.pc.st.OptionMisses != 2 {
					t.Fatalf("fault control mismatch: gaps=%d encodes=%d cache=%+v", gm.gaps, got.encs, got.pc.st)
				}
				warm, wm, wv, wb := build(p)
				run(warm, wm, wv, wb)
				a, b := df24Sig(warm), df24Sig(ref)
				opts := func(g *rgGraph, v int32) [][32]byte {
					var z [][32]byte
					for _, o := range g.nodes[v].opts {
						z = append(z, o.sum)
					}
					return z
				}
				if wm.gaps != 0 || warm.encs != 2*mult || warm.pc.st.OptionHits != 1 || !slices.Equal(opts(warm, wv), opts(ref, rv)) || a != b {
					t.Fatalf("recovery divergence: gaps=%d trials=%d hits=%d options=%d/%d graph=%x/%x", wm.gaps, warm.encs, warm.pc.st.OptionHits, len(warm.nodes[wv].opts), len(ref.nodes[rv].opts), a, b)
				}
				t.Logf("MA59RECOVERY shape=%s workers=%d gaps=1 recovered-encodes=%d positive-hits=%d graph=%x", shape, n, warm.encs, warm.pc.st.OptionHits, a)
			})
		}
	}
}
