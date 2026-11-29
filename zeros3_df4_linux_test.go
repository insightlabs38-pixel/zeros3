//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"os"
	"runtime"
	"runtime/metrics"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type df4Request struct {
	kind, path string
	offset, n  int
	payload    []byte
	digest     [32]byte
	release    time.Duration
}

func df4HeapPeak(done <-chan struct{}, peak chan<- uint64) {
	measure := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	var high uint64
	ticks := time.NewTicker(20 * time.Millisecond)
	defer ticks.Stop()
	for {
		metrics.Read(measure)
		high = max(high, measure[0].Value.Uint64())
		select {
		case <-done:
			peak <- high
			return
		case <-ticks.C:
		}
	}
}

func df4Requests(phase string, objs []df0Object, round, count int, expanded bool) []df4Request {
	var requests []df4Request
	for i := range count {
		index := 1
		switch phase {
		case "shift":
			index = 2
		case "distinct":
			index = i % len(objs)
			if expanded {
				index = (i/8 + i%8) % len(objs)
			}
		case "drift":
			index = (i / (max(1, count/8))) % len(objs)
		case "spike":
			if i >= count/4 && i < count/4+16 {
				index = 2
			}
		case "paced":
			if i >= count/3 && i < 2*count/3 {
				index = 2
			}
		case "crossfade":
			if (i*31+i/8*17)%count < i {
				index = 2
			}
		case "alternating":
			index = []int{1, 3, 1, 2, 2, 3, 0, 1}[(i/max(1, count/8))%8]
		case "return":
			index = 1
		}
		o := objs[index]
		q := df4Request{kind: "whole", path: "/b/" + o.key, payload: o.raw}
		switch i % 8 {
		case 0:
			q.kind, q.n = "range4", min(len(o.raw), 4096)
			q.offset = (i*7621 + round*19013) % (len(o.raw) - q.n + 1)
			q.payload = o.raw[q.offset : q.offset+q.n]
		case 1:
			q.kind, q.n = "range64", min(len(o.raw), 64<<10)
			q.offset = (i*7619 + round*18197) % (len(o.raw) - q.n + 1)
			q.payload = o.raw[q.offset : q.offset+q.n]
		case 2:
			q.kind = "head"
		case 3:
			q.kind, q.path, q.payload = "put", fmt.Sprintf("/b/writes/%s-%d-%03d", phase, round, i), []byte(fmt.Sprintf("df4-%d", i))
		}
		q.digest = sha256.Sum256(q.payload)
		requests = append(requests, q)
	}
	if expanded {
		rng := rand.New(rand.NewPCG(669208, 4721))
		for start := 0; start < count; start += 16 {
			window := requests[start:min(start+16, count)]
			rng.Shuffle(len(window), func(i, j int) { window[i], window[j] = window[j], window[i] })
		}
	}
	if phase == "paced" {
		var offset time.Duration
		for i := range requests {
			requests[i].release = offset
			interval := time.Millisecond
			if i >= count/3 && i < 2*count/3 {
				interval = 250 * time.Microsecond
			}
			offset += interval
		}
	}
	return requests
}

