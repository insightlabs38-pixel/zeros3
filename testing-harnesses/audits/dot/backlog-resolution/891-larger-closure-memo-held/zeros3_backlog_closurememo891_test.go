package main

import (
	"bytes"
	"crypto/sha256"
	"reflect"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

var memo891On bool

type memo891Counters struct {
	calls, bytes, unique, repeats, bypass, inserts, updates, reset, discarded, samples, ns uint64
	hits                                                                                   [3]uint64
	hist                                                                                   [66]uint64
}

var memo891 memo891Counters

func memo891Begin() time.Time {
	if !memo891On {
		return time.Time{}
	}
	n := atomic.AddUint64(&memo891.calls, 1)
	if n%256 == 0 {
		return time.Now()
	}
	return time.Time{}
}
func memo891Closure(at time.Time, n, k int, bypass bool) {
	if !memo891On {
		return
	}
	if !at.IsZero() {
		atomic.AddUint64(&memo891.samples, 1)
		atomic.AddUint64(&memo891.ns, uint64(time.Since(at)))
	}
	atomic.AddUint64(&memo891.bytes, uint64(k))
	atomic.AddUint64(&memo891.unique, uint64(n))
	atomic.AddUint64(&memo891.repeats, uint64(max(0, k/8-n)))
	atomic.AddUint64(&memo891.hist[min(n, 65)], 1)
	if bypass {
		atomic.AddUint64(&memo891.bypass, 1)
	}
}
func memo891Lookup(k int) {
	if memo891On {
		atomic.AddUint64(&memo891.hits[k], 1)
	}
}
func memo891Reset(n int) {
	if memo891On && n != 0 {
		atomic.AddUint64(&memo891.reset, 1)
		atomic.AddUint64(&memo891.discarded, uint64(n))
	}
}
func memo891Insert(reached bool) {
	if memo891On {
		if reached {
			atomic.AddUint64(&memo891.updates, 1)
		} else {
			atomic.AddUint64(&memo891.inserts, 1)
		}
	}
}

func TestBacklogClosureMemo891(t *testing.T) {
	t.Setenv("ZEROS3_PLAN_CACHE", "64")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	cur := map[string]ts528Object{}
	hist := map[string][]ts528Object{}
	for _, v := range []string{"3.9.10", "4.0.8", "4.3.2", "4.3.3"} {
		m := ts528Load(t, v)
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
				t.Fatal(e)
			}
			cur[k] = p
		}
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
		t.Fatal(e)
	}
	for _, profile := range []string{"archive", "mixed"} {
		for _, alg := range []string{"current", "local", "global"} {
			t.Run(profile+"-"+alg, func(t *testing.T) {
				p := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "newest", Workers: 1, AllowDelta: true, AllowRep: true, MaxDepth: 3, MaxBases: 2, Candidates: 3}, Profile: profile, FastReencode: true, Locality: []int{0, 32}, Algorithm: alg, analyze: true}
				memo891 = memo891Counters{}
				memo891On = true
				r, e := s.AuthorityOptimize(t.Context(), p)
				if e != nil || r.Failed != 0 || r.Reuse == nil {
					t.Fatal(e)
				}
				t.Logf("first891 profile=%s alg=%s options=%d evals=%d calls=%d keybytes=%d unique=%d revisits=%d bypass=%d inserts=%d updates=%d resets=%d mem=%d persistent=%d calculated=%d hist=%v", profile, alg, r.Options, r.Evals, memo891.calls, memo891.bytes, memo891.unique, memo891.repeats, memo891.bypass, memo891.inserts, memo891.updates, memo891.reset, memo891.hits[0], memo891.hits[1], memo891.hits[2], memo891.hist)
				var prev *OptimizeReport
				for rep := 0; rep < 2; rep++ {
					for _, reuse := range []bool{rep%2 == 1, rep%2 == 0} {
						memo891 = memo891Counters{}
						memo891On = reuse
						cpu, at := ts528CPU(), time.Now()
						a, e := s.AuthorityOptimize(t.Context(), p)
						wall, spent := time.Since(at), ts528CPU()-cpu
						if e != nil || a.Failed != 0 || a.Reuse == nil || a.Reuse.Corrupt != 0 {
							t.Fatal(e)
						}
						if prev != nil && (a.CDCOnly != prev.CDCOnly || a.Current != prev.Current || a.Local != prev.Local || a.Planned != prev.Planned || a.Options != prev.Options || a.Evals != prev.Evals || a.Partitions != prev.Partitions || !reflect.DeepEqual(a.Changes, prev.Changes) || !reflect.DeepEqual(a.Blocked, prev.Blocked)) {
							t.Fatal("exact public semantic report changed", alg, reuse)
						}
						prev = &a
						if reuse {
							t.Logf("memo891 alg=%s rep=%d calls=%d keybytes=%d uniqueNodes=%d revisitPairs=%d bypass=%d insert=%d update=%d clears=%d discarded=%d memHits=%d persistent=%d calculated=%d samples=%d sampledNS=%d hist=%v", alg, rep, memo891.calls, memo891.bytes, memo891.unique, memo891.repeats, memo891.bypass, memo891.inserts, memo891.updates, memo891.reset, memo891.discarded, memo891.hits[0], memo891.hits[1], memo891.hits[2], memo891.samples, memo891.ns, memo891.hist)
						}
						t.Logf("alg=%s rep=%d reuse=%v options=%d evals=%d planned=%d search_s=%.6f read_hits=%d read_misses=%d total_cpu=%s total_wall=%s", alg, rep, reuse, a.Options, a.Evals, a.Planned.Bytes, a.SearchSeconds, a.Reuse.ReadHits, a.Reuse.ReadMisses, spent, wall)
					}
				}
			})
		}
	}
	memo891On = false
	for k, p := range cur {
		ent, m, e := s.headServed("b", k)
		if e != nil || ent.size != int64(len(p.data)) {
			t.Fatal(e)
		}
		got, e := s.readServedRange(m, 0, ent.size)
		if e != nil || sha256.Sum256(got) != p.sum {
			t.Fatal("exact current", k, e)
		}
		hs, _, e := s.ListVersions("b", k)
		if e != nil {
			t.Fatal(e)
		}
		want := map[[32]byte]int{}
		for _, p := range hist[k] {
			want[p.sum]++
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
				t.Fatal("exact history", k)
			}
			want[sum]--
		}
		for _, n := range want {
			if n != 0 {
				t.Fatal("missing original history")
			}
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}
