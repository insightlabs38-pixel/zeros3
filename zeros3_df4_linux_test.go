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
	"os"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

type df4Request struct {
	kind, path string
	offset, n  int
	payload    []byte
}

func df4Requests(t *testing.T, phase string, objs []df0Object, round int) []df4Request {
	t.Helper()
	var requests []df4Request
	for i := range 112 {
		index := 1
		switch phase {
		case "shift":
			index = 2
		case "distinct":
			index = i % len(objs)
		case "return":
			index = 1
		}
		o := objs[index]
		q := df4Request{kind: "whole", path: "/b/" + o.key, payload: o.raw}
		switch i % 8 {
		case 0:
			q.kind, q.offset, q.n = "range4", (i*7621+round*19013)%(len(o.raw)-4096), 4096
			q.payload = o.raw[q.offset : q.offset+q.n]
		case 1:
			q.kind, q.offset, q.n = "range64", (i*7619+round*18197)%(len(o.raw)-(64<<10)), 64<<10
			q.payload = o.raw[q.offset : q.offset+q.n]
		case 2:
			q.kind = "head"
		case 3:
			q.kind, q.path, q.payload = "put", fmt.Sprintf("/b/writes/%s-%d-%03d", phase, round, i), []byte(fmt.Sprintf("df4-%d", i))
		}
		requests = append(requests, q)
	}
	return requests
}

func df4SignedPhase(t *testing.T, l *authLab, server *httptest.Server, signer testSigner, client *http.Client,
	mode, phase string, requests []df4Request, clients int, round int) {
	t.Helper()
	type sample struct {
		kind string
		ns   int64
		good bool
	}
	results := make(chan sample, len(requests))
	start := make(chan struct{})
	var wg sync.WaitGroup
	maintDone := make(chan map[string]any, 1)
	maintain := phase == "distinct"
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
				resp := doSignedRequest(t, client, server.URL, signer, method, q.path, requestBody, headers)
				got, err := io.ReadAll(resp.Body)
				_ = resp.Body.Close()
				ns := time.Since(started).Nanoseconds()
				exact := err == nil && resp.StatusCode == status
				if exact && method == "GET" {
					exact = sha256.Sum256(got) == sha256.Sum256(q.payload)
				}
				if exact && method == "HEAD" {
					exact = resp.ContentLength == int64(len(q.payload))
				}
				results <- sample{q.kind, ns, exact}
			}
		}(c)
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	ioStart := satCounterFile("/proc/self/io")
	t0, cpu := time.Now(), fb13CPU()
	close(start)
	wg.Wait()
	wall, cpuNS := time.Since(t0).Nanoseconds(), int64(fb13CPU()-cpu)
	runtime.ReadMemStats(&after)
	close(results)
	observed := map[string][]int64{}
	failures := map[string]int{}
	for r := range results {
		observed[r.kind] = append(observed[r.kind], r.ns)
		if !r.good {
			failures[r.kind]++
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
		"io": satDiff(ioStart, satCounterFile("/proc/self/io")), "requested": len(requests), "failures": failures, "samples_ns": observed, "p50_p95_p99_ns": percentiles, "maintenance": maint})
	if len(failures) != 0 {
		t.Fatalf("signed DF4 service failed exact checks: %v", failures)
	}
}

func df4Trial(t *testing.T, seed *authLab, objs []df0Object, mode string, clients int, round int) {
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
	default:
		overlay = newDF4Overlay(mode, 1<<20)
		srv.researchReplay = func(ctx context.Context, bucket, key string, man *servedManifest) (objectReader, error) {
			return overlay.serve(l.s, ctx, bucket, key, man)
		}
	}
	server := httptest.NewServer(srv)
	defer server.Close()
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = clients + 2
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 30 * time.Second}
	last := slices.Clone(objs)
	for _, phase := range []string{"stable", "shift", "distinct", "return"} {
		if phase == "return" && round == 1 {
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
		df4SignedPhase(t, l, server, signer, client, mode, phase, df4Requests(t, phase, last, round), clients, round)
		row := map[string]any{"mode": mode, "clients": clients, "round": round, "phase": phase, "initial_eviction": pages}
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

func TestDF4ShiftPanel(t *testing.T) {
	fixtures := os.Getenv("ZEROS3_DF4_DEVELOPMENT")
	if fixtures == "" {
		t.Skip("requires the pinned DF3 libevent development releases")
	}
	objs := df2Inputs(t, "libevent", fixtures, "libevent-2.1.9-beta.tar.gz", "libevent-2.1.10-stable.tar.gz", "libevent-2.1.11-stable.tar.gz", "libevent-2.1.12-stable.tar.gz")
	seed := newAuthLab(t)
	seed.s.writeBinaryManifests = true
	for _, o := range objs {
		seed.put(o.key, o.raw)
	}
	mustOK(t, seed.s.ensureFeature(agFeature))
	df3Optimize(t, seed, "libevent", "joint-read", "df4-palette", df3Policy("joint-read"))
	seed.close()
	for _, clients := range []int{1, 2, 8, 32} {
		t.Run(fmt.Sprint(clients), func(t *testing.T) {
			for round := range 2 {
				t.Run(fmt.Sprintf("round-%d", round), func(t *testing.T) {
					modes := []string{"baseline", "merge", "lru", "two-hit", "rent"}
					if round == 1 {
						slices.Reverse(modes)
					}
					for _, mode := range modes {
						t.Run(mode, func(t *testing.T) { df4Trial(t, seed, objs, mode, clients, round) })
					}
				})
			}
		})
	}
}