func df4SignedPhase(t *testing.T, l *authLab, server *httptest.Server, signer testSigner, client *http.Client,
	mode, phase string, requests []df4Request, clients int, round int) int64 {
	t.Helper()
	type sample struct {
		kind, failure             string
		ns, firstByte, dispatchNS int64
	}
	results := make(chan sample, len(requests))
	start := make(chan struct{})
	var wg sync.WaitGroup
	var t0 time.Time
	maintDone := make(chan map[string]any, 1)
	maintain := phase == "distinct" || phase == "crossfade"
	if maintain {
		go func() {
			<-start
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			opts := b4Opts()
			opts.MaxSourcePacks = 1
			opts.MaxRewriteBytes = 512 << 10
			opts.MaxStageBytes = 512 << 10
			opts.MaxLivePercent = 50
			opts.DutyPercent = 20
			began := time.Now()
			result, err := l.s.maintainOnline(ctx, opts)
			maintDone <- map[string]any{"wall_ns": time.Since(began).Nanoseconds(), "result": result, "error": fmt.Sprint(err)}
		}()
	}
	for c := range clients {
		wg.Add(1)
		go func(c int) {
			defer wg.Done()
			<-start
			for i := c; i < len(requests); i += clients {
				q := requests[i]
				released := t0.Add(q.release)
				if q.release != 0 {
					if hold := time.Until(released); hold > 0 {
						time.Sleep(hold)
					}
				}
				method, status, requestBody := "GET", http.StatusOK, []byte(nil)
				headers := map[string]string{}
				switch q.kind {
				case "range4", "range64":
					headers["Range"] = fmt.Sprintf("bytes=%d-%d", q.offset, q.offset+q.n-1)
					status = http.StatusPartialContent
				case "head":
					method = "HEAD"
				case "put":
					method = "PUT"
					requestBody = q.payload
				}
				started := time.Now()
				request := mustSignedRequest(t, signer, method, server.URL+q.path, requestBody)
				for k, v := range headers {
					request.Header.Set(k, v)
				}
				result := sample{kind: q.kind}
				if phase == "paced" {
					result.dispatchNS = max(0, started.Sub(released).Nanoseconds())
				}
				var firstByte atomic.Int64
				if len(requests) > 112 {
					trace := &httptrace.ClientTrace{GotFirstResponseByte: func() { firstByte.Store(time.Since(started).Nanoseconds()) }}
					request = request.WithContext(httptrace.WithClientTrace(request.Context(), trace))
				}
				resp, err := client.Do(request)
				if err != nil {
					result.failure = err.Error()
				} else {
					if resp.StatusCode != status {
						result.failure = fmt.Sprintf("HTTP %d", resp.StatusCode)
					}
					if method == "GET" && len(requests) > 112 {
						digest := sha256.New()
						size, err := io.Copy(digest, resp.Body)
						if err != nil || size != int64(len(q.payload)) || !bytes.Equal(q.digest[:], digest.Sum(nil)) {
							result.failure = "body bytes differ"
						}
					} else {
						got, err := io.ReadAll(resp.Body)
						if err != nil || method == "GET" && sha256.Sum256(got) != q.digest {
							result.failure = "body bytes differ"
						}
					}
					_ = resp.Body.Close()
					if method == "HEAD" && resp.ContentLength != int64(len(q.payload)) {
						result.failure = "HEAD length differs"
					}
				}
				result.ns = time.Since(started).Nanoseconds()
				result.firstByte = firstByte.Load()
				results <- result
			}
		}(c)
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	ioStart := satCounterFile("/proc/self/io")
	doneMeasuring, heapPeak := make(chan struct{}), make(chan uint64, 1)
	go df4HeapPeak(doneMeasuring, heapPeak)
	cpu := fb13CPU()
	t0 = time.Now()
	close(start)
	wg.Wait()
	wall, cpuNS := time.Since(t0).Nanoseconds(), int64(fb13CPU()-cpu)
	close(doneMeasuring)
	runtime.ReadMemStats(&after)
	ioEnd := satCounterFile("/proc/self/io")
	close(results)
	observed := map[string][]int64{}
	ttfb := map[string][]int64{}
	dispatch := map[string][]int64{}
	offered := map[string][]int64{}
	failures := map[string]int{}
	for r := range results {
		observed[r.kind] = append(observed[r.kind], r.ns)
		if r.firstByte != 0 {
			ttfb[r.kind] = append(ttfb[r.kind], r.firstByte)
		}
		if phase == "paced" {
			dispatch[r.kind] = append(dispatch[r.kind], r.dispatchNS)
			offered[r.kind] = append(offered[r.kind], r.ns+r.dispatchNS)
		}
		if r.failure != "" {
			failures[r.kind+" "+r.failure]++
		}
	}
	percentiles := map[string][]int64{}
	for class, raw := range observed {
		slices.Sort(raw)
		for _, pct := range []int{50, 95, 99} {
			percentiles[class] = append(percentiles[class], raw[(len(raw)*pct+99)/100-1])
		}
	}
	var maint map[string]any
	if maintain {
		maint = <-maintDone
	}
	df0Log(t, "DF4SERVICE", map[string]any{"mode": mode, "phase": phase, "round": round, "clients": clients, "wall_ns": wall, "cpu_ns": cpuNS,
		"alloc_bytes": after.TotalAlloc - before.TotalAlloc, "mallocs": after.Mallocs - before.Mallocs, "gc_cycles": after.NumGC - before.NumGC,
		"heap_peak_sampled_bytes": <-heapPeak, "heap_start_bytes": before.HeapAlloc, "heap_end_bytes": after.HeapAlloc,
		"io": satDiff(ioStart, ioEnd), "requested": len(requests), "failures": failures, "samples_ns": observed,
		"first_byte_ns": ttfb, "dispatch_ns": dispatch, "offered_end_to_end_ns": offered,
		"p50_p95_p99_ns": percentiles, "maintenance": maint})
	if len(failures) != 0 {
		t.Fatalf("signed DF4 service failed exact checks: %v", failures)
	}
	return cpuNS
}

func df4Trial(t *testing.T, seed *authLab, objs []df0Object, mode string, clients, round, count, budget int, confirmation bool) {
	t.Helper()
	l := &authLab{t: t, dir: t.TempDir()}
	mustOK(t, os.CopyFS(l.dir, os.DirFS(seed.dir)))
	pages := df0DropPages(t, l.dir)
	l.s = b4OpenMaint(t, l.dir)
	defer l.close()
	df0MaintenanceSeed(t, l)
	srv, signer := newTestServerAndSignerFor(t, l.s)
	var overlay *df4Overlay
	var counters func() any
	switch mode {
	case "baseline", "merge":
		counters = satConfigure(t, srv, mode)
	case "native-ranges":
		mustOK(t, srv.enableVerifiedReplayTier(budget))
		counters = func() any {
			body, flights := srv.verifiedReplay.counts()
			return map[string]any{"cache": body, "flights": flights}
		}
	default:
		policy := mode
		if mode == "fixed-hot" {
			policy = "lru"
		}
		if mode == "lru-ranges" {
			policy = "lru"
		}
		overlay = newDF4Overlay(policy, budget)
		srv.researchReplay = func(ctx context.Context, bucket, key string, man *servedManifest) (objectReader, error) {
			if mode == "fixed-hot" && key != objs[1].key {
				return nil, nil
			}
			return overlay.serve(l.s, ctx, bucket, key, man)
		}
		if mode == "lru-ranges" {
			srv.researchRange = func(ctx context.Context, bucket, key string, man *servedManifest, rng byteRange) (objectReader, error) {
				return overlay.serveRange(l.s, ctx, bucket, key, man, rng)
			}
		}
	}
	server := httptest.NewServer(srv)
	defer server.Close()
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = clients + 2
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 30 * time.Second}
	last := slices.Clone(objs)
	phases := []string{"stable", "shift", "distinct", "return"}
	if count > 112 {
		phases = []string{"stable", "spike", "distinct", "drift", "shift", "paced", "return", "revision"}
	}
	if confirmation {
		phases = []string{"crossfade", "alternating", "paced", "revision"}
	}
	for _, phase := range phases {
		if phase == "revision" || phase == "return" && round == 1 && count == 112 {
			// A fresh manifest for the old name must miss stale body entries.
			mustOK(t, func() error {
				resp := doSignedRequest(t, client, server.URL, signer, "PUT", "/b/"+last[1].key, last[3].raw, nil)
				defer resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					return fmt.Errorf("revision PUT status %d", resp.StatusCode)
				}
				return nil
			}())
			last[1].raw = last[3].raw
		}
		traceRound := round
		if count > 112 {
			traceRound = 0
		}
		df4SignedPhase(t, l, server, signer, client, mode, phase, df4Requests(phase, last, traceRound, count, count > 112), clients, round)
		row := map[string]any{"mode": mode, "clients": clients, "round": round, "phase": phase, "initial_eviction": pages, "cache_budget": budget}
		if overlay != nil {
			row["cache"], row["flights"] = overlay.counts()
		} else {
			row["flights"] = counters()
		}
		df0Log(t, "DF4ADMISSION", row)
	}
	for _, o := range last {
		if got := gf2SignedReader(t, l)(o.key, 0, 0); !bytes.Equal(got, o.raw) {
			t.Fatal("post-shift exact read differs")
		}
	}
	l.verifyOK("DF4 after mixed service")
}

