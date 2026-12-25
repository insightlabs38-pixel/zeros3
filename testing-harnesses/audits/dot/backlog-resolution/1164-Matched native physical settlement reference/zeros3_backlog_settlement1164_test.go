package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func metadata1164Physical(t *testing.T, dir string) (int64, int64) {
	t.Helper()
	var logical, allocated int64
	if e := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.Type().IsRegular() {
			return nil
		}
		fi, e := d.Info()
		if e != nil {
			return e
		}
		logical += fi.Size()
		allocated += fi.Sys().(*syscall.Stat_t).Blocks * 512
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	return logical, allocated
}

func TestBacklogSettlement1164(t *testing.T) {
	t.Setenv("ZEROS3_PLAN_CACHE", "off")
	root := os.Getenv("ZEROS3_BACKLOG_1164_ROOT")
	var src [][]byte
	for _, name := range []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "acf2bf82de896654b4f975ba9620f85de9106e7e"} {
		b, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus", name+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("fixture %s %d %x", name, len(b), sha256.Sum256(b))
		src = append(src, b)
	}
	for _, small := range []int{0, 256} {
		for _, apply := range []bool{false, true} {
			t.Run(fmt.Sprintf("control=%d/apply=%v", small, apply), func(t *testing.T) {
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
				cur := map[string][32]byte{}
				hist := map[string][][32]byte{}
				put := func(key string, b []byte) {
					t.Helper()
					if old, ok := cur[key]; ok {
						hist[key] = append(hist[key], old)
					}
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
					cur[key] = sha256.Sum256(b)
				}
				for _, b := range src {
					for i := 0; i < 12; i++ {
						off := i * 320 * 1024
						put(fmt.Sprintf("family/%02d", i), b[off:off+256*1024])
					}
				}
				for i := 0; i < small; i++ {
					off := i * 4096
					put(fmt.Sprintf("control/%03d", i), src[0][off:off+4096])
				}
				verify := func() {
					for k, w := range cur {
						ent, m, e := s.headServed("b", k)
						if e != nil {
							t.Fatal(e)
						}
						b, e := s.readServedRange(m, 0, ent.size)
						if e != nil || sha256.Sum256(b) != w {
							t.Fatal("current", k, e)
						}
						hs, _, e := s.ListVersions("b", k)
						if e != nil {
							t.Fatal(e)
						}
						want := map[[32]byte]int{}
						for _, v := range hist[k] {
							want[v]++
						}
						for _, v := range hs {
							m, e := s.servedManifest(v.manifestUUID, v.manifestSHA256)
							if e != nil {
								t.Fatal(e)
							}
							b, e := s.readServedRange(m, 0, m.man.TotalLength)
							if e != nil {
								t.Fatal(e)
							}
							sum := sha256.Sum256(b)
							if want[sum] <= 0 {
								t.Fatal("history", k)
							}
							want[sum]--
						}
						for _, n := range want {
							if n != 0 {
								t.Fatal("missing history", k)
							}
						}
					}
					v, e := s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal("native deep", e, v.Issues)
					}
				}
				stats := func(phase string) {
					t.Helper()
					a, e := s.computeStats(statsScope{})
					if e != nil {
						t.Fatal(e)
					}
					p, e := s.computeStats(statsScope{bucket: "b", prefix: "family/"})
					if e != nil {
						t.Fatal(e)
					}
					l, alloc := metadata1164Physical(t, dir)
					for _, x := range []struct {
						scope string
						v     StatsResult
					}{{"whole", a}, {"family", p}} {
						j, e := json.Marshal(x.v)
						if e != nil {
							t.Fatal(e)
						}
						t.Logf("metadata1164 small=%d apply=%v phase=%s scope=%s physical_logical=%d physical_allocated=%d stats=%s", small, apply, phase, x.scope, l, alloc, j)
					}
				}
				report := func(phase string, r OptimizeReport) {
					if r.Failed != 0 {
						t.Fatal("optimizer failure", r.Failed)
					}
					j, e := json.Marshal(struct {
						Current, Planned, CDCOnly        OptimizeState
						Nodes, Options, Applied, Retired int
					}{r.Current, r.Planned, r.CDCOnly, r.Nodes, r.Options, r.Applied, r.Retired})
					if e != nil {
						t.Fatal(e)
					}
					t.Logf("metadata1164 small=%d apply=%v phase=%s optimizer=%s", small, apply, phase, j)
				}
				verify()
				stats("ingested")
				p := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "newest", AllowDelta: true, AllowRep: true, MaxDepth: 3, Workers: 1, Bucket: "b", Prefix: "family/"}, Profile: "archive", FastReencode: true, Locality: []int{32}, Algorithm: "local"}
				r, e := s.AuthorityOptimize(t.Context(), p)
				if e != nil {
					t.Fatal(e)
				}
				report("planned", r)
				stats("after-plan")
				p.Apply = apply
				r, e = s.AuthorityOptimize(t.Context(), p)
				if e != nil {
					t.Fatal(e)
				}
				report("applied", r)
				if apply && r.Applied == 0 {
					t.Fatal("no actual candidate publication")
				}
				verify()
				stats("after-apply")
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s = nil
				if _, e = gcCollect(dir, true); e != nil {
					t.Fatal("fixture-only collection", e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				verify()
				stats("after-gc")
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s = nil
				rr, e := repackStore(dir, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 90, Compress: true, Recompress: true, KeepUnchanged: true, MinBenefit: .01})
				if e != nil {
					t.Fatal("identical native settlement", e)
				}
				j, e := json.Marshal(rr)
				if e != nil {
					t.Fatal(e)
				}
				t.Logf("metadata1164 small=%d apply=%v phase=repack-result report=%s", small, apply, j)
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				verify()
				stats("after-repack")
				p.Apply = false
				r, e = s.AuthorityOptimize(t.Context(), p)
				if e != nil {
					t.Fatal(e)
				}
				report("after-repack-plan", r)
			})
		}
	}
}
