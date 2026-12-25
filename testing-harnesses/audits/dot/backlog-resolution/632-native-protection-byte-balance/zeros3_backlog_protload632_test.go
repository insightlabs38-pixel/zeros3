package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBacklogProtectionBalanced632(t *testing.T) {
	for _, profile := range []struct {
		domains int
		paired  bool
	}{{8, false}, {10, false}, {8, true}} {
		domains := profile.domains
		t.Run(fmt.Sprintf("%d-paired%t", domains, profile.paired), func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "store")
			s, e := OpenStore(root)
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
			old, oldMin := segTargetBytes, segMinSealBytes
			defer func() { segTargetBytes, segMinSealBytes = old, oldMin }()
			for k, target := range []int64{256 << 10, 1 << 20, 4 << 20} {
				segTargetBytes, segMinSealBytes = target, target/4
				versions := []string{"2.0.9", "3.9.10", "4.3.3"}
				whole, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_632_TS"), versions[k]+".tgz"))
				if e != nil {
					t.Fatal(e)
				}
				put := func(key string, body []byte) {
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
				}
				for i, off := 0, 0; off < len(whole); i++ {
					size := min(len(whole)-off, ((i*31337)%300000)+4096)
					put(fmt.Sprintf("real/%d/%06d", k, i), whole[off:off+size])
					off += size
				}
				rng := rand.New(rand.NewPCG(uint64(632+k), 19))
				for i := 0; i < 64; i++ {
					size := ((i * 65537) % 260000) + 1024
					body := make([]byte, size)
					for j := range body {
						if i%3 == 0 {
							body[j] = byte(rng.Uint32())
						} else {
							body[j] = byte((j + i) % 251)
						}
					}
					put(fmt.Sprintf("control/%d/%06d", k, i), body)
				}
				s.sealSegments()
			}
			segTargetBytes, segMinSealBytes = old, oldMin
			deep, e := s.Verify(true)
			if e != nil || !deep.OK() {
				t.Fatal("original native source deep", e, deep.Issues)
			}
			sourceFiles, e := listPackInventory(s.root, s.formatSnapshot().StoreFormatVersion)
			if e != nil || len(sourceFiles) < 20 {
				t.Fatal("actual native pack inventory", e, len(sourceFiles))
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s = nil
			dir := t.TempDir()
			var paths []string
			for i := 0; i < domains; i++ {
				p := filepath.Join(dir, fmt.Sprintf("domain-%02d", i))
				if e = os.MkdirAll(p, 0755); e != nil {
					t.Fatal(e)
				}
				paths = append(paths, p)
			}
			lock, e := acquireStoreLock(root, true)
			if e != nil {
				t.Fatal(e)
			}
			e = protectInit(root, protInitOptions{K: 4, M: 2, Domains: paths, SharedDevice: true})
			lock.release()
			if e != nil {
				t.Fatal(e)
			}
			cfg, e := readProtectConfig(root)
			if e != nil {
				t.Fatal(e)
			}
			if len(cfg.Domains) != domains {
				t.Fatal("actual configured domains")
			}
			if profile.paired {
				for i := range cfg.Domains {
					cfg.Domains[i].Group = fmt.Sprintf("group-%d", i/2)
				}
				if e = cfg.validate(); e != nil {
					t.Fatal(e)
				}
				b, e := json.MarshalIndent(cfg, "", "  ")
				if e != nil {
					t.Fatal(e)
				}
				lock, e = acquireStoreLock(root, true)
				if e != nil {
					t.Fatal(e)
				}
				// Same owned config inode, like the ordinary owner test fixture.
				e = os.WriteFile(filepath.Join(root, protConfigName), b, 0644)
				lock.release()
				if e != nil {
					t.Fatal(e)
				}
			}

			// Exact old digest-rotation nominal bytes, same actual pack geometries and
			// unique declared groups. No safety, failure or recovery simulation.
			baseline := make([]uint64, domains)
			var expected uint64
			type pack struct {
				path, id string
				g        protGeom
			}
			var packs []pack
			for _, f := range sourceFiles {
				fi, e := os.Stat(f.path)
				if e != nil {
					t.Fatal(e)
				}
				_, _, e = verifyPackFile(f.path)
				if e != nil {
					t.Fatal(e)
				}
				id := strings.TrimSuffix(f.name, packFileSuffix)
				g := cfg.geom(fi.Size())
				sum, e := decodeHexSHA256(id)
				if e != nil {
					t.Fatal(e)
				}
				start := int(binary.BigEndian.Uint64(sum[:8]) % uint64(domains))
				used := make([]bool, domains)
				loads := map[string]int{}
				for j := 0; j < g.k+g.m; j++ {
					if g.colBytes(j) == 0 {
						continue
					}
					at := -1
					for off := 0; off < domains; off++ {
						c := (start + j + off) % domains
						if !used[c] && (at < 0 || loads[cfg.Domains[c].group()] < loads[cfg.Domains[at].group()]) {
							at = c
						}
					}
					if at < 0 {
						t.Fatal("stock group placement")
					}
					used[at] = true
					loads[cfg.Domains[at].group()]++
					b := protAllocatedBytes(g.fileLen(j, 1, false))
					baseline[at] += b
					expected += b
				}

				packs = append(packs, pack{f.path, id, g})
			}
			// Force real durable bounded maintenance passes and reopen through the stock
			// store lifecycle after each. The candidate's advisory state is rebuilt.
			var covered int
			var encoded int64
			for pass := 0; pass < 32; pass++ {
				s, e = OpenStore(root)
				if e != nil {
					t.Fatal(e)
				}
				rep, e := s.protectSync(context.Background(), 12<<20, nil, nil)
				if e != nil || len(rep.Bad) > 0 || len(rep.Missing) > 0 {
					t.Fatal("actual native protection pass", e, rep)
				}
				covered = rep.Covered
				encoded += rep.Encoded.PackBytes
				t.Logf("native protection pass domains=%d round=%d covered=%d uncovered=%d encoded_bytes=%d more=%t", domains, pass, covered, rep.Uncovered, rep.Encoded.PackBytes, rep.More)
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s = nil
				if rep.Uncovered == 0 && !rep.More {
					break
				}
			}
			if covered != len(packs) {
				t.Fatal("actual all packs protected", covered, len(packs))
			}
			s, e = OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			p, e := openProtPlaces(root, cfg, false)
			if e != nil {
				t.Fatal(e)
			}
			defer p.close()
			sets, e := scanProtSets(p)
			if e != nil || len(sets) != len(packs) {
				t.Fatal("actual native persisted protection sets", e, len(sets), len(packs))
			}
			p.initAllocation(sets)
			if len(p.allocated) != len(p.all) {
				t.Fatal("complete inventory ledger")
			}
			actual := make([]uint64, domains)
			var actualTotal uint64
			var actualSources int64
			var files int
			for _, x := range packs {
				if len(sets[x.id]) != 1 {
					t.Fatal("native exact protected set count")
				}
				ps := sets[x.id][0]
				if !ps.complete(x.g, p, false) || ps.spread(ps.columns(x.g, p), p) < cfg.tolerates(x.g) {
					t.Fatal("native exact configured group tolerance")
				}
				for _, pf := range ps.files {
					if e = protFileSound(filepath.Join(p.all[pf.place].dir, pf.name), pf); e != nil {
						t.Fatal("whole protected column proof", e)
					}
					b := protAllocatedBytes(pf.size)
					actual[pf.place-1] += b
					actualTotal += b
					files++
				}
				r, e := openProtSet(ps, p, "")
				if e != nil {
					t.Fatal(e)
				}
				h := sha256.New()
				n, e := io.Copy(h, io.NewSectionReader(r, 0, x.g.size))
				r.close()
				if e != nil || n != x.g.size {
					t.Fatal("full protected read", e, n)
				}
				f, e := os.Open(x.path)
				if e != nil {
					t.Fatal(e)
				}
				orig := sha256.New()
				m, e := io.Copy(orig, f)
				f.Close()
				if e != nil || m != n || !slices.Equal(h.Sum(nil), orig.Sum(nil)) {
					t.Fatal("native full original pack SHA", e)
				}
				actualSources += n
			}
			if actualTotal != expected || encoded != actualSources || !slices.Equal(actual, p.allocated[1:]) {
				t.Fatal("exact source and allocation accounting", actualTotal, expected, encoded, actualSources)
			}
			peak0, peak1 := slices.Max(baseline), slices.Max(actual)
			t.Logf("native balance domains=%d paired=%t real_packs=%d column_files=%d full_source_bytes=%d nominal_bytes=%d stock_peak=%d native_peak=%d stock_distribution=%v native_distribution=%v", domains, profile.paired, len(packs), files, actualSources, actualTotal, peak0, peak1, baseline, actual)
			if peak1 >= peak0 {
				t.Fatal("actual native placement did not improve nominal peak")
			}
			deep, e = s.Verify(true)
			if e != nil || !deep.OK() {
				t.Fatal("reopened native source deep", e, deep.Issues)
			}
			rep, e := s.protectSync(context.Background(), 0, nil, nil)
			if e != nil || len(rep.Bad) != 0 || rep.Encoded.Packs != 0 || rep.Uncovered != 0 || rep.Covered != len(packs) {
				t.Fatal("native no redundant writes after reopen", e, rep)
			}
		})
	}
}
func TestBacklogProtectionLedger632(t *testing.T) {
	p := &protPlaces{all: []protPlace{{local: true}, {group: "a"}, {group: "b"}}}
	sets := map[string][]*protSet{"one": {{files: []protFile{{place: 1, size: 3000}, {place: 2, size: 4100}}}}}
	p.initAllocation(sets)
	if !slices.Equal(p.allocated, []uint64{0, 4096, 8192}) {
		t.Fatal(p.allocated)
	}
	p.noteAllocation(1, 3000, 9000)
	if !slices.Equal(p.allocated, []uint64{0, 12288, 8192}) {
		t.Fatal(p.allocated)
	}
	p.missing = []string{"configured domain unavailable"}
	p.initAllocation(sets)
	if p.allocated != nil {
		t.Fatal("incomplete domains must keep old placement")
	}
}
