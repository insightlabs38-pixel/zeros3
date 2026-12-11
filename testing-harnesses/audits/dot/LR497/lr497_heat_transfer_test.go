package main

import (
	"bytes"
	"cmp"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
)

type lr497Read struct {
	sum    [32]byte
	pack   string
	stored int64
}
type lr497Shape struct {
	data [][]byte
	root string
}

func lr497Trace(t *testing.T, f lr497Shape, hotStart int, seed uint64, cold bool) ([]lr497Read, *packState) {
	t.Helper()
	s, e := OpenStore(f.root)
	mustOK(t, e)
	defer s.Close()
	if cold {
		s.ccache = newChunkCache(0)
	}
	lr497Grouped.Store(0)
	st := s.packSnap()
	var reads []lr497Read
	var mu sync.Mutex
	var invalid int
	s.packTrace = &packTrace{OnRecord: func(sum *[32]byte, pack int32, off int64, stored, logical uint32, codec byte, readNS, decodeNS int64) {
		mu.Lock()
		defer mu.Unlock()
		if pack < 0 || int(pack) >= len(st.packs) {
			invalid++
			return
		}
		reads = append(reads, lr497Read{*sum, st.packs[pack].id, int64(stored)})
	}}
	creds := Credentials{AccessKeyID: "AKIALR497LOCAL001", SecretAccessKey: "LR497FixtureOnly012340123401234"}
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
	t.Logf("LR497 capture cold=%t hot=%d seed=%d signed_requests=1440 packed_callbacks=%d grouped_callbacks=%d wrapper_bytes=%d", cold, hotStart, seed, len(reads), lr497Grouped.Load(), seen)
	return reads, st
}

func TestLR497HeatTransfer(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	type heat struct {
		id [32]byte
		n  int64
	}
	for _, mixed := range []bool{false, true} {
		t.Run(fmt.Sprintf("mixed=%t", mixed), func(t *testing.T) {
			f := lr497Shape{lr497Corpus(t, mixed), t.TempDir()}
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
			trainWarm, old := lr497Trace(t, f, 7, 160, false)
			trainCold, _ := lr497Trace(t, f, 7, 160, true)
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
				stable, _ := lr497Trace(t, f, 7, 240, cold)
				changed, _ := lr497Trace(t, f, len(f.data)/2, 360, cold)
				uniform, _ := lr497Trace(t, f, -1, 480, cold)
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

				scores256 := projected(256)
				scores4096 := projected(4096)
				facts := func(rs []lr497Read) map[string]int64 {
					out := map[string]int64{}
					for _, r := range rs {
						out[r.pack] += r.stored
					}
					return out
				}
				stableFact, shiftedFact, uniformFact := facts(stable), facts(changed), facts(uniform)
				for _, pack := range slices.Sorted(maps.Keys(now)) {
					t.Logf("LR497 facts mixed=%t cold=%t pack=%s cost=%d old=%d digest256=%d digest4096=%d stable=%d shifted=%d uniform=%d",
						mixed, cold, pack, now[pack], prev[pack], scores256[pack], scores4096[pack], stableFact[pack], shiftedFact[pack], uniformFact[pack])
				}

			}
		})
	}
}
