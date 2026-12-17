//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// df4Overlay tests transient whole-object reuse. The existing DF2 flight cap
// prices in-progress producers. The cache is bounded separately and accounts
// for readers whose entries remain pinned through a slow delivery.
type df4Overlay struct {
	*verifiedBodyCache
	seen    map[verifiedReplayRevision]df4Demand
	policy  string
	flights *verifiedReplayScheduler
}

type df4Demand struct {
	last uint64
	warm uint64
}

func newDF4Overlay(policy string, limit int) *df4Overlay {
	return &df4Overlay{verifiedBodyCache: newVerifiedBodyCache(limit), seen: make(map[verifiedReplayRevision]df4Demand), policy: policy, flights: newVerifiedReplayScheduler(policy != "lru-unmerged")}
}

func (s *df4Overlay) serve(store *Store, ctx context.Context, bucket, key string, man *servedManifest) (objectReader, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	identity, replay := planVerifiedDeflateReplay(store, bucket, key, man)
	if replay == nil {
		return nil, nil
	}
	s.mu.Lock()
	if err := ctx.Err(); err != nil {
		s.mu.Unlock()
		return nil, err
	}
	s.clock++
	if body := s.cache[identity]; body != nil {
		s.stats.Hits++
		body.seq = s.clock
		body.refs++
		s.note(identity)
		s.mu.Unlock()
		return &verifiedBodyReader{body: body, cache: s.verifiedBodyCache, end: len(body.data)}, nil
	}
	s.stats.Misses++
	s.note(identity)
	s.mu.Unlock()
	return s.flights.open(ctx, identity, func(ctx context.Context) ([]byte, error) {
		t0 := time.Now()
		data, err := replay(ctx)
		if err == nil && ctx.Err() == nil {
			s.insert(identity, data, time.Since(t0).Nanoseconds())
		}
		return data, err
	})
}

