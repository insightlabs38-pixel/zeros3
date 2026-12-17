package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type ma4882Repeat struct {
	block     []byte
	remaining int64
	at        int
}

func (r *ma4882Repeat) Read(p []byte) (int, error) {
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

func ma4882CPU(t *testing.T) int64 {
	t.Helper()
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4882NativeBatchCaptureAndEmit(t *testing.T) {
	old := nativeBatchTrialMA4882.Load()
	defer nativeBatchTrialMA4882.Store(old)
	srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
	defer cleanup()
	tls := httptest.NewUnstartedServer(srv)
	tls.EnableHTTP2 = true
	tls.StartTLS()
	defer tls.Close()
	cfg.Endpoint, cfg.HTTPClient = tls.URL, tls.Client()
	s := srv.store
	block := genRandomBytes(10691, 128<<10)
	for i, n := range []int64{2 << 20, 192 << 20, 448 << 20} {
		if i > 0 {
			block = genRandomBytes(int64(10691+7*i), 128<<10)
		}
		func() {
			defer s.beginOp()()
			in, e := s.ingestStream(&ma4882Repeat{block: block, remaining: n}, true, ingestOptions{size: n, overlapFlush: true})
			mustOK(t, e)
			_, e = s.commitIngested("b", fmt.Sprint(i), in, "application/octet-stream",
				map[string]string{"x": "é<&\t\n", "a": "first\u2028last"}, putCondition{})
			mustOK(t, e)
		}()
	}
	ask := func(keys []string) []byte {
		objects := make([]nativeBatchObject, len(keys))
		for i, k := range keys {
			objects[i] = nativeBatchObject{Bucket: "b", Key: k}
		}
		b, e := json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version: nativeBatchVersion, Items: objects})
		mustOK(t, e)
		return b
	}
	get := func(req []byte) (*http.Response, []byte) {
		r, b, e := cfg.signAndDo(t.Context(), http.MethodPost, nativeBatchDescribe, req, nil)
		mustOK(t, e)
		if r.ProtoMajor != 2 {
			t.Fatal("expected HTTP/2")
		}
		return r, b
	}
	for j, keys := range [][]string{{"0", "missing", "0", "missing2"}, {"2", "missing", "1", "2", "1", "0", "0", "missing2", "1"}} {
		t.Run(fmt.Sprintf("work%d", j), func(t *testing.T) {
			req := ask(keys)
			nativeBatchTrialMA4882.Store(0)
			r, want := get(req)
			if r.StatusCode != 200 || r.ContentLength != int64(len(want)) {
				t.Fatal("bad stock response")
			}
			var env nativeBatchEnvelope[nativeBatchItem]
			mustOK(t, json.Unmarshal(want, &env))
			if len(env.Items) != len(keys) {
				t.Fatal("wrong item count")
			}
			for i, it := range env.Items {
				if keys[i] == "missing" || keys[i] == "missing2" {
					if it.Status != 404 {
						t.Fatal("expected missing status")
					}
					continue
				}
				var d syncObjectDescriptor
				mustOK(t, json.Unmarshal(it.Body, &d))
				if it.Status != 200 || d.Key != keys[i] || d.Metadata["x"] != "é<&\t\n" || d.Metadata["a"] != "first\u2028last" || keys[i] == "2" && len(d.Chunks) < 1024 {
					t.Fatal("wrong object or fixture")
				}
			}
			for round := range 3 {
				for k := range 5 {
					arm := (round + k) % 5
					nativeBatchTrialMA4882.Store(int32(arm % 4))
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu, start := ma4882CPU(t), time.Now()
					rs, raw := get(req)
					ns := time.Since(start).Nanoseconds()
					cpu = ma4882CPU(t) - cpu
					runtime.ReadMemStats(&b)
					if rs.StatusCode != 200 || rs.ContentLength != int64(len(want)) || !bytes.Equal(raw, want) {
						t.Fatalf("batch semantics changed arm %d", arm)
					}
					t.Logf("MA4882 work=%d r=%d arm=%d bytes=%d alloc=%d cpu_ns=%d ns=%d", j, round, arm, len(raw), b.TotalAlloc-a.TotalAlloc, cpu, ns)
				}
			}
		})
	}
	nativeBatchTrialMA4882.Store(0)
	r, one := get(ask([]string{"2"}))
	if r.StatusCode != 200 {
		t.Fatal("invalid budget fixture")
	}
	var b nativeBatchEnvelope[nativeBatchItem]
	mustOK(t, json.Unmarshal(one, &b))
	// Match the existing conservative window budget, not the HTTP limit.
	width := (maxNativeBatchBytes - 1024) / (len(b.Items[0].Body) + 64)
	if width < 4 {
		t.Fatal("invalid budget boundary")
	}
	keys := make([]string, width+1)
	for i := range keys {
		keys[i] = "2"
	}
	accept, refuse := ask(keys[:width]), ask(keys)
	_, want := get(refuse)
	for a := range 4 {
		nativeBatchTrialMA4882.Store(int32(a))
		x, errBytes := get(refuse)
		if x.StatusCode != 413 || !bytes.Equal(errBytes, want) {
			t.Fatal("batch budget changed")
		}
		if a == 0 || a == 3 {
			rs, e := cfg.signAndDoStream(t.Context(), http.MethodPost, nativeBatchDescribe, accept, nil)
			mustOK(t, e)
			var prefix [256]byte
			_, e = io.ReadFull(rs.Body, prefix[:])
			_ = rs.Body.Close()
			mustOK(t, e)
			if rs.StatusCode != 200 || !bytes.HasPrefix(prefix[:], []byte(`{"version":3,"items":[{"status":200,"body":`)) {
				t.Fatal("legal near-limit batch rejected")
			}
		}
	}
}
