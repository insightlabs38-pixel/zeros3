//go:build linux

package main

import (
	"context"
	"io"
	"sync"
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
	return &df4Overlay{cache: make(map[satReplayKey]*df4Body), seen: make(map[satReplayKey]df4Demand), policy: policy, limit: limit, flights: newSatReplay(true)}
}

func (s *df4Overlay) serve(store *Store, ctx context.Context, bucket, key string, man *servedManifest) (objectReader, error) {
	identity, replay := satWholePlan(store, bucket, key, man)
	if replay == nil {
		return nil, nil
	}
	s.mu.Lock()
	s.clock++
	if body := s.cache[identity]; body != nil {
		s.stats.Hits++
		body.seq = s.clock
		body.refs++
		s.note(identity)
		s.mu.Unlock()
		return &df4OverlayReader{body: body, cache: s}, nil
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
		s.policy != "lru" && s.seen[key].warm < 2 {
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
}

func (r *df4OverlayReader) next() ([]byte, error) {
	if r.pos == len(r.body.data) {
		return nil, io.EOF
	}
	start := r.pos
	r.pos = min(r.pos+repStreamPiece, len(r.body.data))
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
