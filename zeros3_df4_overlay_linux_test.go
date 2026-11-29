//go:build linux

package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// df4Overlay tests transient whole-object reuse. The existing DF2 flight cap
// prices in-progress producers. The cache is bounded separately and accounts
// for readers whose entries remain pinned through a slow delivery.
type df4Overlay struct {
	mu          sync.Mutex
	cache       map[satReplayKey]*df4Body
	seen        map[satReplayKey]df4Demand
	size, limit int
	clock       uint64
	policy      string
	flights     *satReplay
	stats       df4OverlayStats
}

type df4OverlayStats struct {
	Hits, Misses, Inserted, Evicted, Refused uint64
	RangeHits, RangeMisses                   uint64
	Resident, Peak                           int
}

type df4Body struct {
	data    []byte
	seq     uint64
	refs    int
	buildNS int64
}

type df4Demand struct {
	last uint64
	warm uint64
}

func newDF4Overlay(policy string, limit int) *df4Overlay {
	return &df4Overlay{cache: make(map[satReplayKey]*df4Body), seen: make(map[satReplayKey]df4Demand), policy: policy, limit: limit, flights: newSatReplay(policy != "lru-unmerged")}
}

func (s *df4Overlay) serve(store *Store, ctx context.Context, bucket, key string, man *servedManifest) (objectReader, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	identity, replay := satWholePlan(store, bucket, key, man)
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
		return &df4OverlayReader{body: body, cache: s, end: len(body.data)}, nil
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
	identity, replay := satWholePlan(store, bucket, key, man)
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
	return &df4OverlayReader{body: body, cache: s, pos: int(rng.start), end: int(rng.end) + 1}, nil
}

func (s *df4Overlay) note(key satReplayKey) {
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

func (s *df4Overlay) score(key satReplayKey, cost int64, n int) float64 {
	d := s.seen[key]
	return float64(cost) * float64(d.warm) / (float64(n) * float64(1+(s.clock-d.last)/8))
}

func (s *df4Overlay) insert(key satReplayKey, data []byte, elapsed int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := cap(data)
	if len(data) == 0 || n > s.limit || s.cache[key] != nil ||
		(s.policy == "two-hit" || s.policy == "rent") && s.seen[key].warm < 2 {
		s.stats.Refused++
		return
	}
	// Price all evictions before applying any. A pinned reader keeps its
	// bytes charged even when a different revision becomes popular.
	var victims []satReplayKey
	var reclaimed int
	var displaced float64
	for s.size-reclaimed+n > s.limit {
		var victim satReplayKey
		var oldest *df4Body
		best := float64(0)
		for k, b := range s.cache {
			already := false
			for _, v := range victims {
				already = already || v == k
			}
			if already || b.refs > 0 {
				continue
			}
			score := float64(b.seq)
			if s.policy == "rent" {
				score = s.score(k, b.buildNS, cap(b.data))
			}
			if oldest == nil || score < best || score == best && b.seq < oldest.seq {
				oldest, victim, best = b, k, score
			}
		}
		if oldest == nil {
			s.stats.Refused++
			return
		}
		victims = append(victims, victim)
		reclaimed += cap(oldest.data)
		displaced += best * float64(cap(oldest.data))
	}
	if s.policy == "rent" && s.score(key, elapsed, n)*float64(n) <= displaced {
		s.stats.Refused++
		return
	}
	for _, victim := range victims {
		s.size -= cap(s.cache[victim].data)
		delete(s.cache, victim)
		s.stats.Evicted++
	}
	s.cache[key] = &df4Body{data: data, seq: s.clock, buildNS: elapsed}
	s.size += n
	s.stats.Inserted++
	s.stats.Resident = s.size
	s.stats.Peak = max(s.stats.Peak, s.size)
}

func (s *df4Overlay) counts() (df4OverlayStats, satReplayStats) {
	s.mu.Lock()
	a := s.stats
	s.mu.Unlock()
	s.flights.mu.Lock()
	b := s.flights.stats
	s.flights.mu.Unlock()
	return a, b
}

type df4OverlayReader struct {
	body  *df4Body
	cache *df4Overlay
	pos   int
	end   int
}

func (r *df4OverlayReader) next() ([]byte, error) {
	if r.pos == r.end {
		return nil, io.EOF
	}
	start := r.pos
	r.pos = min(r.pos+repStreamPiece, r.end)
	return r.body.data[start:r.pos], nil
}

func (r *df4OverlayReader) close() {
	if r.body == nil {
		return
	}
	r.cache.mu.Lock()
	r.body.refs--
	r.cache.mu.Unlock()
	r.body = nil
}

func TestDF4OverlayChargePinnedReader(t *testing.T) {
	cache := newDF4Overlay("lru", 80)
	prior := satReplayKey{bucket: "b", key: "k", manifest: "old"}
	current := satReplayKey{bucket: "b", key: "k", manifest: "new"}
	payload := make([]byte, 40, 60)
	cache.insert(prior, payload, 10)
	cache.cache[prior].refs++
	reader := &df4OverlayReader{body: cache.cache[prior], cache: cache}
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

func TestDF4RangeReuseTracksSignedRevision(t *testing.T) {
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
	overlay := newDF4Overlay("lru", 4<<20)
	srv, signer := newTestServerAndSignerFor(t, l.s)
	srv.researchReplay = func(ctx context.Context, bucket, key string, man *servedManifest) (objectReader, error) {
		return overlay.serve(l.s, ctx, bucket, key, man)
	}
	srv.researchRange = func(ctx context.Context, bucket, key string, man *servedManifest, rng byteRange) (objectReader, error) {
		return overlay.serveRange(l.s, ctx, bucket, key, man, rng)
	}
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
	l.put("target", base)
	read("bytes=0-127", http.StatusPartialContent, base[:128])
	read("", http.StatusOK, base)
	cache, flights := overlay.counts()
	if cache.RangeHits != 2 || cache.RangeMisses != 1 || flights.Producers != 1 {
		t.Fatalf("expected 2 range hits, 1 range miss and 1 producer, got %+v %+v", cache, flights)
	}
	l.verifyOK("DF4 range cache revision replacement")
}
