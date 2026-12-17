package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
)

type ma4878Repeat struct {
	block     []byte
	remaining int64
	at        int
}

func (r *ma4878Repeat) Read(p []byte) (int, error) {
	if r.remaining == 0 {
		return 0, io.EOF
	}
	n := int(min(int64(len(p)), r.remaining))
	for done := 0; done < n; {
		copied := copy(p[done:n], r.block[r.at:])
		done += copied
		r.at = (r.at + copied) % len(r.block)
	}
	r.remaining -= int64(n)
	return n, nil
}

func ma4878CPU(t *testing.T) int64 {
	t.Helper()
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4878CompactDescribeContention(t *testing.T) {
	old := compactLiveDescribeMA4870.Load()
	defer compactLiveDescribeMA4870.Store(old)
	srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
	defer cleanup()
	s := srv.store
	tls := httptest.NewUnstartedServer(srv)
	tls.EnableHTTP2 = true
	tls.StartTLS()
	defer tls.Close()
	cfg.Endpoint = tls.URL
	cfg.HTTPClient = tls.Client()
	block := genRandomBytes(3109, 128<<10)
	for _, size := range []int64{192 << 20, 768 << 20} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			key := fmt.Sprintf("escaped/%%/%d", size)
			func() {
				defer s.beginOp()()
				r := &ma4878Repeat{block: block, remaining: size}
				p, err := s.ingestStream(r, true, ingestOptions{size: size, overlapFlush: true})
				mustOK(t, err)
				_, err = s.commitIngested("b", key, p, "text/plain; charset=utf-8", map[string]string{"quoted": "é<&-\t-\n"}, putCondition{})
				mustOK(t, err)
			}()
			path := zeros3SyncObjectPath + "?" + (url.Values{"bucket": {"b"}, "key": {key}}).Encode()
			compactLiveDescribeMA4870.Store(false)
			r, data, err := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
			mustOK(t, err)
			if r.StatusCode != 200 || r.ProtoMajor != 2 || r.ContentLength != int64(len(data)) {
				t.Fatal("invalid sized reference")
			}
			var d syncObjectDescriptor
			mustOK(t, json.Unmarshal(data, &d))
			if d.Size != size || len(d.Chunks) < 1024 || d.Metadata["quoted"] != "é<&-\t-\n" {
				t.Fatal("reference did not exercise intended metadata/chunks")
			}
			want := sha256.Sum256(data)
			n := len(data)
			t.Logf("MA4878 size=%d refs=%d bytes=%d", size, len(d.Chunks), n)
			compactLiveDescribeMA4870.Store(true)
			before := compactWritesMA4876.Load()
			short, e := cfg.signAndDoStream(t.Context(), http.MethodGet, path, nil, nil)
			mustOK(t, e)
			if short.StatusCode != 200 || short.ContentLength != int64(n) {
				t.Fatal("valid stream expected")
			}
			var first [333]byte
			_, e = io.ReadFull(short.Body, first[:])
			_ = short.Body.Close()
			mustOK(t, e)
			if compactWritesMA4876.Load() != before+1 {
				t.Fatal("early-close did not exercise compact writer")
			}
			for _, parallel := range []int{1, 4} {
				for round := range 3 {
					for j := range 3 {
						arm := (round + j) % 3
						compactLiveDescribeMA4870.Store(arm == 1)
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						startCount := compactWritesMA4876.Load()
						cpu, start := ma4878CPU(t), time.Now()
						var wg sync.WaitGroup
						results := make([][]byte, parallel)
						failed := make([]error, parallel)
						for i := range parallel {
							wg.Add(1)
							go func(i int) {
								defer wg.Done()
								response, raw, err := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
								if err != nil {
									failed[i] = err
									return
								}
								if response.StatusCode != 200 || response.ProtoMajor != 2 || response.ContentLength != int64(n) || len(raw) != n {
									failed[i] = fmt.Errorf("wrong routed reply status=%d version=%s declared=%d len=%d", response.StatusCode, response.Proto, response.ContentLength, len(raw))
									return
								}
								results[i] = raw
							}(i)
						}
						wg.Wait()
						ns := time.Since(start).Nanoseconds()
						cpu = ma4878CPU(t) - cpu
						runtime.ReadMemStats(&b)
						wantCount := int64(0)
						if arm == 1 {
							wantCount = int64(parallel)
						}
						if got := compactWritesMA4876.Load() - startCount; got != wantCount {
							t.Fatalf("wrong branch count: %d vs %d", got, wantCount)
						}
						for i, e := range failed {
							mustOK(t, e)
							if sha256.Sum256(results[i]) != want {
								t.Fatal("changed signed reply")
							}
						}
						t.Logf("MA4878 size=%d clients=%d r=%d arm=%d alloc=%d cpu_ns=%d ns=%d", size, parallel, round, arm, b.TotalAlloc-a.TotalAlloc, cpu, ns)
					}
				}
			}
		})
	}
}
