package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func residCPU1167() int64 {
	var x syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &x)
	return x.Utime.Nano() + x.Stime.Nano()
}
func TestBacklogModelResid1167(t *testing.T) {
	t.Setenv("ZEROS3_PLAN_CACHE", "off")
	root := os.Getenv("ZEROS3_BACKLOG_1167_ROOT")
	groups := []struct {
		name  string
		paths []string
	}{
		{"go", []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"}},
		{"elf", []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"}},
		{"dex", []string{"dex111-corpus/loop-20300.dex", "dex111-corpus/loop-20301.dex", "dex111-corpus/loop-20302.dex"}},
	}
	for _, group := range groups {
		t.Run(group.name, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			var bodies [][]byte
			keys := []string{"v0", "v1", "v2"}
			for i, p := range group.paths {
				src, e := os.ReadFile(filepath.Join(root, p))
				if e != nil || len(src) < 2<<20 {
					t.Fatal(e)
				}
				b := bytes.Clone(src[:2<<20])
				t.Logf("modelresid1167 source=%s full=%x slice=%x", p, sha256.Sum256(src), sha256.Sum256(b))
				bodies = append(bodies, b)
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", keys[i], ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			verify := func() {
				for i, k := range keys {
					ent, m, e := s.headServed("b", k)
					if e != nil {
						t.Fatal(e)
					}
					got, e := s.readServedRange(m, 0, ent.size)
					if e != nil || !bytes.Equal(got, bodies[i]) {
						t.Fatal("source body", k, e)
					}
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal("deep", e, v.Issues)
				}
			}
			p := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "newest", AllowDelta: true, AllowRep: false, MaxDepth: 3, Workers: 1}, Profile: "archive", FastReencode: true, Locality: []int{32}, Algorithm: "local"}
			for _, phase := range []string{"ingested", "optimized"} {
				if phase == "optimized" {
					p.Apply = true
					r, e := s.AuthorityOptimize(t.Context(), p)
					if e != nil || r.Failed != 0 {
						t.Fatal(e, r.Failed)
					}
					t.Logf("modelresid1167 family=%s publication applied=%d planned=%d current=%d", group.name, r.Applied, r.Planned.Bytes, r.Current.Bytes)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s = nil
					if _, e = gcCollect(dir, true); e != nil {
						t.Fatal(e)
					}
					if _, e = repackStore(dir, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 90, Compress: true, Recompress: true, KeepUnchanged: true, MinBenefit: .01}); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					p.Apply = false
				}
				verify()
				type sample struct {
					i      int
					off, n int64
					pred   float64
					f      rgFeatures
					dep    int
					whole  bool
				}
				var samples []sample
				g, e := s.rgBuild(t.Context(), p.norm())
				if e != nil {
					t.Fatal(e)
				}
				if e = g.generate(t.Context()); e != nil {
					g.close()
					t.Fatal(e)
				}
				ev := newRGEval(g, g.currentSel())
				for i, b := range bodies {
					v, ok := g.idx[sha256.Sum256(b)]
					if !ok || g.nodes[v].curOpt < 0 {
						g.close()
						t.Fatal("no actual selected model node", i)
					}
					dep := ev.depth(v)
					for _, n := range []int64{4096, 65536} {
						for _, k := range []int64{1, 3} {
							off := (int64(len(b)) - n) * k / 4
							rs := g.readStats(ev, v, off, off+n)
							samples = append(samples, sample{i, off, n, rs.US, rs.f, dep, false})
						}
					}
					samples = append(samples, sample{i: i, off: 0, n: int64(len(b)), pred: g.wholeCost(ev, v), dep: dep, whole: true})
				}
				g.close()
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s = nil
				for rot := range 3 {
					for j := range samples {
						q := samples[(j+rot*3)%len(samples)]
						s, e = OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						cpu, at := residCPU1167(), time.Now()
						_, m, e := s.headServed("b", keys[q.i])
						if e != nil {
							t.Fatal(e)
						}
						got, e := s.readServedRange(m, q.off, q.off+q.n)
						wall, used := time.Since(at).Nanoseconds(), residCPU1167()-cpu
						if e != nil || !bytes.Equal(got, bodies[q.i][q.off:q.off+q.n]) {
							t.Fatal("exact timed native read", e)
						}
						t.Logf("modelresid1167 family=%s phase=%s key=%d whole=%t off=%d n=%d rot=%d modeled_us=%.6f nodes=%d r0=%d r1=%d infl0=%d infl1=%d raw0=%d raw1=%d depth=%d wall_ns=%d cpu_ns=%d", group.name, phase, q.i, q.whole, q.off, q.n, rot, q.pred, q.f.nodes, q.f.rec[0], q.f.rec[1], q.f.infl[0], q.f.infl[1], q.f.raw[0], q.f.raw[1], q.dep, wall, used)
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
						s = nil
					}
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				verify()
			}
		})
	}
}
