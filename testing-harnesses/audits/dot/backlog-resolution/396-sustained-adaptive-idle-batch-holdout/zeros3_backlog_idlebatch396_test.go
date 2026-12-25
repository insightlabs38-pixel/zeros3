package main

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

type ib394Sink struct {
	plain bytes.Buffer
	units [][]byte
}

func (s *ib394Sink) Plain(p []byte) error { _, e := s.plain.Write(p); return e }
func (s *ib394Sink) Unit(i int, p []byte) error {
	if i != len(s.units) {
		return fmt.Errorf("unit order")
	}
	s.units = append(s.units, bytes.Clone(p))
	return nil
}
func ib394Put(t *testing.T, s *Store, p []byte) {
	t.Helper()
	done := s.beginOp()
	defer done()
	ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p))})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.commitIngested("b", "foreground", ing, "application/octet-stream", nil, putCondition{}); e != nil {
		t.Fatal(e)
	}
}
func ib394Stats(v []time.Duration) (time.Duration, time.Duration, time.Duration) {
	if len(v) == 0 {
		return 0, 0, 0
	}
	slices.Sort(v)
	return v[len(v)/2], v[min(len(v)-1, len(v)*95/100)], v[min(len(v)-1, len(v)*99/100)]
}
func TestBacklogIdleBatch396Sustained(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, family := range []string{"Go", "CLDR", "ELF"} {
		var path string
		if family == "Go" {
			path = filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt")
		} else if family == "CLDR" {
			path = filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat")
		} else {
			path = filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3")
		}
		data, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		data = data[:min(len(data), 6<<20)]
		var z bytes.Buffer
		zw, e := flate.NewWriter(&z, 9)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = zw.Write(data); e != nil {
			t.Fatal(e)
		}
		if e = zw.Close(); e != nil {
			t.Fatal(e)
		}
		sink := &ib394Sink{}
		st, rest, e := repIREncodeStream(bytes.NewReader(z.Bytes()), repIRStreamConfig{Target: 16 << 10, Profile: 0, Workers: 2, RestartHeaders: true}, sink)
		if e != nil || len(rest) != 0 || !bytes.Equal(data, sink.plain.Bytes()) {
			t.Fatal("native encode", e, len(rest))
		}
		ix, e := st.Index()
		if e != nil {
			t.Fatal(e)
		}
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		s.backgroundYield = "adaptive"
		ib394Put(t, s, data)
		creds := Credentials{"owned-fixture", "local-test-only-key"}
		srv := httptest.NewServer(NewServer(s, creds, "us-east-1"))
		cfg := syncClientConfig{Endpoint: srv.URL, Creds: creds, Region: "us-east-1"}
		for _, load := range []bool{true} {
			for rep := 0; rep < 3; rep++ {
				for j := 0; j < 2; j++ {
					candidate := (j+rep)%2 == 1
					ctx, cancel := context.WithCancel(context.Background())
					var fg [2][]time.Duration
					var wg sync.WaitGroup
					var fgerr [2]error
					start := make(chan struct{})
					stop := make(chan struct{})
					if load {
						for lane := range 2 {
							wg.Add(1)
							go func() {
								defer wg.Done()
								<-start
								span := []int{4096, 256 << 10}[lane]
								cadence := []time.Duration{3 * time.Millisecond, 17 * time.Millisecond}[lane]
								for i := 0; ; i++ {
									select {
									case <-stop:
										return
									default:
									}
									at := time.Now()
									off := (i*7919 + lane*12239) % (len(data) - span)
									resp, p, e := cfg.signAndDo(ctx, "GET", "/b/foreground", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+span-1)})
									fg[lane] = append(fg[lane], time.Since(at))
									if e != nil || resp == nil || resp.StatusCode != 206 || !bytes.Equal(p, data[off:off+span]) {
										fgerr[lane] = fmt.Errorf("ordinary native range: %v", e)
										return
									}
									delay := cadence - time.Since(at)
									if delay > 0 {
										timer := time.NewTimer(delay)
										select {
										case <-stop:
											timer.Stop()
											return
										case <-timer.C:
										}
									}
								}
							}()
						}
					}
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					at := time.Now()
					close(start)
					opt := repIRStreamDecodeOptions{Workers: 2, UnitBits: ix.UnitBits, ForegroundBusy: func() bool { return s.fg.n.Load() > 0 }, Checkpoint: func() error { return s.yieldBackground(ctx) }}
					var out bytes.Buffer
					replay := repIRReconstructStream
					if candidate {
						replay = ib394Replay
					}
					const repeats = 8
					for range repeats {
						out.Reset()
						e = replay(&out, st.Skeleton, func(i int) ([]byte, error) { return sink.units[i], nil }, bytes.NewReader(sink.plain.Bytes()), opt)
						if e != nil || !bytes.Equal(out.Bytes(), z.Bytes()) {
							t.Fatal("native bit exact", e, out.Len())
						}
					}
					wall := time.Since(at)
					close(stop)
					wg.Wait()
					cancel()

					if fgerr[0] != nil || fgerr[1] != nil {
						t.Fatal(fgerr)
					}
					runtime.ReadMemStats(&m1)
					a, b, c := ib394Stats(fg[0])
					d, f, g := ib394Stats(fg[1])
					t.Logf("family=%s plain_sha=%x units=%d mixed_load=%t rep=%d idle_pair=%t whole_per_replay=%v total=%v allocated=%d small_n=%d small_p50=%v small_p95=%v small_p99=%v medium_n=%d medium_p50=%v medium_p95=%v medium_p99=%v", family, sha256.Sum256(data), st.Units, load, rep, candidate, wall/repeats, wall, m1.TotalAlloc-m0.TotalAlloc, len(fg[0]), a, b, c, len(fg[1]), d, f, g)
				}
			}
		}
		srv.Close()
		s.Close()
	}
}
