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
	"syscall"
	"testing"
	"time"
)

type ma4870Repeat struct {
	block     []byte
	remaining int64
	at        int
}

func (r *ma4870Repeat) Read(p []byte) (int, error) {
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

var ma4870Hold []byte

func ma4870CPU(t *testing.T) int64 {
	t.Helper()
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4876ActiveCompactDescribe(t *testing.T) {
	old := compactLiveDescribeMA4870.Load()
	defer func() { compactLiveDescribeMA4870.Store(old); ma4870Hold = nil }()
	srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
	defer cleanup()
	s := srv.store
	tls := httptest.NewUnstartedServer(srv)
	tls.EnableHTTP2 = true
	tls.StartTLS()
	defer tls.Close()
	cfg.Endpoint = tls.URL
	cfg.HTTPClient = tls.Client()
	block := genRandomBytes(1995, 256<<10)
	for _, size := range []int64{2 << 20, 512 << 20} {
		t.Run(fmt.Sprintf("bytes=%d", size), func(t *testing.T) {
			key := fmt.Sprintf("repeated/%d", size)
			func() {
				defer s.beginOp()()
				r := &ma4870Repeat{block: block, remaining: size}
				ing, err := s.ingestStream(r, true, ingestOptions{size: size, overlapFlush: true})
				mustOK(t, err)
				_, err = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
				mustOK(t, err)
			}()
			path := zeros3SyncObjectPath + "?" + (url.Values{"bucket": {"b"}, "key": {key}}).Encode()
			compactLiveDescribeMA4870.Store(false)
			resp, bd, err := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
			mustOK(t, err)
			if resp.StatusCode != 200 || resp.ProtoMajor != 2 {
				t.Fatalf("baseline status or proto: %v", resp)
			}
			var desc syncObjectDescriptor
			mustOK(t, json.Unmarshal(bd, &desc))
			if desc.Size != size {
				t.Fatalf("description size %d expected %d", desc.Size, size)
			}
			expect := sha256.Sum256(bd)
			n := len(bd)
			wide := size > 2<<20
			stockLength := resp.ContentLength
			if wide {
				if len(desc.Chunks) < 1024 || n < 128<<10 || stockLength != int64(n) {
					t.Fatalf("bad wide fixture refs=%d body=%d declared=%d", len(desc.Chunks), n, stockLength)
				}
			} else if n >= 8192 {
				t.Fatalf("bad small fixture body=%d", n)
			}
			t.Logf("MA4876 fixture bytes=%d refs=%d response=%d", size, len(desc.Chunks), n)
			if wide {
				var baseline []byte
				for _, on := range []bool{false, true} {
					compactLiveDescribeMA4870.Store(on)
					before := compactWritesMA4876.Load()
					q, b, e := cfg.signAndDo(t.Context(), http.MethodGet, path+"&closure=1", nil, nil)
					if compactWritesMA4876.Load() != before {
						t.Fatal("closure entered compact path")
					}
					mustOK(t, e)
					if q.StatusCode != http.StatusOK || q.ProtoMajor != 2 {
						t.Fatal("closure control failed")
					}
					if !on {
						baseline = b
					} else if sha256.Sum256(b) != sha256.Sum256(baseline) {
						t.Fatal("closure output changed")
					}
				}
			}

			bd = nil
			for r := range 5 {
				for j := range 3 {
					arm := (r + j) % 3
					compactLiveDescribeMA4870.Store(arm == 1)
					ma4870Hold = nil
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu, start := ma4870CPU(t), time.Now()
					before := compactWritesMA4876.Load()
					resp, raw, err := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
					step := compactWritesMA4876.Load() - before
					wantStep := int64(0)
					if wide && arm == 1 {
						wantStep = 1
					}
					if step != wantStep {
						t.Fatalf("compact branch usage got=%d want=%d", step, wantStep)
					}

					ns := time.Since(start).Nanoseconds()
					cpu = ma4870CPU(t) - cpu
					if err != nil || resp.StatusCode != 200 || resp.ProtoMajor != 2 {
						t.Fatalf("describe failed %v %v", resp, err)
					}
					ma4870Hold = raw
					runtime.ReadMemStats(&b)
					wantLen := stockLength
					if wide {
						wantLen = int64(n)
					}
					if len(raw) != n || sha256.Sum256(raw) != expect || resp.ContentLength != wantLen {
						t.Fatal("changed routed reply")
					}
					t.Logf("MA4876 case=%d round=%d arm=%d n=%d alloc=%d cpu_ns=%d ns=%d", size, r, arm, n, b.TotalAlloc-a.TotalAlloc, cpu, ns)
				}
			}
		})
	}
}