func (s *df4Overlay) serveRange(store *Store, ctx context.Context, bucket, key string, man *servedManifest, rng byteRange) (objectReader, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	identity, replay := planVerifiedDeflateReplay(store, bucket, key, man)
	if replay == nil {
		return nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body := s.cache[identity]
	if body == nil || rng.start < 0 || rng.start > rng.end || rng.end >= int64(len(body.data)) {
		s.stats.RangeMisses++
		return nil, nil
	}
	s.stats.RangeHits++
	s.clock++
	body.seq = s.clock
	body.refs++
	return &verifiedBodyReader{body: body, cache: s.verifiedBodyCache, pos: int(rng.start), end: int(rng.end) + 1}, nil
}

func (s *df4Overlay) note(key verifiedReplayRevision) {
	d, exists := s.seen[key]
	if !exists && len(s.seen) == 256 {
		for candidate, last := range s.seen {
			if s.clock-last.last > 64 {
				delete(s.seen, candidate)
			}
		}
		if len(s.seen) == 256 {
			clear(s.seen)
		}
	}
	if s.clock-d.last > 64 {
		d.warm = 0
	}
	d.warm = min(d.warm+1, 16)
	d.last = s.clock
	s.seen[key] = d
}

func (s *df4Overlay) score(key verifiedReplayRevision, cost int64, n int) float64 {
	d := s.seen[key]
	return float64(cost) * float64(d.warm) / (float64(n) * float64(1+(s.clock-d.last)/8))
}

func (s *df4Overlay) insert(key verifiedReplayRevision, data []byte, elapsed int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if (s.policy == "two-hit" || s.policy == "rent") && s.seen[key].warm < 2 {
		s.stats.Refused++
		return
	}
	var price func(verifiedReplayRevision, int64, int) float64
	if s.policy == "rent" {
		price = s.score
	}
	s.putLocked(key, data, elapsed, price)
}

func (s *df4Overlay) counts() (verifiedBodyStats, verifiedReplayStats) {
	s.mu.Lock()
	a := s.stats
	s.mu.Unlock()
	s.flights.mu.Lock()
	b := s.flights.stats
	s.flights.mu.Unlock()
	return a, b
}

func TestDF4OverlayChargePinnedReader(t *testing.T) {
	cache := newDF4Overlay("lru", 80)
	prior := verifiedReplayRevision{bucket: "b", key: "k", manifest: "old"}
	current := verifiedReplayRevision{bucket: "b", key: "k", manifest: "new"}
	payload := make([]byte, 40, 60)
	cache.insert(prior, payload, 10)
	cache.cache[prior].refs++
	reader := &verifiedBodyReader{body: cache.cache[prior], cache: cache.verifiedBodyCache}
	cache.insert(current, payload, 10)
	a, _ := cache.counts()
	if a.Resident != 60 || a.Refused != 1 || cache.cache[current] != nil {
		t.Fatalf("cache reused the pinned reader's budget: %+v", a)
	}
	reader.close()
	cache.insert(current, payload, 10)
	a, _ = cache.counts()
	if cache.cache[prior] != nil || a.Resident != 60 || a.Peak != 60 || a.Evicted != 1 {
		t.Fatalf("closed reader did not release its budget: %+v", a)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := cache.serve(nil, ctx, "b", "k", nil); err != context.Canceled {
		t.Fatalf("canceled lookup returned %v", err)
	}
}

func TestDF4VerifiedTierLimits(t *testing.T) {
	srv := &Server{}
	if err := srv.enableVerifiedReplayTier(0); err == nil || srv.verifiedReplay != nil {
		t.Fatal("accepted an invalid byte budget")
	}
	mustOK(t, srv.enableVerifiedReplayTier(4096))
	oversized := &servedManifest{man: manifestV1{TotalLength: 4097}}
	if rd, err := srv.verifiedReplay.open(nil, t.Context(), "b", "key", oversized, byteRange{start: 0, end: 4096}, false); rd != nil || err != nil {
		t.Fatalf("body beyond tier capacity should fall back, got %v %v", rd, err)
	}
	cache := srv.verifiedReplay.verifiedBodyCache
	for i := range verifiedBodyMaxEntries + 8 {
		cache.clock++
		cache.putLocked(verifiedReplayRevision{bucket: "b", key: fmt.Sprint(i)}, []byte{0}, 0, nil)
	}
	if len(cache.cache) != verifiedBodyMaxEntries || cache.stats.Evicted != 8 || cache.stats.Resident != verifiedBodyMaxEntries {
		t.Fatalf("entry cap was bypassed by small objects: %+v", cache.stats)
	}
	if cache.cache[verifiedReplayRevision{bucket: "b", key: "0"}] != nil {
		t.Fatal("the least recently used entry was not evicted")
	}
}

func TestDF4RangeReuseTracksSignedRevision(t *testing.T) {
	g1CDCSpecific(t, "cdcref") // DF39: the fixture builds records or representations whose components are named CDC chunk ids of another object
	raw := gf2TarFixture(t, false)
	base := gf2GzipFixture(t, raw, 1, 65<<10, "basis.tar")
	target := gf2GzipFixture(t, raw, 9, 83<<10, "target.tar")
	l := newAuthLab(t)
	l.put("base", base)
	l.put("target", target)
	mustOK(t, l.s.ensureFeature(agFeature))
	gf7Publish(t, l, base, target, l.man("base"), l.man("target"))
	_, err := l.s.finishAuthorityArchive(t.Context(), 0)
	mustOK(t, err)
	srv, signer := newTestServerAndSignerFor(t, l.s)
	if srv.verifiedReplay != nil {
		t.Fatal("replay tier is enabled without an explicit opt-in")
	}
	mustOK(t, srv.enableVerifiedReplayTier(4<<20))
	server := httptest.NewServer(srv)
	defer server.Close()
	read := func(rng string, status int, want []byte) {
		t.Helper()
		headers := map[string]string{}
		if rng != "" {
			headers["Range"] = rng
		}
		resp := doSignedRequest(t, server.Client(), server.URL, signer, "GET", "/b/target", nil, headers)
		defer resp.Body.Close()
		got, err := io.ReadAll(resp.Body)
		mustOK(t, err)
		if resp.StatusCode != status || !bytes.Equal(got, want) {
			t.Fatalf("range %q returned status %d and %d bytes, want %d and %d bytes", rng, resp.StatusCode, len(got), status, len(want))
		}
	}
	read("bytes=0-127", http.StatusPartialContent, target[:128])
	read("", http.StatusOK, target)
	read("bytes=0-127", http.StatusPartialContent, target[:128])
	read("bytes=-121", http.StatusPartialContent, target[len(target)-121:])
	unsigned, err := server.Client().Get(server.URL + "/b/target")
	mustOK(t, err)
	_ = unsigned.Body.Close()
	if unsigned.StatusCode != http.StatusForbidden {
		t.Fatalf("unsigned warmed object returned %d", unsigned.StatusCode)
	}
	l.verifyOK("DF4 warmed body before cache invalidation")
	read("bytes=0-127", http.StatusPartialContent, target[:128])
	read("", http.StatusOK, target)
	cache, flights := srv.verifiedReplay.counts()
	if cache.RangeHits != 2 || cache.RangeMisses != 2 || flights.Producers != 2 {
		t.Fatalf("expected 2 range hits, 2 range misses and 2 producers, got %+v %+v", cache, flights)
	}

	// A warm verified body must not hide physical damage from Verify or
	// service after Verify invalidates the serving caches.
	var closure bytes.Buffer
	id := sha256.Sum256(target)
	mustOK(t, l.s.ExportAuthorityClosure(id, &closure))
	peer := newAuthLab(t)
	mustOK(t, peer.s.ImportAuthorityClosure(&closure))
	peer.put("target", target)
	_, config := fb16TestServer(t, peer, "df4-cached-body", true, false)
	config.Key = "target"
	record, err := l.s.authLoad(id)
	mustOK(t, err)
	wire, err := l.s.casRead(record.Root.Rep)
	mustOK(t, err)
	rep, err := unmarshalRep(wire, repProdLimits)
	mustOK(t, err)
	plan, err := parseDeflateTranslate(rep.Recipe)
	mustOK(t, err)
	removeChunkAnyLayout(t, l.s, plan.index.Frames[0].Program)
	verified, err := l.s.Verify(true)
	mustOK(t, err)
	if verified.OK() {
		t.Fatal("physical fault was not found by Verify")
	}
	broken := doSignedRequest(t, server.Client(), server.URL, signer, "GET", "/b/target", nil, nil)
	_ = broken.Body.Close()
	if broken.StatusCode < http.StatusBadRequest {
		t.Fatalf("read after Verify returned cached success for a damaged closure, status %d", broken.StatusCode)
	}
	mustOK(t, l.s.recoverAuthorityFromPeer("b", "target", "", config))
	read("", http.StatusOK, target)

	l.put("target", base)
	read("bytes=0-127", http.StatusPartialContent, base[:128])
	read("", http.StatusOK, base)
	l.verifyOK("DF4 range cache revision replacement")
}
