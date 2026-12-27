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

func TestBacklogProtectionConversion2511(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner source pin")
	}
	type column struct {
		len    int64
		sum    [32]byte
		place  int
		file   string
		offset int64
	}
	for _, n := range []int{512 << 10, 2 << 20, 8 << 20} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(filepath.Join(root, "store"))
			must(e)
			defer s.Close()
			must(s.CreateBucket("actual"))
			for i := 0; i < n; i += 65536 {
				_, e = s.PutObject("actual", fmt.Sprintf("source-%d", i), raw[i:min(n, i+65536)], "", nil)
				must(e)
			}
			s.sealSegments()
			rr, e := s.reachabilityScan(false, nil)
			must(e)
			if !rr.OK() {
				t.Fatal(rr.Issues)
			}
			_, e = s.repack(&rr, repackOptions{TargetBytes: int64(n) * 2, MaxLivePercent: 100, Compress: false, Layout: layoutLocality})
			must(e)
			snap := s.packSnap()
			var pick packInfo
			for i, p := range snap.packs {
				if !p.open && !snap.isGone(uint32(i)) && p.size > pick.size {
					pick = p
				}
			}
			if pick.size < 128<<10 {
				t.Fatal("need real pack", pick.size)
			}
			source, e := os.ReadFile(pick.path)
			must(e)
			if int64(len(source)) != pick.size {
				t.Fatal("pack size")
			}
			for _, local := range []bool{true, false} {
				t.Run(fmt.Sprint("local-", local), func(t *testing.T) {
					p := &protPlaces{beside: local}
					cfg := protectConfig{K: 4, Slice: protDefaultSlice, Column: protDefaultColumn}
					for j := 0; j <= 8; j++ {
						if local && j > 0 {
							break
						}
						dir := filepath.Join(root, fmt.Sprintf("place-%t-%d", local, j))
						must(os.MkdirAll(filepath.Join(dir, "tmp"), 0755))
						p.all = append(p.all, protPlace{dir: dir, group: fmt.Sprint(j), local: j == 0})
						if j > 0 {
							cfg.Domains = append(cfg.Domains, protDomainConf{Group: fmt.Sprint(j)})
						}
					}
					base := cfg.geomFor(pick.size, protNeed{m: 1})
					strong := cfg.geomFor(pick.size, protNeed{m: 2})
					whole := cfg.geomFor(pick.size, protNeed{m: 2, whole: true})
					fixed := base
					fixed.m = 2
					plans := []protGeom{base, strong, whole, fixed}
					all := map[protGeom][]column{}
					sets := map[protGeom]*protSet{}
					for _, g := range plans {
						if _, ok := all[g]; ok {
							continue
						}
						var st protEncodeStats
						touch := map[int]bool{}
						must(protEncodePack(pick.path, pick.id, g, local, p, nil, nil, &st, touch))
						for i := range touch {
							must(syncDir(p.all[i].dir))
						}
						ss, e := scanProtSets(p)
						must(e)
						var target *protSet
						for _, v := range ss[pick.id] {
							if v.is(g) {
								target = v
								break
							}
						}
						if target == nil || !target.complete(g, p, local) {
							t.Fatal("native set incomplete", g)
						}
						sets[g] = target
						cols := make([]column, g.k+g.m)
						for _, f := range target.files {
							path := filepath.Join(p.all[f.place].dir, f.name)
							fd, e := os.Open(path)
							must(e)
							m, e := readProtMeta(fd, f.size)
							must(e)
							if m.g != g {
								t.Fatal("native metadata exact")
							}
							for j := m.first; j < m.first+m.count; j++ {
								start := g.metaLen(m.first, m.count, m.all) + g.payload(m.first, j-m.first)
								b := make([]byte, g.colBytes(j))
								_, e := fd.ReadAt(b, start)
								must(e)
								for k, want := range m.sums[j] {
									a, z := g.span(j, k)
									if sha256.Sum256(b[a:z]) != want {
										t.Fatal("native slice digest")
									}
								}
								cols[j] = column{int64(len(b)), sha256.Sum256(b), f.place, path, start}
							}
							must(fd.Close())
						}
						all[g] = cols
						t.Logf("native pack=%s size=%d local=%v shape=%d+%d sourceReads=%d wrote=%d files=%d", pick.id, pick.size, local, g.k, g.m, st.ReadBytes, st.Written, st.Files)
					}
					for _, g := range plans[1:] {
						old, newc := all[base], all[g]
						var total, same, samePlace, parity int64
						reused := 0
						for j, c := range newc {
							if c.len == 0 {
								continue
							}
							total += c.len
							oldj := j
							if j >= g.k {
								oldj = base.k + j - g.k
							}
							if oldj < 0 || oldj >= len(old) {
								continue
							}
							o := old[oldj]
							if o.len == c.len && o.sum == c.sum {
								same += c.len
								reused++
								if j >= g.k {
									parity += c.len
								}
								if o.place == c.place {
									samePlace += c.len
								}
							}
						}
						if g.k == base.k && g.slice == base.slice && parity != base.colBytes(base.k) {
							t.Fatal("same geometry must retain parity row", base, g, parity)
						}
						t.Logf("conversion local=%v %d+%d→%d+%d actualNewPayload=%d exactReuse=%d samePlacement=%d parityReuse=%d columns=%d", local, base.k, base.m, g.k, g.m, total, same, samePlace, parity, reused)
						// Each actual successor is reopened with only native verified column sources, no old-shape metadata substitution.
						// In non-local controls remove up to two column references to exercise existing native recovery. In local
						// controls the original pack remains a source; do not claim independent whole-pack survival for k>m.
						rd, e := openProtSet(sets[g], p, map[bool]string{true: pick.path, false: ""}[local])
						must(e)
						if !local {
							for j := 0; j < g.m && j < g.k; j++ {
								rd.src[j] = nil
							}
						}
						got := make([]byte, len(source))
						_, e = rd.ReadAt(got, 0)
						must(e)
						if !bytes.Equal(got, source) {
							t.Fatal("exact native successor reconstruction")
						}
						rd.close()
						if !local && g.k == base.k {
							// Test-only use of existing verified identical column payloads: successor metadata still owns all
							// expected slice hashes; never reuse the prior profile's metadata or count a shared domain twice.
							rd, e = openProtSet(sets[g], p, "")
							must(e)
							prev, e := openProtSet(sets[base], p, "")
							must(e)
							for j := range min(len(rd.src), len(prev.src)) {
								if j < len(old) && j < len(newc) && old[j].len == newc[j].len && old[j].sum == newc[j].sum && slices.Equal(prev.sums[j], rd.sums[j]) {
									rd.src[j] = prev.src[j]
								}
							}
							for j := 0; j < g.m && j < g.k; j++ {
								rd.src[j] = nil
							}
							_, e = rd.ReadAt(got, 0)
							must(e)
							if !bytes.Equal(got, source) {
								t.Fatal("exact shared payload successor")
							}
							rd.close()
							prev.close()
						}
					}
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
