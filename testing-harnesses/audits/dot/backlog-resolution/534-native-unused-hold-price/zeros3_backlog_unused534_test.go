package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

type ts534Object struct {
	data []byte
	sum  [32]byte
}

func ts534Load(t *testing.T, version string) map[string]ts534Object {
	t.Helper()
	f, e := os.Open(filepath.Join("/tmp/zs-ts528-corpus", version+".tgz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	r := tar.NewReader(g)
	out := map[string]ts534Object{}
	var total int64
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
			continue
		}
		n := strings.TrimPrefix(h.Name, "package/")
		if n == h.Name || strings.Contains(n, "../") || h.Size < 0 || h.Size > 100<<20 {
			t.Fatalf("unexpected archive member %q", h.Name)
		}
		if _, ok := out[n]; ok {
			t.Fatal("duplicate archive member", n)
		}
		b, e := io.ReadAll(r)
		if e != nil || int64(len(b)) != h.Size {
			t.Fatal("exact member read", e)
		}
		out[n] = ts534Object{b, sha256.Sum256(b)}
		total += h.Size
	}
	if _, e = io.Copy(io.Discard, g); e != nil {
		t.Fatal("gzip completion", e)
	}
	t.Logf("registry package=%s files=%d bytes=%d", version, len(out), total)
	return out
}
func ts534CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func ts534Bytes(t *testing.T, dir string) (total, payload int64) {
	t.Helper()
	e := filepath.WalkDir(dir, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() && (d.Name() == "plan-cache" || d.Name() == "remote-cache") {
			return filepath.SkipDir
		}
		if !d.Type().IsRegular() {
			return nil
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		n := i.Sys().(*syscall.Stat_t).Blocks * 512
		total += n
		rel, e := filepath.Rel(dir, path)
		if e != nil {
			return e
		}
		first, _, _ := strings.Cut(rel, string(filepath.Separator))
		if (first == "packs" || first == "chunks" || first == "tiers") && !strings.HasSuffix(path, ".json") {
			payload += n
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return
}
func TestBacklogUnused534(t *testing.T) {
	t.Setenv("ZEROS3_PLAN_CACHE", "off")
	for _, f := range []struct{ name, v, b, l1, l2 string }{{"early", "2.1.4", "2.0.9", "2.1.4", "2.0.10"}, {"later", "4.3.3", "3.9.10", "4.3.3", "4.0.8"}} {
		t.Run(f.name, func(t *testing.T) {
			all := map[string]map[string]ts534Object{}
			for _, n := range []string{f.b, f.l1, f.l2} {
				all[n] = ts534Load(t, n)
			}
			for _, full := range []bool{true} {
				mem := func(ver string) map[string]ts534Object {
					if full {
						return all[ver]
					}
					m := map[string]ts534Object{}
					for _, n := range []string{"lib/typescript.js", "lib/tsc.js"} {
						x, ok := all[ver][n]
						if !ok {
							t.Fatal("missing F21 sampled file", n, ver)
						}
						m[n] = x
					}
					return m
				}
				for _, reserve := range []bool{false, true} {
					t.Run(fmt.Sprintf("full%v/res%v", full, reserve), func(t *testing.T) {
						dir := t.TempDir()
						cur := map[string]ts534Object{}
						hist := map[string][]ts534Object{}
						seen := map[string]bool{}
						put := func(s *Store, version string) {
							m := mem(version)
							keys := make([]string, 0, len(m))
							for k := range m {
								keys = append(keys, k)
							}
							slices.Sort(keys)
							for _, k := range keys {
								p := m[k]
								if old, ok := cur[k]; ok {
									hist[k] = append(hist[k], old)
								}
								done := s.beginOp()
								ing, e := s.ingestStream(bytes.NewReader(p.data), true, ingestOptions{size: int64(len(p.data)), overlapFlush: true})
								if e == nil {
									_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
								}
								done()
								if e != nil {
									t.Fatal("put", k, e)
								}
								cur[k] = p
								seen[k] = true
							}
						}
						stage := func(arrival bool) (int64, int64, time.Duration, int64) {
							s, e := OpenStore(dir)
							if e != nil {
								t.Fatal(e)
							}
							if !arrival {
								if e = s.CreateBucket("b"); e != nil {
									t.Fatal(e)
								}
								if reserve {
									put(s, f.b)
									for k, p := range cur {
										_, l1 := mem(f.l1)[k]
										_, l2 := mem(f.l2)[k]
										if !l1 && !l2 {
											if e = s.DeleteObject("b", k); e != nil {
												t.Fatal(e)
											}
											hist[k] = append(hist[k], p)
											delete(cur, k)
										}
									}
								}
								put(s, f.l2)
								put(s, f.l1)
							} else {
								put(s, f.v)
							}
							cpu, at := ts534CPU(), time.Now()
							pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "newest", AllowDelta: true, AllowRep: true, MaxDepth: 3, Workers: 1}, Profile: "archive", FastReencode: true}
							r, e := s.AuthorityOptimize(t.Context(), pol)
							if e != nil || r.Failed != 0 {
								t.Fatal("native archive optimization", e, r.Failed)
							}
							if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
								t.Fatal("native archive placement", e)
							}
							if e = s.Close(); e != nil {
								t.Fatal(e)
							}
							cost := ts534CPU() - cpu
							total, payload := ts534Bytes(t, dir)
							t.Logf("family=%s full=%v reservoir=%v arrival=%v total=%d payload=%d plan=%d deltas=%d maintCPU=%s wall=%s", f.name, full, reserve, arrival, total, payload, r.Planned.Bytes, r.Planned.Deltas, cost, time.Since(at))
							return total, payload, cost, r.Planned.Bytes
						}
						m0, p0, c0, _ := stage(false)
						// No later use in the historical observation window. Do not create a returning arrival.
						s, e := OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						defer s.Close()
						objects := 0
						for k := range seen {
							x, ok := cur[k]
							ent, sm, e := s.headServed("b", k)
							if ok {
								if e != nil || ent.size != int64(len(x.data)) {
									t.Fatal("current", k, e)
								}
								got, e := s.readServedRange(sm, 0, ent.size)
								if e != nil || sha256.Sum256(got) != x.sum {
									t.Fatal("exact current", k, e)
								}
								objects++
							} else if !errors.Is(e, errNoSuchKey) {
								t.Fatal("deleted current", k, e)
							}
							hs, _, e := s.ListVersions("b", k)
							if e != nil {
								t.Fatal(e)
							}
							want := map[[32]byte]int{}
							for _, p := range hist[k] {
								want[p.sum]++
							}
							for _, h := range hs {
								m, e := s.servedManifest(h.manifestUUID, h.manifestSHA256)
								if e != nil {
									t.Fatal(e)
								}
								got, e := s.readServedRange(m, 0, m.man.TotalLength)
								if e != nil {
									t.Fatal("history body", k, e)
								}
								sum := sha256.Sum256(got)
								if want[sum] <= 0 {
									t.Fatal("history exact", k)
								}
								want[sum]--
								objects++
							}
							for _, n := range want {
								if n != 0 {
									t.Fatal("history count", k)
								}
							}
						}
						vv, e := s.Verify(true)
						if e != nil || !vv.OK() {
							t.Fatal("native deep", e, vv.Issues)
						}
						t.Logf("UNUSED family=%s full=%v reservoir=%v m0=%d p0=%d maintCPU=%s exact_objects=%d", f.name, full, reserve, m0, p0, c0, objects)
					})
				}
			}
		})
	}
}
