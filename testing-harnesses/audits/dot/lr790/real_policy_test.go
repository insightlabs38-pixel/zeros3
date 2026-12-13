package main

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
)

type lr790Item struct {
	next int
	read int32
}

func lr790Candidate(tbl *digestTable, seq *wholePlan, cap int64, costs []int64) *wholePlan {
	n := len(seq.seqR)
	cids := make([]uint32, n)
	last := make([]int, tbl.len())
	for q := range last {
		last[q] = n
	}
	next := make([]int, n)
	for q := n - 1; q >= 0; q-- {
		c := seq.reads[seq.seqR[q]]
		cids[q] = c
		next[q] = last[c]
		last[c] = q
	}
	p := &wholePlan{seqM: seq.seqM, seqR: make([]int32, 0, n)}
	resident := map[uint32]lr790Item{}
	var used int64
	type scored struct {
		c          uint32
		v, density float64
	}
	var victims []scored
	for q, c := range cids {
		item, hit := resident[c]
		if hit {
			delete(resident, c)
			used -= tbl.lens[c]
		} else {
			item.read = int32(len(p.reads))
			p.reads = append(p.reads, c)
			p.uses = append(p.uses, 0)
		}
		p.seqR = append(p.seqR, item.read)
		p.uses[item.read]++
		if next[q] == n || tbl.lens[c] > cap {
			continue
		}
		need := used + tbl.lens[c] - cap
		j := 0
		if need > 0 {
			victims = victims[:0]
			for x, e := range resident {
				v := float64(costs[x]) / float64(1+e.next-q)
				victims = append(victims, scored{x, v, v / float64(tbl.lens[x])})
			}
			slices.SortFunc(victims, func(a, b scored) int { return cmp.Or(cmp.Compare(a.density, b.density), cmp.Compare(a.c, b.c)) })
			total := 0.0
			for need > 0 {
				v := victims[j]
				need -= tbl.lens[v.c]
				total += v.v
				j++
			}
			if float64(costs[c])/float64(1+next[q]-q) <= total {
				continue
			}
			for _, v := range victims[:j] {
				delete(resident, v.c)
				used -= tbl.lens[v.c]
			}
		}
		item.next = next[q]
		resident[c] = item
		used += tbl.lens[c]
		p.peak = max(p.peak, used)
	}
	return p
}

func TestLR790RealVerificationSchedules(t *testing.T) {
	for _, family := range []string{"CURL", "CMAKE"} {
		for _, compressed := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s-packed-input-%t", family, compressed), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				tbl := newDigestTable(0)
				var ms []wholeMember
				for j := 0; j < 2; j++ {
					f, e := os.ReadFile(os.Getenv(fmt.Sprintf("LR790_%s_%d", family, j)))
					if e != nil {
						t.Fatal(e)
					}
					if !compressed {
						zr, e := gzip.NewReader(bytes.NewReader(f))
						if e != nil {
							t.Fatal(e)
						}
						f, e = io.ReadAll(zr)
						zr.Close()
						if e != nil {
							t.Fatal(e)
						}
					}
					obj, e := s.PutObject("b", fmt.Sprint(j), f, "application/octet-stream", nil)
					if e != nil {
						t.Fatal(e)
					}
					m, e := s.readVerifiedManifest(obj.manifestUUID, obj.manifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					w := wholeMember{total: int64(len(f)), want: sha256.Sum256(f)}
					for _, c := range m.Chunks {
						d, e := decodeHexSHA256(c.SHA256)
						if e != nil {
							t.Fatal(e)
						}
						n, _ := tbl.add(d, c.Length)
						w.refs = append(w.refs, uint32(n))
					}
					ms = append(ms, w)
				}
				stock0 := planWhole(tbl, ms, s.wholeOrder(tbl, ms), 0)
				units := make([]int64, tbl.len())
				physical := make([]int64, tbl.len())
				missing := 0
				snap := s.packSnap()
				for i, sum := range tbl.keys {
					units[i] = 1
					if l, ok := s.packLookup(sum); ok {
						physical[i] = int64(l.stored) + snap.locEntry(sum, l).recHdr()
					} else {
						missing++
						physical[i] = tbl.lens[i]
					}
				}
				t.Logf("LR790 %s compressed=%v refs=%d unique=%d not_packed=%d", family, compressed, len(stock0.seqR), tbl.len(), missing)
				for _, budget := range []int64{256 << 10, 1 << 20, 4 << 20} {
					stock := planWhole(tbl, ms, s.wholeOrder(tbl, ms), budget)
					arm := []struct {
						name string
						p    *wholePlan
					}{{"stock", stock}, {"count", lr790Candidate(tbl, stock0, budget, units)}, {"stored-bytes", lr790Candidate(tbl, stock0, budget, physical)}}
					for _, v := range arm {
						a := v.p
						if a.peak > budget || !slices.Equal(a.seqM, stock.seqM) {
							t.Fatal(v.name, a.peak, budget)
						}
						var est, logical int64
						for _, c := range a.reads {
							est += physical[c]
							logical += tbl.lens[c]
						}
						if budget == 1<<20 {
							s.runWhole(tbl, ms, a, 2, func(j int, kind, detail string) {
								t.Errorf("verification %s object %d %s: %s", v.name, j, kind, detail)
							})
						}
						t.Logf("LR790 %s compressed=%v budget=%d arm=%s reads=%d logical_bytes=%d stored_est=%d keep_peak=%d", family, compressed, budget, v.name, len(a.reads), logical, est, a.peak)
					}
				}
			})
		}
	}
}
