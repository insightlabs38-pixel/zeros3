package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeProtectionInventory2520(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner source")
	}
	for _, n := range []int{4096, 32768, 512 << 10} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(filepath.Join(root, "store"))
			must(e)
			defer s.Close()
			must(s.CreateBucket("actual"))
			_, e = s.PutObject("actual", "source", raw[:n], "", nil)
			must(e)
			s.sealSegments()
			snap := s.packSnap()
			var pk packInfo
			for i, p := range snap.packs {
				if !p.open && !snap.isGone(uint32(i)) && p.size > pk.size {
					pk = p
				}
			}
			if pk.size == 0 {
				t.Fatal("need actual sealed pack")
			}
			body, e := os.ReadFile(pk.path)
			must(e)
			for _, k := range []int{4, 16} {
				t.Run(fmt.Sprint(k), func(t *testing.T) {
					g := protGeom{k: k, m: 2, slice: protDefaultSlice, size: pk.size}
					p := &protPlaces{}
					cfg := protectConfig{K: k, Slice: g.slice, Column: protDefaultColumn}
					for j := 0; j <= k+g.m+1; j++ {
						dir := filepath.Join(root, fmt.Sprintf("p-%d-%d", k, j))
						must(os.MkdirAll(filepath.Join(dir, "tmp"), 0755))
						p.all = append(p.all, protPlace{dir: dir, group: fmt.Sprint(j), local: j == 0})
						if j > 0 {
							cfg.Domains = append(cfg.Domains, protDomainConf{Group: fmt.Sprint(j)})
						}
					}
					actual := cfg.geomFor(pk.size, protNeed{m: 2})
					zeros := 0
					for j := range g.k {
						if g.colBytes(j) == 0 {
							zeros++
						}
					}
					var st protEncodeStats
					must(protEncodePack(pk.path, pk.id, g, false, p, nil, nil, &st, map[int]bool{}))
					sets, e := scanProtSets(p)
					must(e)
					ss := sets[pk.id]
					if len(ss) != 1 {
						t.Fatal("sets")
					}
					ps := ss[0]
					if !ps.complete(g, p, false) {
						t.Fatal("complete actual native set")
					}
					check := func(label string, ss *protSet) (bool, bool) {
						t.Helper()
						estimate := ss.decodable(p)
						rd, e := openProtSet(ss, p, "")
						actual := false
						if e == nil {
							out := make([]byte, len(body))
							_, e = rd.ReadAt(out, 0)
							if e == nil {
								if !bytes.Equal(out, body) {
									t.Fatal("native read mismatch")
								}
								actual = true
							}
							rd.close()
						}
						_, _, e2 := protRecords(ss, p)
						if actual && e2 != nil {
							t.Fatal("native actual index proof", e2)
						}
						legacy := 0
						for _, f := range ss.files {
							if p.all[f.place].local {
								legacy += ss.m
							} else {
								legacy++
							}
						}
						if estimate != actual {
							t.Fatal("geometry estimate vs exact actual producer restore", label, estimate, actual)
						}
						if actual {
							r, _, _, e := protSetReadAny(pk.id, map[string][]*protSet{pk.id: {ss}}, p)
							must(e)
							r.close()
						}
						t.Logf("native legacy=%v geometry=%v actual=%v possible=%v", legacy >= ss.k, estimate, actual, ss.possible(p))
						t.Logf("pack=%d selectedShape=%d+%d explicit=%d+%d emptyData=%d variant=%s fileCount=%d heuristic=%t actualNativeFull=%t indexOK=%t", pk.size, actualShapeK2512(cfg, pk.size), 2, g.k, g.m, zeros, label, len(ss.files), estimate, actual, e2 == nil)
						return estimate, actual
					}
					estimate, ok := check("complete", ps)
					if !ok {
						t.Fatal("complete real native restore")
					}
					if !estimate {
						t.Fatal("complete native shape must be structurally eligible")
					}
					// Actual maintenance can preserve a second copy of a column when a move is interrupted between copy and deletion.
					// Duplicate native file into spare disposable same-device path, then select an inventory with only copies/other
					// real distinct columns. No alterations to file contents or metadata.
					first := ps.files[0]
					for _, f := range ps.files {
						if f.first == 0 {
							first = f
							break
						}
					}
					spare := len(p.all) - 1
					from := filepath.Join(p.all[first.place].dir, first.name)
					to := filepath.Join(p.all[spare].dir, first.name)
					_, e = protCopyFile(from, filepath.Join(p.all[spare].dir, "tmp"), to, func(path string) error { return protFileSound(path, first) })
					must(e)
					scanned, e := scanProtSets(p)
					must(e)
					dup := scanned[pk.id][0]
					if len(dup.files) != len(ps.files)+1 {
						t.Fatal("actual duplicate")
					}
					check("duplicate-copy-complete", dup)
					// A loss of more nonzero data columns than m remains unavailable, regardless of duplicate file count.
					broken := *dup
					broken.files = slices.DeleteFunc(slices.Clone(dup.files), func(f protFile) bool { return f.first >= 1 && f.first <= 3 && g.colBytes(f.first) > 0 })
					check("copy-and-three-loss", &broken)
					// A legitimate two-column loss from nonzero domains.
					degraded := *ps
					degraded.files = slices.DeleteFunc(slices.Clone(ps.files), func(f protFile) bool { return f.first < 2 })
					_, ok = check("two-loss", &degraded)
					if !ok {
						t.Fatal("known recoverable real two-column loss")
					}
					t.Logf("ordinary selected auto shape=%d+%d explicit=%d+%d", actual.k, actual.m, g.k, g.m)
					transient := *ps
					transient.files = []protFile{first}
					hold := from + ".test-hold"
					must(os.Rename(from, hold))
					eligible, known := transient.columnInventory(p)
					if eligible || known || !transient.possible(p) {
						t.Fatal("uncertain retention contract", eligible, known)
					}
					must(os.Rename(hold, from))
					ld := filepath.Join(root, fmt.Sprintf("local-%d", k))
					must(os.MkdirAll(filepath.Join(ld, "tmp"), 0755))
					lp := &protPlaces{all: []protPlace{{dir: ld, local: true}}, beside: true}
					must(protEncodePack(pk.path, pk.id, g, true, lp, nil, nil, &protEncodeStats{}, map[int]bool{}))
					ls, e := scanProtSets(lp)
					must(e)
					lset := ls[pk.id][0]
					rd, e := openProtSet(lset, lp, "")
					must(e)
					got := make([]byte, len(body))
					_, e = rd.ReadAt(got, 0)
					rd.close()
					restored := e == nil
					if restored && !bytes.Equal(got, body) {
						t.Fatal("exact local native pack")
					}
					if lset.decodable(lp) != restored {
						t.Fatal("local aggregate geometry", lset.decodable(lp), restored)
					}
					t.Logf("local aggregate k=%d m=%d empty=%d legacy=%t corrected=%t actual=%t", g.k, g.m, zeros, g.m >= g.k, lset.decodable(lp), restored)
				})
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
func actualShapeK2512(c protectConfig, n int64) int { return c.geomFor(n, protNeed{m: 2}).k }
