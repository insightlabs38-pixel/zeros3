//go:build linux

package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"os"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type df10Query struct {
	object int
	kind   string
	off, n int
}

func df10ClassTrace(objects []df0Object, class string, repeats int, distinct bool) []df10Query {
	out := make([]df10Query, repeats)
	for i := range out {
		obj := len(objects) - 1
		if distinct {
			obj = i % len(objects)
		}
		size := len(objects[obj].raw)
		n := size
		if class == "range4" {
			n = min(size, 4096)
		}
		if class == "range64" {
			n = min(size, 65536)
		}
		out[i] = df10Query{object: obj, kind: class, n: n, off: (size - n) * (i + 1) / (repeats + 1)}
	}
	return out
}

func df10RSS() int64 {
	b, _ := os.ReadFile("/proc/self/statm")
	var total, rss int64
	if n, _ := fmt.Sscan(string(b), &total, &rss); n == 2 {
		return rss * int64(os.Getpagesize())
	}
	return 0
}

func df10Signed(t *testing.T, l *authLab, objects []df0Object, queries []df10Query, clients int, sources bool) map[string]any {
	t.Helper()
	server, signer := newTestServerAndSignerFor(t, l.s)
	ts := httptest.NewServer(server)
	var traceMu sync.Mutex
	var codec repCodecTrace
	var records, stored, logical int64
	ids := make(map[[32]byte]bool)
	if sources {
		repFetchObserver = func(id [32]byte) {
			traceMu.Lock()
			ids[id] = true
			traceMu.Unlock()
		}
		repSourceObserver = func(s repReadStats, c repCodecTrace) {
			traceMu.Lock()
			defer traceMu.Unlock()
			records += s.Chunks
			stored += s.StoredBytes
			logical += s.LogicalBytes
			codec.add(c)
		}
	}
	defer func() {
		ts.Close()
		if sources {
			repSourceObserver, repFetchObserver = nil, nil
		}
	}()
	type sample struct {
		kind         string
		first, whole int64
		err          error
	}
	results := make(chan sample, len(queries))
	done, peak := make(chan struct{}), make(chan uint64, 1)
	go df4HeapPeak(done, peak)
	var memoryBefore, memoryAfter runtime.MemStats
	runtime.ReadMemStats(&memoryBefore)
	startIO := satCounterFile("/proc/self/io")
	rssStart := df10RSS()
	var ruBefore, ruAfter syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &ruBefore)
	start, cpu := time.Now(), fb13CPU()
	var wg sync.WaitGroup
	for i := range clients {
		wg.Go(func() {
			for j := i; j < len(queries); j += clients {
				q := queries[j]
				obj := objects[q.object]
				started := time.Now()
				req := mustSignedRequest(t, signer, http.MethodGet, ts.URL+"/b/"+obj.key, nil)
				status := http.StatusOK
				if q.kind != "whole" {
					req.Header.Set("Range", "bytes="+strconv.Itoa(q.off)+"-"+strconv.Itoa(q.off+q.n-1))
					if q.n != len(obj.raw) {
						status = http.StatusPartialContent
					}
				}
				var first atomic.Int64
				req = req.WithContext(httptrace.WithClientTrace(req.Context(), &httptrace.ClientTrace{GotFirstResponseByte: func() { first.Store(time.Since(started).Nanoseconds()) }}))
				resp, err := ts.Client().Do(req)
				if err == nil {
					var got []byte
					got, err = io.ReadAll(resp.Body)
					resp.Body.Close()
					if err == nil && (resp.StatusCode != status || !bytes.Equal(got, obj.raw[q.off:q.off+q.n])) {
						err = fmt.Errorf("%s %s at %d+%d: status %d length %d", obj.key, q.kind, q.off, q.n, resp.StatusCode, len(got))
					}
				}
				results <- sample{q.kind, first.Load(), time.Since(started).Nanoseconds(), err}
			}
		})
	}
	wg.Wait()
	cpuUsed, wall := fb13CPU()-cpu, time.Since(start)
	runtime.ReadMemStats(&memoryAfter)
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &ruAfter)
	// HTTP EOF can precede per-handler Source.close. Drain before
	// reading the fetch counters, outside the response timing.
	ts.Close()
	close(results)
	close(done)
	heapPeak := <-peak
	first, complete := make(map[string][]int64), make(map[string][]int64)
	for s := range results {
		mustOK(t, s.err)
		if s.first <= 0 {
			t.Fatal("missing first-response-byte observation")
		}
		first[s.kind] = append(first[s.kind], s.first)
		complete[s.kind] = append(complete[s.kind], s.whole)
	}
	requested := 0
	for _, q := range queries {
		requested += q.n
	}
	return map[string]any{"clients": clients, "requests": len(queries), "requested": requested, "process_cpu_ns": cpuUsed.Nanoseconds(),
		"wall_ns": wall.Nanoseconds(), "requests_per_second": float64(len(queries)) / wall.Seconds(), "first_ns": first, "complete_ns": complete,
		"heap_before": memoryBefore.HeapAlloc, "heap_peak": heapPeak, "total_allocated": memoryAfter.TotalAlloc - memoryBefore.TotalAlloc,
		"gc_cycles": memoryAfter.NumGC - memoryBefore.NumGC, "rss_before": rssStart, "rss_after": df10RSS(), "maxrss_kib": ruAfter.Maxrss,
		"maxrss_kib_before": ruBefore.Maxrss, "io": satDiff(startIO, satCounterFile("/proc/self/io")),
		"record_reads": records, "unique_records": len(ids), "stored_bytes": stored, "logical_bytes": logical, "codec": codec}
}

func df10Schedule(t *testing.T, mode string) {
	t.Helper()
	t.Setenv("ZEROS3_ARCHIVE_BUCKET_REPLAY", map[string]string{"optimized": "1", "optimized-sequential": "1"}[mode])
	t.Setenv("ZEROS3_GZIP_SEQUENTIAL", map[string]string{"legacy-sequential": "1", "optimized-sequential": "1"}[mode])
}

func TestDF10ArchiveSparseGeometry(t *testing.T) {
	df10RequireFixtures(t)
	for _, family := range []string{"lua", "curl", "libiconv"} {
		t.Run(family, func(t *testing.T) {
			objects := df10Inputs(t, family)
			l := df10Seed(t, family, "archive", objects)
			for round := range 2 {
				modes := []string{"legacy", "optimized", "legacy-sequential", "optimized-sequential"}
				if round == 1 {
					slices.Reverse(modes)
				}
				for _, mode := range modes {
					df10Schedule(t, mode)
					for _, class := range []string{"range4", "range64", "whole"} {
						if (mode == "legacy-sequential" || mode == "optimized-sequential") && class != "whole" {
							continue
						}
						n := 12
						if class == "whole" {
							n = 2
						}
						queries := df10ClassTrace(objects, class, n, false)
						if round == 1 {
							slices.Reverse(queries)
						}
						runtime.GC()
						row := df10Signed(t, l, objects, queries, 1, true)
						row["family"], row["mode"], row["round"], row["class"] = family, mode, round, class
						df0Log(t, "DF10_SCHEDULE", row)
					}
				}
			}
		})
	}
}
