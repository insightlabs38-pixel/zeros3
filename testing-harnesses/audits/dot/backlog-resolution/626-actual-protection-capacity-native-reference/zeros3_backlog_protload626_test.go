package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

type pack620 struct {
	id   string
	path string
	size int64
}

func allocation620(g protGeom, j int) int64 {
	return (g.fileLen(j, 1, false) + protPage - 1) / protPage * protPage
}
func place620(t *testing.T, item pack620, cfg *protectConfig, groups []string, loads []int64, cap []int64, adaptive bool) ([]int, int) {
	g := cfg.geom(item.size)
	if !g.valid() {
		t.Fatal("native geometry")
	}
	n := len(groups)
	id, e := decodeHexSHA256(item.id)
	if e != nil {
		t.Fatal(e)
	}
	start := int(binary.BigEndian.Uint64(id[:8]) % uint64(n))
	busy := make([]bool, n)
	byGroup := map[string]int{}
	where := make([]int, g.k+g.m)
	for j := range where {
		where[j] = -1
		if g.colBytes(j) == 0 {
			continue
		}
		at := -1
		size := allocation620(g, j)
		for r := range n {
			d := (start + j + r) % n
			if busy[d] {
				continue
			}
			if at < 0 || byGroup[groups[d]] < byGroup[groups[at]] {
				at = d
				continue
			}
			if adaptive && byGroup[groups[d]] == byGroup[groups[at]] && float64(loads[d]+size)/float64(cap[d]) < float64(loads[at]+size)/float64(cap[at]) {
				at = d
			}
		}
		if at < 0 {
			t.Fatal("insufficient domains")
		}
		busy[at] = true
		byGroup[groups[at]]++
		where[j] = at
		loads[at] += size
	}
	return where, protTolerates(byGroup, g.m)
}
func use620(load, cap []int64) (maxU, minU, dev float64) {
	minU = math.Inf(1)
	var total, capacity int64
	for i, v := range load {
		total += v
		capacity += cap[i]
		u := float64(v) / float64(cap[i])
		maxU = max(maxU, u)
		minU = min(minU, u)
	}
	mean := float64(total) / float64(capacity)
	for i, v := range load {
		d := float64(v)/float64(cap[i]) - mean
		dev += d * d
	}
	return maxU, minU, math.Sqrt(dev / float64(len(load)))
}
func TestBacklogProtectionNative626(t *testing.T) {
	var inventories [][]pack620
	for k, target := range []int64{256 << 10, 1 << 20, 4 << 20} {
		func() {
			old, oldMin := segTargetBytes, segMinSealBytes
			defer func() { segTargetBytes, segMinSealBytes = old, oldMin }()
			segTargetBytes, segMinSealBytes = target, target/4
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			// Three differently-sized native cohorts drawn from complete real package bytes.
			versions := []string{"2.0.9", "3.9.10", "4.3.3"}
			whole, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_626_TS"), versions[k]+".tgz"))
			if e != nil {
				t.Fatal(e)
			}
			for i, off := 0, 0; off < len(whole); i++ {
				size := min(len(whole)-off, ((i*31337)%300000)+4096)
				body := whole[off : off+size]
				off += size
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(size), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprintf("source/real-%06d", i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			// Controlled compressible and incompressible mixed sizes to widen actual pack geometry.
			rng := rand.New(rand.NewPCG(uint64(620+k), 19))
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
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(size), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprintf("control/%06d", i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			s.sealSegments()
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("source deep", e, vr.Issues)
			}
			files, e := listPackInventory(s.root, s.formatSnapshot().StoreFormatVersion)
			if e != nil {
				t.Fatal(e)
			}
			var actual []pack620
			var bytes int64
			for _, f := range files {
				fi, e := os.Stat(f.path)
				if e != nil {
					t.Fatal(e)
				}
				_, _, e = verifyPackFile(f.path)
				if e != nil {
					t.Fatal(e)
				}
				actual = append(actual, pack620{strings.TrimSuffix(filepath.Base(f.path), packFileSuffix), f.path, fi.Size()})
				bytes += fi.Size()
			}
			if len(actual) < 1 {
				t.Fatal("no native packs")
			}
			t.Logf("real_native cohort=%d target_bytes=%d source_bytes=%d actual_packs=%d actual_pack_bytes=%d deep=true", k, target, len(whole), len(actual), bytes)
			inventories = append(inventories, actual)
		}()
	}
	all := slices.Concat(inventories...)
	if len(all) < 20 {
		t.Fatal("insufficient actual packs")
	}
	// Native writes use identical fixed arrival order per arm; capacity units are
	// declared test weights, not sampled free capacity and not separate physical media.
	for _, profile := range []struct {
		name   string
		groups []string
		cap    []int64
	}{{"equal", []string{"a", "b", "c", "d", "e", "f", "g", "h"}, []int64{1, 1, 1, 1, 1, 1, 1, 1}}, {"heterogeneous", []string{"a", "b", "c", "d", "e", "f", "g", "h"}, []int64{1, 2, 1, 3, 1, 2, 1, 3}}, {"paired", []string{"a", "a", "b", "b", "c", "c", "d", "d"}, []int64{1, 2, 1, 3, 1, 2, 1, 3}}} {
		t.Run(profile.name, func(t *testing.T) {
			var gold [4]int64
			for _, arm := range []int{0, 1} {
				t.Run(fmt.Sprint(arm), func(t *testing.T) {
					dir := t.TempDir()
					store := filepath.Join(dir, "store")
					s, e := OpenStore(store)
					if e != nil {
						t.Fatal(e)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					var domains []string
					for i := range profile.groups {
						d := filepath.Join(dir, fmt.Sprintf("domain-%02d", i))
						if e = os.MkdirAll(d, 0755); e != nil {
							t.Fatal(e)
						}
						domains = append(domains, d)
					}
					lock, e := acquireStoreLock(store, true)
					if e != nil {
						t.Fatal(e)
					}
					defer lock.release()
					if e = protectInit(store, protInitOptions{K: 4, M: 2, Domains: domains, SharedDevice: true}); e != nil {
						t.Fatal(e)
					}
					cfg, e := readProtectConfig(store)
					if e != nil {
						t.Fatal(e)
					}
					for i, g := range profile.groups {
						cfg.Domains[i].Group = g
					}
					if e = cfg.validate(); e != nil {
						t.Fatal(e)
					}
					p, e := openProtPlaces(store, cfg, true)
					if e != nil {
						t.Fatal(e)
					}
					defer p.close()
					if len(p.all) != 9 {
						t.Fatal("native active domains", len(p.all))
					}
					protLoad626Enabled = arm == 1
					defer func() { protLoad626Enabled = false }()
					protLoad626Capacity = append([]int64{1}, profile.cap...)
					protLoad626Bytes = make([]int64, 9)
					var st protEncodeStats
					var nominal int64
					start := time.Now()
					ids := map[string]bool{}
					for _, pack := range all {
						if ids[pack.id] {
							continue
						}
						ids[pack.id] = true
						g := cfg.geom(pack.size)
						nominal += g.allocated(false)
						touched := map[int]bool{}
						if e = protEncodePack(pack.path, pack.id, g, false, p, &protSet{id: pack.id, k: g.k, m: g.m, slice: g.slice}, nil, &st, touched); e != nil {
							t.Fatal("native protect write", e)
						}
						for j := range touched {
							if e = syncDir(p.all[j].dir); e != nil {
								t.Fatal(e)
							}
						}
						// Re-read every actual written domain's allocation after native publication.
						for j, place := range p.all {
							if j == 0 {
								continue
							}
							files, e := os.ReadDir(place.dir)
							if e != nil {
								t.Fatal(e)
							}
							var alloc int64
							for _, f := range files {
								if !f.Type().IsRegular() {
									continue
								}
								st, e := f.Info()
								if e != nil {
									t.Fatal(e)
								}
								alloc += st.Sys().(*syscall.Stat_t).Blocks * 512
							}
							protLoad626Bytes[j] = alloc
						}
					}
					writeWall := time.Since(start)
					sets, e := scanProtSets(p)
					if e != nil || len(sets) != len(ids) {
						t.Fatal("native persisted set inventory", e, len(sets), len(ids))
					}
					var sourceBytes int64
					checked := map[string]bool{}
					var columnFiles int
					for _, pack := range all {
						if checked[pack.id] {
							continue
						}
						checked[pack.id] = true
						g := cfg.geom(pack.size)
						sourceBytes += pack.size
						if len(sets[pack.id]) != 1 {
							t.Fatal("native set count")
						}
						ps := sets[pack.id][0]
						if !ps.complete(g, p, false) || ps.spread(ps.columns(g, p), p) < cfg.tolerates(g) {
							t.Fatal("native exact group tolerance")
						}
						for _, pf := range ps.files {
							if e = protFileSound(filepath.Join(p.all[pf.place].dir, pf.name), pf); e != nil {
								t.Fatal("native complete column proof", e)
							}
							columnFiles++
						}
						r, e := openProtSet(ps, p, "")
						if e != nil {
							t.Fatal(e)
						}
						h := sha256.New()
						n, e := io.Copy(h, io.NewSectionReader(r, 0, pack.size))
						r.close()
						if n != pack.size || e != nil {
							t.Fatal("native whole protected read", e, n)
						}
						f, e := os.Open(pack.path)
						if e != nil {
							t.Fatal(e)
						}
						orig := sha256.New()
						m, e := io.Copy(orig, f)
						f.Close()
						if e != nil || m != pack.size || !slices.Equal(h.Sum(nil), orig.Sum(nil)) {
							t.Fatal("exact protected reconstructed pack", e)
						}
					}
					if st.PackBytes != sourceBytes || st.ReadBytes != sourceBytes || st.Files != columnFiles || st.Packs != len(ids) {
						t.Fatal("native exact accounting", st, sourceBytes, columnFiles)
					}
					receipt := [4]int64{sourceBytes, st.Written, nominal, int64(st.Files)}
					if arm == 0 {
						gold = receipt
					} else if gold != receipt {
						t.Fatal("exact native paired accounting", gold, receipt)
					}
					var total int64
					for _, x := range protLoad626Bytes[1:] {
						total += x
					}
					peak, minU, dev := use620(protLoad626Bytes[1:], profile.cap)
					t.Logf("actual_native profile=%s arm=%d packs=%d column_files=%d source_bytes=%d written=%d nominal_alloc=%d actual_disk=%d peak_norm=%.0f min_norm=%.0f dev=%.0f write_wall=%s domain_bytes=%v exact_full=true", profile.name, arm, st.Packs, columnFiles, sourceBytes, st.Written, nominal, total, peak, minU, dev, writeWall, protLoad626Bytes[1:])
				})
			}
		})
	}
}

var protLoad626Enabled bool
var protLoad626Bytes, protLoad626Capacity []int64

func protLoad626Prefer(candidate, incumbent int, g protGeom, j int) bool {
	size := allocation620(g, j)
	return (protLoad626Bytes[candidate]+size)*protLoad626Capacity[incumbent] < (protLoad626Bytes[incumbent]+size)*protLoad626Capacity[candidate]
}
