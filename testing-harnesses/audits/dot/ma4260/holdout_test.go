package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func ma4260Inputs(t *testing.T) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	for _, r := range []struct{ name, env string }{
		{"source", "ZEROS3_MA4260_SOURCE"}, {"parquet", "ZEROS3_MA4260_PARQUET"},
	} {
		p := os.Getenv(r.env)
		raw, e := os.ReadFile(p)
		mustOK(t, e)
		expected, e := os.ReadFile(p + ".ma4260-sha256")
		mustOK(t, e)
		got := sha256.Sum256(raw)
		if len(raw) < 65536 || fmt.Sprintf("%x", got) != string(bytes.TrimSpace(expected)) {
			t.Fatal("wrong holdout", r.name)
		}
		out[r.name] = raw
	}
	return out
}

func TestMA4260ReadOnlyHoldout(t *testing.T) {
	roots := ma4260Inputs(t)
	for _, name := range []string{"source", "parquet"} {
		for _, n := range []int{32768, 65536} {
			t.Run(fmt.Sprintf("%s/%d", name, n), func(t *testing.T) {
				root := os.Getenv("ZEROS3_MA4260_EXT4")
				d, e := os.MkdirTemp(root, "pack-")
				mustOK(t, e)
				t.Cleanup(func() { mustOK(t, os.RemoveAll(d)) })
				s := b4OpenMaint(t, d)
				defer s.Close()
				builder, e := s.newPackBuilder(tierHot, nil, n)
				mustOK(t, e)
				defer builder.Abort()
				raw := roots[name]
				for i := range n {
					size := 400 + i%601
					if n == 32768 {
						size = 768 + i%1501
					}
					k := int(uint64(i) * 104729 % uint64(len(raw)-size+1))
					p := bytes.Clone(raw[k : k+size])
					binary.LittleEndian.PutUint64(p, uint64(i))
					builder.Add(sha256.Sum256(p), p)
				}
				staged, e0, e := builder.Finish()
				mustOK(t, e)
				info, e := s.publishPack(tierHot, staged, e0)
				mustOK(t, e)
				st := s.packSnap()
				idx := slices.IndexFunc(st.packs, func(x packInfo) bool { return x.id == info.id && x.tier == tierHot })
				if idx < 0 {
					t.Fatal("new pack unavailable")
				}
				_, es, e := loadPackFile(st.packs[idx].path)
				mustOK(t, e)
				if len(es) != n {
					t.Fatal("holdout cardinality", len(es), n)
				}
				for _, pattern := range []string{"quarter", "half", "cluster", "mostly", "all"} {
					live := &liveSet{chunks: newDigestTable(n), manifests: newDigestTable(0)}
					for i, r := range es {
						if pattern == "all" || pattern == "half" && i%2 == 0 || pattern == "cluster" && i < n/2 ||
							pattern == "mostly" && i%4 != 0 || pattern == "quarter" && i%4 == 0 {
							live.chunks.put(r.sha, int64(r.logical))
						}
					}
					var u packUsage
					for _, v := range s.packUsagesLive(live) {
						if int(v.idx) == idx {
							u = v
							break
						}
					}
					if u.Records != n || u.LiveRecords*4 < n || u.CompressedRecs != 0 {
						t.Fatal("held fixture lacks guarded record geometry", u)
					}
					seed := sealedPackKey(u.tier, u.ID)
					got, picks, ok := rawMaskCoordinates(es, live, seed)
					dense := slices.DeleteFunc(slices.Clone(es), func(r packEntry) bool { return isPackDict(r.codec) || !live.has(r.sha) })
					var total int64
					ends := make([]int64, len(dense))
					for i, r := range dense {
						total += int64(r.logical)
						ends[i] = total
					}
					if !ok || got != total || total == 0 {
						t.Fatal("prefix differs", name, pattern, got, total)
					}
					rng := rand.New(rand.NewPCG(seed, uint64(total)))
					for i, k := range rawSampleOrder {
						low, high := int64(k)*total/rawSampleStrata, (int64(k)+1)*total/rawSampleStrata
						at := low + rng.Int64N(max(1, high-low))
						atIndex, _ := slices.BinarySearch(ends, at+1)
						if es[picks[i]] != dense[atIndex] {
							t.Fatal("sample record order differs", name, pattern, i)
						}
					}
					trials := 4
					if testRace {
						trials = 2
					}
					scratch := slices.Clone(es)
					for _, temp := range []string{"cold", "warm"} {
						for _, limit := range []int64{8192, math.MaxInt64} {
							for round := range trials {
								var vals [2]uint64
								var sampled [2]int64
								var errs [2]string
								for arm := range 2 {
									v := (arm + round) & 1
									copy(scratch, es)
									r := newRawSampler(st, live, 0)
									resident, pages := ma4260SetCache(t, st.packs[idx].path, temp)
									var before, after runtime.MemStats
									runtime.ReadMemStats(&before)
									now := time.Now()
									f := r.savingOfPrefix
									if v == 1 {
										f = r.savingOf
									}
									z, e := f(u, scratch, limit)
									ns := time.Since(now).Nanoseconds()
									runtime.ReadMemStats(&after)
									r.close()
									vals[v], sampled[v], errs[v] = math.Float64bits(z), r.read, fmt.Sprint(e)
									if v == 1 && !slices.Equal(scratch, es) {
										t.Fatal("candidate moved its input records")
									}
									t.Logf("MA4260 trial fixture=%s n=%d live=%s temp=%s resident=%d pages=%d budget=%d arm=%d round=%d alloc=%d ns=%d", name, n, pattern, temp, resident, pages, limit, v, round, after.TotalAlloc-before.TotalAlloc, ns)
								}
								if vals[0] != vals[1] || sampled[0] != sampled[1] || errs[0] != errs[1] {
									t.Fatal("exact input/estimate changed", name, pattern, limit, vals, sampled, errs)
								}
							}
						}
					}
					t.Logf("MA4260 exact: fixture=%s n=%d coverage=%s weight=%d", name, n, pattern, total)
				}
			})
		}
	}
}
