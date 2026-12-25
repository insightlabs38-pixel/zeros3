package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func td795Read(t *testing.T, version string) map[string][]byte {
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
	out := map[string][]byte{}
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg || h.Size < 8192 || h.Size > 512<<10 || !strings.HasSuffix(h.Name, ".d.ts") {
			continue
		}
		b, e := io.ReadAll(r)
		if e != nil || int64(len(b)) != h.Size {
			t.Fatal("member", e)
		}
		out[h.Name] = b
	}
	if _, e = io.Copy(io.Discard, g); e != nil {
		t.Fatal(e)
	}
	return out
}
func TestBacklogBundleAffinity798(t *testing.T) {
	for _, versions := range [][]string{{"2.0.9", "2.0.10", "2.1.1", "2.1.4"}, {"3.9.10", "4.0.8", "4.3.2", "4.3.3"}} {
		t.Run(strings.Join(versions, "_"), func(t *testing.T) {
			src := make([]map[string][]byte, len(versions))
			for i, v := range versions {
				src[i] = td795Read(t, v)
			}
			var names []string
			for k := range src[3] {
				n := 0
				for _, m := range src {
					if m[k] != nil {
						n++
					}
				}
				if n >= 3 {
					names = append(names, k)
				}
			}
			slices.Sort(names)
			if len(names) > 24 {
				names = names[:24]
			}
			if len(names) < 8 {
				t.Fatal("not enough members", len(names))
			}
			d := t.TempDir()
			save := smallObjectSegments
			smallObjectSegments = false
			defer func() { smallObjectSegments = save }()
			s, e := OpenStore(d)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			type body struct {
				key     string
				release int
				sum     [32]byte
			}
			var bodies []body
			for i, m := range src {
				for _, name := range names {
					b := m[name]
					if b == nil {
						continue
					}
					k := fmt.Sprintf("%d/%s", i, name)
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
					bodies = append(bodies, body{k, i, sha256.Sum256(b)})
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			co := defaultCompactOptions()
			co.TargetBytes, co.MinBytes, co.Compress = 64<<10, 1, false
			if _, e = compactStore(d, co); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(d)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			st := s.packSnap()
			owners := map[int32]map[string]struct{}{}
			mask := map[int32]uint8{}
			for _, b := range bodies {
				ent, m, e := s.headServed("b", b.key)
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, ent.size)
				if e != nil || sha256.Sum256(got) != b.sum {
					t.Fatal("exact original body", b.key, e)
				}
				_, full, e := s.HeadObject("b", b.key)
				if e != nil {
					t.Fatal(e)
				}
				if len(full.Chunks) == 0 {
					t.Fatal("native full manifest has no chunks")
				}
				for _, c := range full.Chunks {
					raw, e := hex.DecodeString(c.SHA256)
					if e != nil || len(raw) != 32 {
						t.Fatal("chunk identity", e)
					}
					var sum [32]byte
					copy(sum[:], raw)
					loc, ok := st.lookup(sum)
					if !ok {
						t.Fatal("input not in packed inventory", b.key)
					}
					if owners[loc.pack] == nil {
						owners[loc.pack] = map[string]struct{}{}
					}
					owners[loc.pack][b.key] = struct{}{}
					mask[loc.pack] |= 1 << b.release
				}
			}
			q, e := s.Verify(true)
			if e != nil || !q.OK() {
				t.Fatal("native deep", e, q.Issues)
			}
			idxByID := map[string]int32{}
			var cs []offloadMember
			for i, p := range st.packs {
				if mask[int32(i)] == 0 {
					continue
				}
				fi, e := os.Stat(p.path)
				if e != nil {
					t.Fatal(e)
				}
				cs = append(cs, offloadMember{info: p, mod: fi.ModTime()})
				idxByID[p.id] = int32(i)
			}
			if len(cs) < 8 {
				t.Fatal("not enough actual packs", len(cs))
			}
			for _, target := range []int64{256 << 10, 512 << 10, 1 << 20} {
				opt := DefaultRemoteOffloadOptions()
				opt.BundleBelow = target
				opt.BundleTarget = target
				opt.BundleSpan = 24 * time.Hour
				for mode := 0; mode < 3; mode++ {
					cands := slices.Clone(cs)
					for i := range cands {
						idx := idxByID[cands[i].info.id]
						switch mode {
						case 1:
							cands[i].cohort = remoteCohort(owners[idx], false)
						case 2:
							cands[i].cohort = fmt.Sprintf("%d", mask[idx]&3)
						}
					}
					gs := planRemoteObjects(cands, opt)
					unique := map[string]bool{}
					var objHits [4]int
					var stranded [3]int64
					var sizes int64
					for _, g := range gs {
						var total int64
						var bits uint8
						for _, c := range g {
							if unique[c.info.id] {
								t.Fatal("duplicate plan")
							}
							unique[c.info.id] = true
							total += c.info.size
							bits |= mask[idxByID[c.info.id]]
						}
						if len(g) > 1 && total > target {
							t.Fatal("group target")
						}
						sizes += total
						for k := 0; k < 4; k++ {
							if bits&(1<<k) != 0 {
								objHits[k]++
							}
						}
						// After retaining only later releases, count old-only pack bytes trapped beside still-live pack members.
						for stage := 1; stage <= 3; stage++ {
							keep := uint8(15) << stage
							var live int64
							for _, c := range g {
								if mask[idxByID[c.info.id]]&keep != 0 {
									live += c.info.size
								}
							}
							if live > 0 {
								stranded[stage-1] += total - live
							}
						}
					}
					if len(unique) != len(cs) {
						t.Fatal("plan coverage")
					}
					t.Logf("bundleaffinity798 target=%d mode=%d source_bodies=%d actual_packs=%d groups=%d pack_bytes=%d release_object_crossings=%v stranded_after_prefix=%v", target, mode, len(bodies), len(cs), len(gs), sizes, objHits, stranded)
				}
			}
		})
	}
}
