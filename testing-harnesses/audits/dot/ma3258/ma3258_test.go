package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMA3258SignedCachePressure(t *testing.T) {
	oldAge := cacheRevalidateAfter
	cacheRevalidateAfter = 0 // keep age effects out of this policy replay; tested separately
	defer func() { cacheRevalidateAfter = oldAge; ma3257Mode.Store(0) }()
	const capacity = 32
	const pieceBytes = 4096
	rounds := 256
	if testing.Short() {
		rounds = 48
	}
	for _, shape := range []string{"shifted", "overlap", "sweep"} {
		for _, arm := range []uint32{0, 1, 2, 3, 0} {
			t.Run(fmt.Sprintf("%s/mode-%d", shape, arm), func(t *testing.T) {
				ma3257Mode.Store(arm)
				srv, signer := newTestServerAndSigner(t)
				s := srv.store
				s.ccache = newChunkCache(chunkCacheShards * capacity * (pieceBytes + 128))
				mustOK(t, s.CreateBucket("audit"))
				const files = 4 * capacity
				var bodies [files][]byte
				var sums [files][32]byte
				var mans [files]manifestV1
				var keys [files]string
				for i, n := 0, uint64(0); i < files; n++ {
					p := bytes.Repeat([]byte{0x71}, pieceBytes)
					binary.LittleEndian.PutUint64(p, n)
					sum := sha256.Sum256(p)
					if i != 0 && sum[0]&(chunkCacheShards-1) != sums[0][0]&(chunkCacheShards-1) {
						continue
					}
					bodies[i], sums[i], keys[i] = p, sum, fmt.Sprintf("k%04d", i)
					_, e := s.PutObject("audit", keys[i], p, "application/octet-stream", nil)
					mustOK(t, e)
					_, m, e := s.HeadObject("audit", keys[i])
					mustOK(t, e)
					mans[i] = m
					sm, e := newServedManifest(m, [32]byte{})
					mustOK(t, e)
					if sm.sum(0) != sum || sm.length(0) != pieceBytes {
						t.Fatal("not a single store chunk")
					}
					i++
				}
				web := httptest.NewServer(srv)
				defer web.Close()
				httpc := web.Client()
				sh := s.ccache.shard(&sums[0])
				totals := func() (int64, int64) { return sh.hits.Load() + sh.bgHits.Load(), sh.misses.Load() + sh.bgMisses.Load() }
				request := func(i int, bg bool) (hit, miss int64) {
					t.Helper()
					h, m := totals()
					if bg {
						got, e := s.manifestBytes(mans[i])
						mustOK(t, e)
						if !bytes.Equal(got, bodies[i]) {
							t.Fatal("background byte mismatch", i)
						}
					} else {
						req := mustSignedRequest(t, signer, http.MethodGet, web.URL+"/audit/"+keys[i], nil)
						resp, e := httpc.Do(req)
						mustOK(t, e)
						got, e := io.ReadAll(resp.Body)
						mustOK(t, e)
						mustOK(t, resp.Body.Close())
						if resp.StatusCode != 200 || !bytes.Equal(got, bodies[i]) {
							t.Fatal("signed byte/status mismatch", i, resp.StatusCode)
						}
					}
					h2, m2 := totals()
					if h2-h+m2-m != 1 {
						t.Fatal("bad one-chunk cache accounting", h2-h, m2-m)
					}
					return h2 - h, m2 - m
				}
				for i := range capacity {
					request(i, false)
					request(i, false)
				}
				rng := rand.New(rand.NewSource(325872))
				var fm, bm int64
				a0 := sh.admits.Load()
				for step := range rounds {
					for j := range 8 {
						u := rng.Float64()
						key := int(u * u * capacity)
						if shape == "shifted" && step >= rounds/2 {
							key += capacity
						}
						if shape == "sweep" {
							key = (step*8 + j) % files
						}
						_, d := request(key, false)
						fm += d
					}
					for j := range 20 {
						key := (step + j) % (capacity / 2)
						if shape == "overlap" {
							u := rng.Float64()
							key = int(u * u * capacity)
						}
						_, d := request(key, true)
						bm += d
					}
				}
				t.Logf("MA3258 exact replay mode=%d shape=%s rounds=%d fg=%d bg=%d fg_miss=%d bg_miss=%d admissions=%d throttle=%d", arm, shape, rounds, 8*rounds, 20*rounds, fm, bm, sh.admits.Load()-a0, sh.throttle.Load())
			})
		}
	}
}
