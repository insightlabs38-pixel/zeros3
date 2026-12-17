package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
)

type ma4892Repeat struct {
	block     []byte
	remaining int64
	at        int
}

func (r *ma4892Repeat) Read(p []byte) (int, error) {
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

func ma4892CPU(t *testing.T) int64 {
	t.Helper()
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4892CompactNativeCapture(t *testing.T) {
	old := compactNativeCaptureMA4892.Load()
	defer compactNativeCaptureMA4892.Store(old)
	srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
	defer cleanup()
	sh := httptest.NewUnstartedServer(srv)
	sh.EnableHTTP2 = true
	sh.StartTLS()
	defer sh.Close()
	cfg.Endpoint, cfg.HTTPClient = sh.URL, sh.Client()
	s := srv.store
	live := []nativeBatchObject{}
	for i, n := range []int64{2 << 20, 176 << 20, 256 << 20, 384 << 20} {
		key := fmt.Sprintf("dir-%%-<&/%d", i)
		func() {
			defer s.beginOp()()
			b := genRandomBytes(12032+int64(i), 192<<10)
			p, e := s.ingestStream(&ma4892Repeat{block: b, remaining: n}, true, ingestOptions{size: n, overlapFlush: true})
			mustOK(t, e)
			_, e = s.commitIngested("b", key, p, "application/octet-stream", map[string]string{"escaped": fmt.Sprintf("q%d <&\u2028\t\n", i)}, putCondition{})
			mustOK(t, e)
		}()
		live = append(live, nativeBatchObject{Bucket: "b", Key: key})
	}
	func() {
		defer s.beginOp()()
		p, e := s.ingestStream(bytes.NewReader([]byte("retired")), true, ingestOptions{size: 7})
		mustOK(t, e)
		_, e = s.commitIngested("b", live[1].Key, p, "application/octet-stream", nil, putCondition{})
		mustOK(t, e)
	}()
	rows, _, e := s.ListVersions("b", live[1].Key)
	mustOK(t, e)
	if len(rows) != 1 {
		t.Fatal("retain fixture")
	}
	prior := live[1]
	prior.RetainedVersion = rows[0].versionID
	absent := nativeBatchObject{Bucket: "b", Key: "not-here"}
	for workload, asks := range [][]nativeBatchObject{{live[0], live[1], absent}, {live[0], live[2], prior, absent, live[3]}} {
		t.Run(fmt.Sprintf("work-%d", workload), func(t *testing.T) {
			req, e := json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version: nativeBatchVersion, Items: asks})
			mustOK(t, e)
			compactNativeCaptureMA4892.Store(0)
			rr, reference, e := cfg.signAndDo(t.Context(), http.MethodPost, nativeBatchDescribe, req, nil)
			mustOK(t, e)
			if rr.StatusCode != 200 || rr.ProtoMajor != 2 || workload == 1 && rr.ContentLength != int64(len(reference)) || (len(reference) > 128<<10) != (workload == 1) {
				t.Fatal("bad width control")
			}
			var form nativeBatchEnvelope[nativeBatchItem]
			mustOK(t, json.Unmarshal(reference, &form))
			if len(form.Items) != len(asks) {
				t.Fatal("lost items")
			}
			eligible := int64(0)
			for j, item := range form.Items {
				if asks[j] == absent {
					if item.Status != 404 {
						t.Fatal("missing item not reported")
					}
					continue
				}
				var d syncObjectDescriptor
				mustOK(t, json.Unmarshal(item.Body, &d))
				if item.Status != 200 || d.Key != asks[j].Key || d.RetainedVersion != asks[j].RetainedVersion {
					t.Fatal("wrong bound object or version")
				}
				if d.RetainedVersion == "" && len(d.Chunks) >= minCompactSyncDescribeChunks {
					eligible++
				}

			}
			n := len(reference)
			wantLength := rr.ContentLength
			expect := sha256.Sum256(reference)
			compactNativeCaptureMA4892.Store(2)
			before := emittedNativeCompactMA4892.Load()
			stream, e := cfg.signAndDoStream(t.Context(), http.MethodPost, nativeBatchDescribe, req, nil)
			mustOK(t, e)
			var prefix [255]byte
			_, e = io.ReadFull(stream.Body, prefix[:])
			_ = stream.Body.Close()
			mustOK(t, e)
			if stream.StatusCode != 200 || stream.ContentLength != wantLength || !bytes.Equal(prefix[:], reference[:len(prefix)]) || emittedNativeCompactMA4892.Load()-before != eligible {
				t.Fatal("wrong guarded early close")
			}
			for _, clients := range []int{1, 4} {
				for round := range 3 {
					for j := range 4 {
						arm := (round + j) % 4
						mode := int32(0)
						if arm == 1 {
							mode = 1
						} else if arm == 2 {
							mode = 2
						}
						compactNativeCaptureMA4892.Store(mode)
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						before = emittedNativeCompactMA4892.Load()
						adoptedBefore := presizedNativeDescribeMA4892.Load()
						start, cpu := time.Now(), ma4892CPU(t)
						var wg sync.WaitGroup
						raw := make([][]byte, clients)
						failed := make([]error, clients)
						for i := range clients {
							wg.Add(1)
							go func(i int) {
								defer wg.Done()
								r, bd, e := cfg.signAndDo(t.Context(), http.MethodPost, nativeBatchDescribe, req, nil)
								if e == nil && (r.StatusCode != 200 || r.ProtoMajor != 2 || r.ContentLength != wantLength || len(bd) != n) {
									e = fmt.Errorf("reply status=%d proto=%d declared=%d actual=%d", r.StatusCode, r.ProtoMajor, r.ContentLength, len(bd))
								}
								raw[i], failed[i] = bd, e
							}(i)
						}
						wg.Wait()
						ns := time.Since(start).Nanoseconds()
						cpu = ma4892CPU(t) - cpu
						runtime.ReadMemStats(&b)
						wants := int64(0)
						if arm == 1 || arm == 2 {
							wants = int64(clients) * eligible
						}
						if emittedNativeCompactMA4892.Load()-before != wants {
							t.Fatal("unexpected stream admission")
						}
						adopted := int64(0)
						if arm == 2 {
							adopted = int64(clients) * eligible
						}
						if presizedNativeDescribeMA4892.Load()-adoptedBefore != adopted {
							t.Fatal("unexpected capture sizing")
						}

						for i, e := range failed {
							mustOK(t, e)
							if sha256.Sum256(raw[i]) != expect {
								t.Fatal("signed batch bytes changed")
							}
						}
						t.Logf("MA4884 work=%d clients=%d r=%d arm=%d bytes=%d alloc=%d cpu_ns=%d ns=%d", workload, clients, round, arm, n, b.TotalAlloc-a.TotalAlloc, cpu, ns)
					}
				}
			}
		})
	}
	current := live[3]
	reqFor := func(items []nativeBatchObject) []byte {
		b, e := json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version: nativeBatchVersion, Items: items})
		mustOK(t, e)
		return b
	}
	compactNativeCaptureMA4892.Store(0)
	status, raw, e := cfg.signAndDo(t.Context(), http.MethodPost, nativeBatchDescribe, reqFor([]nativeBatchObject{current}), nil)
	mustOK(t, e)
	if status.StatusCode != 200 {
		t.Fatal("budget setup")
	}
	var one nativeBatchEnvelope[nativeBatchItem]
	mustOK(t, json.Unmarshal(raw, &one))
	width := (maxNativeBatchBytes - 1024) / (len(one.Items[0].Body) + 64)
	asks := make([]nativeBatchObject, width+1)
	for i := range asks {
		asks[i] = current
	}
	accept, refuse := reqFor(asks[:width]), reqFor(asks)
	var expected []byte
	for arm := range 3 {
		compactNativeCaptureMA4892.Store(int32(arm))
		response, raw, e := cfg.signAndDo(t.Context(), http.MethodPost, nativeBatchDescribe, refuse, nil)
		mustOK(t, e)
		if arm == 0 {
			expected = raw
		}
		if response.StatusCode != 413 || !bytes.Equal(raw, expected) {
			t.Fatal("batch budget refusal changed")
		}
		response, e = cfg.signAndDoStream(t.Context(), http.MethodPost, nativeBatchDescribe, accept, nil)
		mustOK(t, e)
		var prefix [192]byte
		_, e = io.ReadFull(response.Body, prefix[:])
		_ = response.Body.Close()
		mustOK(t, e)
		if response.StatusCode != 200 || !bytes.HasPrefix(prefix[:], []byte(`{"version":3,"items":[{"status":200,"body":`)) {
			t.Fatal("admitted budget response changed")
		}
	}

}
