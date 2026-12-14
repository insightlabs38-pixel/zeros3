package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type ma3255CacheFixture struct {
	s      *Store
	bodies [3][]byte
	sums   [3][32]byte
	signed func(int)
}

func ma3255SignedCache(t *testing.T) ma3255CacheFixture {
	t.Helper()
	srv, signer := newTestServerAndSigner(t)
	s := srv.store
	const pieceBytes = 4096
	s.ccache = newChunkCache(chunkCacheShards * 2 * (pieceBytes + 128))
	mustOK(t, s.CreateBucket("audit"))
	out := ma3255CacheFixture{s: s}
	for i, n := 0, uint64(0); i < 3; n++ {
		p := bytes.Repeat([]byte{0x71}, pieceBytes)
		binary.LittleEndian.PutUint64(p, n)
		sum := sha256.Sum256(p)
		if i != 0 && sum[0]&(chunkCacheShards-1) != out.sums[0][0]&(chunkCacheShards-1) {
			continue
		}
		out.bodies[i], out.sums[i] = p, sum
		_, e := s.PutObject("audit", fmt.Sprint(i), p, "application/octet-stream", nil)
		mustOK(t, e)
		_, m, e := s.HeadObject("audit", fmt.Sprint(i))
		mustOK(t, e)
		sm, e := newServedManifest(m, [32]byte{})
		mustOK(t, e)
		if sm.sum(0) != sum || sm.length(0) != pieceBytes {
			t.Fatal("fixture is not the expected verified single chunk")
		}
		i++
	}
	web := httptest.NewServer(srv)
	t.Cleanup(web.Close)
	client := web.Client()
	out.signed = func(i int) {
		t.Helper()
		req := mustSignedRequest(t, signer, http.MethodGet, fmt.Sprintf("%s/audit/%d", web.URL, i), nil)
		resp, e := client.Do(req)
		mustOK(t, e)
		got, e := io.ReadAll(resp.Body)
		mustOK(t, e)
		mustOK(t, resp.Body.Close())
		if resp.StatusCode != 200 || !bytes.Equal(got, out.bodies[i]) {
			t.Fatalf("GET %d not exact status=%d size=%d: %q", i, resp.StatusCode, len(got), got[:min(len(got), 128)])
		}
	}
	for i := range 2 {
		out.signed(i)
		out.signed(i)
	}
	return out
}
func TestMA3255BackgroundCanChangeServingVictim(t *testing.T) {
	for _, background := range []bool{false, true} {
		t.Run(fmt.Sprint(background), func(t *testing.T) {
			f := ma3255SignedCache(t)
			cache := f.s.ccache
			shard := cache.shard(&f.sums[0])
			shard.mu.RLock()
			a, b := shard.m[f.sums[0]], shard.m[f.sums[1]]
			valid := len(shard.ring) == 2 && shard.hand == 0 && shard.ring[0] == a && shard.ring[1] == b && a != nil && b != nil && !a.ref.Load() && !b.ref.Load()
			shard.mu.RUnlock()
			if !valid {
				t.Fatal("not the expected freshly admitted CLOCK entries")
			}
			before := cache.stats()
			if background {
				_, man, e := f.s.HeadObject("audit", "0")
				mustOK(t, e)
				got, e := f.s.manifestBytes(man)
				mustOK(t, e)
				if !bytes.Equal(got, f.bodies[0]) {
					t.Fatal("background wrong bytes")
				}
			}
			after := cache.stats()
			if after.Admits != before.Admits || after.Entries != before.Entries || a.ref.Load() != background {
				t.Fatal("background CLOCK witness absent", before, after, a.ref.Load())
			}
			f.signed(2)
			f.signed(2)
			shard.mu.RLock()
			_, keepA := shard.m[f.sums[0]]
			_, keepB := shard.m[f.sums[1]]
			_, keepC := shard.m[f.sums[2]]
			shard.mu.RUnlock()
			if keepA != background || keepB == background || !keepC {
				t.Fatal("wrong eventual cache resident", keepA, keepB, keepC)
			}
			before = cache.stats()
			f.signed(1)
			after = cache.stats()
			if !background && after.Hits <= before.Hits || background && after.Misses <= before.Misses {
				t.Fatal("signed hit/miss outcome did not change", before, after)
			}
			t.Logf("MA3255 exact CLOCK background=%v retained_A=%v retained_B=%v serving_extra_misses=%d", background, keepA, keepB, after.Misses-before.Misses)
		})
	}
}

func TestMA3255BackgroundCanMoveAdmissionFeedback(t *testing.T) {
	f := ma3255SignedCache(t)
	cache := f.s.ccache
	sh := cache.shard(&f.sums[0])
	sh.throttle.Store(4)
	_, m, e := f.s.HeadObject("audit", "0")
	mustOK(t, e)
	before := cache.stats()
	for range chunkAdaptEvery {
		got, e := f.s.manifestBytes(m)
		mustOK(t, e)
		if !bytes.Equal(got, f.bodies[0]) {
			t.Fatal("background wrong bytes")
		}
	}
	after := cache.stats()
	got := sh.throttle.Load()
	if after.Admits != before.Admits || after.Entries != before.Entries || after.Hits-before.Hits != chunkAdaptEvery || got >= 4 {
		t.Fatal("background feedback did not move", before, after, got)
	}
	t.Logf("MA3255 exact feedback reads=%d admissions=%d throttle=4/%d", after.Hits-before.Hits, after.Admits-before.Admits, got)
}
