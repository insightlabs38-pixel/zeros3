package main

import (
	"bytes"
	"cmp"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
)

type lr496Read struct {
	sum    [32]byte
	pack   string
	stored int64
}
type lr496Shape struct {
	data [][]byte
	root string
}

func lr496Trace(t *testing.T, f lr496Shape, hotStart int, seed uint64, cold bool) ([]lr496Read, *packState) {
	t.Helper()
	s, e := OpenStore(f.root)
	mustOK(t, e)
	defer s.Close()
	if cold {
		s.ccache = newChunkCache(0)
	}
	lr496Grouped.Store(0)
	st := s.packSnap()
	var reads []lr496Read
	var mu sync.Mutex
	var invalid int
	s.packTrace = &packTrace{OnRecord: func(sum *[32]byte, pack int32, off int64, stored, logical uint32, codec byte, readNS, decodeNS int64) {
		mu.Lock()
		defer mu.Unlock()
		if pack < 0 || int(pack) >= len(st.packs) {
			invalid++
			return
		}
		reads = append(reads, lr496Read{*sum, st.packs[pack].id, int64(stored)})
	}}
	creds := Credentials{AccessKeyID: "AKIALR496LOCAL001", SecretAccessKey: "LR496FixtureOnly012340123401234"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	server := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer server.Close()
	rng := rand.New(rand.NewPCG(seed, 60))
	for i := range 1440 {
		var k int
		if hotStart < 0 || i%7 == 0 {
			k = rng.IntN(len(f.data))
		} else {
			k = (hotStart + rng.IntN(48)) % len(f.data)
		}
		data := f.data[k]
		start := rng.IntN(len(data) - 4096 + 1)
		r := doSignedRequest(t, server.Client(), server.URL, signer, http.MethodGet, fmt.Sprintf("/b/k-%05d", k), nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", start, start+4095)})
		p, e := io.ReadAll(r.Body)
		mustOK(t, e)
		mustOK(t, r.Body.Close())
		if r.StatusCode != http.StatusPartialContent || !bytes.Equal(p, data[start:start+4096]) {
			t.Fatal("signed bytes mismatch", k, i)
		}
	}
	server.Close()
	mu.Lock()
	defer mu.Unlock()
	if len(reads) == 0 || invalid != 0 {
		t.Fatal("no complete packed trace", len(reads), invalid)
	}
	var seen int64
	for _, r := range reads {
		seen += r.stored
	}
	t.Logf("LR496 capture cold=%t hot=%d seed=%d signed_requests=1440 packed_callbacks=%d grouped_callbacks=%d wrapper_bytes=%d", cold, hotStart, seed, len(reads), lr496Grouped.Load(), seen)
	return reads, st
}

func TestLR496HeatTransfer(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	type heat struct {
		id [32]byte
		n  int64
	}
	type group struct {
		pack       string
		heat, cost int64
	}
	for _, mixed := range []bool{false, true} {
		t.Run(fmt.Sprintf("mixed=%t", mixed), func(t *testing.T) {
			f := lr496Shape{lr496Corpus(t, mixed), t.TempDir()}
			s, e := OpenStore(f.root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i, d := range f.data {
				_, e = s.PutObject("b", fmt.Sprintf("k-%05d", i), d, "application/octet-stream", nil)
				mustOK(t, e)
				if (i+1)%30 == 0 {
					s.sealSegments()
				}
			}
			s.sealSegments()
			mustOK(t, s.Close())
			trainWarm, old := lr496Trace(t, f, 7, 160, false)
			trainCold, _ := lr496Trace(t, f, 7, 160, true)
			res, e := repackStore(f.root, repackOptions{RawMinBenefit: 0.05, TargetBytes: 2 << 20, MaxLivePercent: 50, MaxSourcePacks: 8, Compress: true})
			mustOK(t, e)
			if res.PacksWritten == 0 {
				t.Fatal("no true replacement")
			}
			check, e := OpenStore(f.root)
			mustOK(t, e)
			ver, e := check.Verify(true)
			mustOK(t, e)
			if !ver.OK() {
				t.Fatal("deep verification")
			}
			defer check.Close()
			st := check.packSnap()
			now := map[string]int64{}
			for _, p := range st.packs {
				now[p.id] = p.size
			}
			nold := 0
			for _, q := range old.packs {
				if _, ok := now[q.id]; ok {
					nold++
				}
			}
			if nold == 0 || nold == len(now) {
				t.Fatal("need a mix of surviving and replaced packs", nold, len(now))
			}
			for _, cold := range []bool{false, true} {
				train := trainWarm
				if cold {
					train = trainCold
				}
				stable, _ := lr496Trace(t, f, 7, 240, cold)
				changed, _ := lr496Trace(t, f, len(f.data)/2, 360, cold)
				uniform, _ := lr496Trace(t, f, -1, 480, cold)
				counts := map[[32]byte]int64{}
				prev := map[string]int64{}
				for _, r := range train {
					counts[r.sum]++
					prev[r.pack] += r.stored
				}
				top := make([]heat, 0, len(counts))
				for id, n := range counts {
					top = append(top, heat{id, n})
				}
				slices.SortFunc(top, func(a, b heat) int { return cmp.Or(cmp.Compare(-a.n, -b.n), bytes.Compare(a.id[:], b.id[:])) })
				projected := func(capacity int) map[string]int64 {
					m := map[string]int64{}
					for _, x := range top[:min(len(top), capacity)] {
						var tmp [4]packLoc
						loc := st.appendLocs(tmp[:0], x.id)
						if len(loc) != 0 {
							m[st.packs[loc[0].pack].id] += int64(loc[0].stored) * x.n
						}
					}
					return m
				}
				pick := func(scores map[string]int64, budget int64) map[string]bool {
					g := make([]group, 0, len(scores))
					for p, n := range scores {
						if sz := now[p]; sz > 0 {
							g = append(g, group{p, n, sz})
						}
					}
					slices.SortFunc(g, func(a, b group) int {
						return cmp.Or(cmp.Compare(b.heat*a.cost, a.heat*b.cost), cmp.Compare(a.pack, b.pack))
					})
					chosen := map[string]bool{}
					for _, x := range g {
						if x.cost <= budget {
							chosen[x.pack] = true
							budget -= x.cost
						}
					}
					return chosen
				}
				cases := []struct {
					label string
					reads []lr496Read
				}{{"stable", stable}, {"shifted", changed}, {"uniform", uniform}}
				for _, hold := range cases {
					actual := map[string]int64{}
					var total int64
					for _, r := range hold.reads {
						actual[r.pack] += r.stored
						total += r.stored
					}
					for _, capBytes := range []int64{2 << 20, 4 << 20, 8 << 20} {
						for _, lane := range []struct {
							label string
							m     map[string]int64
						}{{"old-id", prev}, {"digest256", projected(256)}, {"digest4096", projected(4096)}, {"hindsight", actual}} {
							hit := int64(0)
							cost := int64(0)
							for p := range pick(lane.m, capBytes) {
								hit += actual[p]
								cost += now[p]
							}
							t.Logf("LR496 mixed=%t cold=%t cohort=%s lane=%s cap=%d chosen_file_bytes=%d covered_wrapper_bytes=%d total_wrapper_bytes=%d retained_packs=%d written=%d records_trained=%d",
								mixed, cold, hold.label, lane.label, capBytes, cost, hit, total, nold, res.PacksWritten, len(top))
						}
					}
				}
			}
		})
	}
}
