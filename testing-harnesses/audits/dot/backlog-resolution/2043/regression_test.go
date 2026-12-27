package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func cpu2043() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}

type rankStat2043 struct{ groups, large, maxFanout, eligible int }

func TestBacklogExactRegionBoundedTop2043(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	manifests, e := filepath.Glob("/tmp/zs-resume/studies/2042/data/*/manifest.json")
	must(e)
	if len(manifests) != 3 {
		t.Fatal("three independent source pairs")
	}
	for _, path := range manifests {
		raw, e := os.ReadFile(path)
		must(e)
		var m struct {
			Pair           string
			Parent, Target struct {
				Files []struct {
					Path, File, SHA256 string
					Bytes              int
				}
			}
		}
		must(json.Unmarshal(raw, &m))
		t.Run(m.Pair, func(t *testing.T) {
			p := rsDefaultParams()
			var feats [][]rsFeat
			var lvls []uint8
			var bodies [][]byte
			var keys []string
			seen := map[[32]byte]int32{}
			byKey := map[string][]int32{}
			for _, arm := range []struct {
				Files []struct {
					Path, File, SHA256 string
					Bytes              int
				}
			}{m.Parent, m.Target} {
				for _, v := range arm.Files {
					body, e := os.ReadFile(v.File)
					must(e)
					id := sha256.Sum256(body)
					if fmt.Sprintf("%x", id) != v.SHA256 {
						t.Fatal("source identity")
					}
					i, ok := seen[id]
					if !ok {
						i = int32(len(bodies))
						seen[id] = i
						bodies = append(bodies, body)
						keys = append(keys, v.Path)
						f, l := p.features(body)
						feats = append(feats, f)
						lvls = append(lvls, l)
					}
					if !slices.Contains(byKey[v.Path], i) {
						byKey[v.Path] = append(byKey[v.Path], i)
					}
				}
			}
			x := newRSIndex(p, feats, lvls)
			type chunk struct {
				end int64
				id  [32]byte
			}
			parts := make([][]chunk, len(bodies))
			counts := map[[32]byte]int32{}
			for i, b := range bodies {
				c := newCDCChunker(bytes.NewReader(b))
				var at int64
				unique := map[[32]byte]bool{}
				for {
					v, e := c.nextView()
					if e == io.EOF {
						break
					}
					must(e)
					at += int64(len(v))
					id := sha256.Sum256(v)
					parts[i] = append(parts[i], chunk{at, id})
					if !unique[id] {
						counts[id]++
						unique[id] = true
					}
				}
				c.release()
				if at != int64(len(b)) {
					t.Fatal("native CDC coverage")
				}
			}
			weights := make([][]int32, len(bodies))
			for i, fs := range feats {
				w := make([]int32, len(fs))
				for k, f := range fs {
					pos := int64(f.pos) << rsPosShift
					at, _ := slices.BinarySearchFunc(parts[i], pos+1, func(a chunk, b int64) int { return cmp.Compare(a.end, b) })
					if at < len(parts[i]) {
						w[k] = counts[parts[i][at].id]
					}
				}
				weights[i] = w
			}
			equal := func(a, b []rsCand) bool {
				if len(a) != len(b) {
					return false
				}
				for i, c := range a {
					d := b[i]
					if c.u != d.u || c.cov != d.cov || c.w != d.w || c.lvl != d.lvl || !slices.Equal(c.bits, d.bits) || !slices.Equal(c.share, d.share) {
						return false
					}
				}
				return true
			}
			var stock [][]rsCand
			var stat rankStat2043
			for i, b := range bodies {
				ok := func(u int32) bool { return u != int32(i) }
				a := x.rank(int32(i), int64(len(b)), ok, byKey[keys[i]], weights[i])
				z := rankTop2043(x, int32(i), int64(len(b)), ok, byKey[keys[i]], weights[i], &stat)
				if !equal(a, z) {
					t.Fatal("exact ordered native ranking", i)
				}
				stock = append(stock, a)
			}
			t.Logf("actual pair=%s contents=%d index=%d top-groups=%d large=%d max-fanout=%d eligible=%d", m.Pair, len(bodies), x.Bytes(), stat.groups, stat.large, stat.maxFanout, stat.eligible)
			for pair := 0; pair < 5; pair++ {
				for j := 0; j < 2; j++ {
					arm := (pair + j) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					now := time.Now()
					start := cpu2043()
					var checksum int64
					for repeat := 0; repeat < 3; repeat++ {
						for i, v := range bodies {
							ok := func(u int32) bool { return u != int32(i) }
							var z []rsCand
							if arm == 0 {
								z = x.rank(int32(i), int64(len(v)), ok, byKey[keys[i]], weights[i])
							} else {
								z = rankTop2043(x, int32(i), int64(len(v)), ok, byKey[keys[i]], weights[i], nil)
							}
							if !equal(stock[i], z) {
								t.Fatal("repeated exact rank")
							}
							for _, c := range z {
								checksum += int64(c.u) + c.cov
							}
						}
					}
					cpu := cpu2043() - start
					wall := time.Since(now)
					runtime.ReadMemStats(&b)
					t.Logf("actual %s pair=%d arm=%d cpu=%d wall=%d alloc=%d rankChecksum=%d", m.Pair, pair, arm, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, checksum)
				}
			}
		})
	}
}
func rankTop2043(x *rsIndex, v int32, size int64, ok func(int32) bool, extra []int32, share []int32, stat *rankStat2043) []rsCand {
	tf := x.feats[v]
	if len(tf) == 0 {
		return nil
	}
	lt := x.lvl[v]
	pl := make([][]int32, len(tf))
	sc := x.scratch()
	defer x.sc.Put(sc)
	rare, common := &sc.rare, &sc.common
	for i, f := range tf {
		ps := x.postings(f.h)
		pl[i] = ps
		n := 0
		for _, u := range ps {
			if u == v || f.lvl < x.lvl[u] {
				continue
			}
			w := int64(1) << max(lt, x.lvl[u])
			if len(ps) <= x.p.Rare+1 {
				rare.add(u, w)
			} else if n++; n <= x.p.Rare {
				common.add(u, w)
			} else {
				break
			}
		}
	}
	type scored struct {
		u int32
		s int64
	}
	top := func(m *rsScores, k int) []int32 {
		if stat != nil {
			stat.groups++
			stat.maxFanout = max(stat.maxFanout, len(m.at))
		}
		better := func(a, b scored) bool { return a.s > b.s || a.s == b.s && a.u < b.u }
		var all []scored
		if len(m.at) > 4*k {
			if stat != nil {
				stat.large++
			}
			all = make([]scored, 0, k)
			for _, u := range m.at {
				if ok(u) {
					if stat != nil {
						stat.eligible++
					}
					v := scored{u, m.s[u]}
					if len(all) < k {
						all = append(all, v)
						for i := len(all) - 1; i > 0; {
							p := (i - 1) / 2
							if !better(all[p], all[i]) {
								break
							}
							all[i], all[p] = all[p], all[i]
							i = p
						}
					} else if better(v, all[0]) {
						all[0] = v
						for i := 0; ; {
							l := i*2 + 1
							if l >= len(all) {
								break
							}
							r := l + 1
							j := l
							if r < len(all) && better(all[l], all[r]) {
								j = r
							}
							if !better(all[i], all[j]) {
								break
							}
							all[i], all[j] = all[j], all[i]
							i = j
						}
					}
				}
				m.s[u] = 0
			}
		} else {
			for _, u := range m.at {
				if ok(u) {
					all = append(all, scored{u, m.s[u]})
					if stat != nil {
						stat.eligible++
					}
				}
				m.s[u] = 0
			}
		}
		m.at = m.at[:0]
		slices.SortFunc(all, func(a, b scored) int { return cmp.Or(cmp.Compare(b.s, a.s), cmp.Compare(a.u, b.u)) })
		var out []int32
		for _, c := range all[:min(len(all), k)] {
			out = append(out, c.u)
		}
		return out
	}
	short := top(rare, x.p.Short)
	short = append(short, top(common, max(2, x.p.Short/6))...)
	for _, u := range extra {
		if u != v && ok(u) {
			short = append(short, u)
		}
	}
	slices.Sort(short)
	short = slices.Compact(short)
	cs := make([]rsCand, len(short))
	for k, u := range short {
		l := max(lt, x.lvl[u])
		cs[k] = rsCand{u: u, bits: make([]uint64, (len(tf)+63)/64), w: int64(1) << l, lvl: l, share: share}
		sc.slot[u] = int32(k + 1)
	}
	hold := func(k, i int) {
		if c, bit := &cs[k], uint64(1)<<(i%64); tf[i].lvl >= c.lvl && c.bits[i/64]&bit == 0 {
			c.bits[i/64] |= bit
			c.cov += c.weight(i)
		}
	}
	// DF153: one walk of a fingerprint's holders finds every shortlisted one among them; only a fingerprint that far
	// more contents hold is searched for each. The versions of a history hold most fingerprints in common.
	for i, ps := range pl {
		if len(ps) > 8*len(short) {
			for k, u := range short {
				if rsHolds(ps, u) {
					hold(k, i)
				}
			}
			continue
		}
		for _, u := range ps {
			if k := sc.slot[u]; k > 0 {
				hold(int(k-1), i)
			}
		}
	}
	for _, u := range short {
		sc.slot[u] = 0
	}
	out := cs[:0]
	for _, c := range cs {
		if c.cov = min(c.cov, size); c.cov > 0 {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(a, b rsCand) int { return cmp.Or(cmp.Compare(b.cov, a.cov), cmp.Compare(a.u, b.u)) })
	return out
}