func df4LibeventSeed(t *testing.T, fixtures string) (*authLab, []df0Object) {
	t.Helper()
	objs := df2Inputs(t, "libevent", fixtures, "libevent-2.1.9-beta.tar.gz", "libevent-2.1.10-stable.tar.gz", "libevent-2.1.11-stable.tar.gz", "libevent-2.1.12-stable.tar.gz")
	return df4Palette(t, "libevent", objs), objs
}

func df4Palette(t *testing.T, family string, objs []df0Object) *authLab {
	t.Helper()
	seed := newAuthLab(t)
	seed.s.writeBinaryManifests = true
	for _, o := range objs {
		seed.put(o.key, o.raw)
	}
	mustOK(t, seed.s.ensureFeature(agFeature))
	df3Optimize(t, seed, family, "joint-read", "df4-palette", df3Policy("joint-read"))
	seed.close()
	return seed
}

func TestDF4ShiftPanel(t *testing.T) {
	fixtures := os.Getenv("ZEROS3_DF4_DEVELOPMENT")
	if fixtures == "" {
		t.Skip("requires the pinned DF3 libevent development releases")
	}
	count := 112
	if override := os.Getenv("ZEROS3_DF4_REQUESTS"); override != "" {
		var err error
		count, err = strconv.Atoi(override)
		if err != nil || count < 112 || count > 4096 || count%8 != 0 {
			t.Fatal("DF4 request count must be a multiple of eight in [112, 4096]")
		}
	}
	seed, objs := df4LibeventSeed(t, fixtures)
	for _, clients := range []int{1, 2, 8, 32} {
		t.Run(fmt.Sprint(clients), func(t *testing.T) {
			for round := range 2 {
				t.Run(fmt.Sprintf("round-%d", round), func(t *testing.T) {
					modes := []string{"baseline", "merge", "lru", "two-hit", "rent"}
					if count > 112 {
						modes = append(modes, "lru-unmerged", "fixed-hot", "lru-ranges", "native-ranges")
					}
					if round == 1 {
						slices.Reverse(modes)
					}
					for _, mode := range modes {
						t.Run(mode, func(t *testing.T) { df4Trial(t, seed, objs, mode, clients, round, count, 1<<20, false) })
					}
				})
			}
		})
	}
}
