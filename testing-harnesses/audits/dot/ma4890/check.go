package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma4890CPU(t *testing.T) int64 {
	t.Helper()
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}

func TestMA4890NativeFanout(t *testing.T) {
	srv, _, cfg, closeOne := newSnapshotTestServer(t, "b")
	defer closeOne()
	tls := httptest.NewUnstartedServer(srv)
	tls.EnableHTTP2 = true
	tls.StartTLS()
	defer tls.Close()
	cfg.Endpoint, cfg.HTTPClient = tls.URL, tls.Client()
	defer nativeFanoutMA4890.Store(0)
	s := srv.store
	keys := make([]string, 80)
	for i := range keys {
		key := fmt.Sprintf("fanout/%%/é<&/%03d", i)
		keys[i] = key
		data := genRandomBytes(int64(8700+i), 500+i*7)
		func() {
			defer s.beginOp()()
			ing, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data))})
			mustOK(t, e)
			_, e = s.commitIngested("b", key, ing, "text/plain", map[string]string{"escaped": strings.Repeat("é<&\u2028\n", 9), "id": key}, putCondition{})
			mustOK(t, e)
		}()
	}
	for _, n := range []int{40, 320, 768} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			req := nativeBatchEnvelope[nativeBatchObject]{Version: nativeBatchVersion, Items: make([]nativeBatchObject, n)}
			for i := range n {
				key := keys[(i*11)%len(keys)]
				if i%13 == 5 {
					key = fmt.Sprintf("does-not-exist/%d", i)
				}
				req.Items[i] = nativeBatchObject{Bucket: "b", Key: key}
			}
			body, e := json.Marshal(req)
			mustOK(t, e)
			nativeFanoutMA4890.Store(0)
			resp, raw, e := cfg.signAndDo(t.Context(), http.MethodPost, nativeBatchDescribe, body, nil)
			mustOK(t, e)
			if resp.StatusCode != 200 || resp.ProtoMajor != 2 || resp.ContentLength != int64(len(raw)) {
				t.Fatal("wrong stock response")
			}
			var items nativeBatchEnvelope[nativeBatchItem]
			mustOK(t, json.Unmarshal(raw, &items))
			if len(items.Items) != n {
				t.Fatal("lost item")
			}
			var width int
			sizes := make([]int, n)
			for i, c := range items.Items {
				sizes[i] = len(c.Body)
				width += sizes[i]
				expect := 200
				if i%13 == 5 {
					expect = 404
				}
				if c.Status != expect {
					t.Fatal("wrong status/sequence")
				}
			}
			if slices.Max(sizes) > 4096 || (width >= 128<<10) != (n > 40) {
				t.Fatalf("fixture did not isolate small fanout: max=%d sum=%d", slices.Max(sizes), width)
			}
			check := sha256.Sum256(raw)
			for round := range 4 {
				for k := range 4 {
					arm := (round + k) % 4
					mode := int32(arm)
					if arm == 3 {
						mode = 0
					}
					nativeFanoutMA4890.Store(mode)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					pre, group, writes := fanoutStreamsMA4890.Load(), fanoutGroupsMA4890.Load(), fanoutWritesMA4890.Load()
					cpu, start := ma4890CPU(t), time.Now()
					r, data, e := cfg.signAndDo(t.Context(), http.MethodPost, nativeBatchDescribe, body, nil)
					wall := time.Since(start).Nanoseconds()
					cpu = ma4890CPU(t) - cpu
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if r.StatusCode != 200 || r.ProtoMajor != 2 || r.ContentLength != int64(len(raw)) || sha256.Sum256(data) != check {
						t.Fatal("wire or length changed")
					}
					var expected, ge int64
					if mode != 0 && width >= 128<<10 {
						expected = 1
						if mode == 2 {
							ge = 1
						}
					}
					if fanoutStreamsMA4890.Load()-pre != expected || fanoutGroupsMA4890.Load()-group != ge {
						t.Fatal("incorrect branch selection")
					}
					gotWrites := fanoutWritesMA4890.Load() - writes
					if gotWrites == 0 || expected == 0 && gotWrites != 1 || ge == 1 && gotWrites >= int64(n) {
						t.Fatal("wrong native write count")
					}
					t.Logf("MA4890 n=%d r=%d arm=%d bytes=%d writes=%d alloc=%d cpu_ns=%d ns=%d", n, round, arm, len(data), gotWrites, b.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
		})
	}
}
