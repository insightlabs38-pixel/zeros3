package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA298SinglePageSemantics(t *testing.T) {
	size := 4*remotePageBytes + 123
	blob := make([]byte, size)
	for i := range blob {
		blob[i] = byte(i*97 + i/71)
	}
	var calls atomic.Int64
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("Authorization") == "" {
			w.WriteHeader(400)
			return
		}
		var lo, hi int
		n, e := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-%d", &lo, &hi)
		if e != nil || n != 2 || lo < 0 || hi < lo || hi >= len(blob) {
			w.WriteHeader(400)
			return
		}
		calls.Add(1)
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", lo, hi, len(blob)))
		w.Header().Set("Content-Length", fmt.Sprint(hi-lo+1))
		w.WriteHeader(206)
		w.Write(blob[lo : hi+1])
	}))
	defer h.Close()
	rs := newRemoteStore(remoteConfig{Endpoint: h.URL, Bucket: "test", StoreID: "one", Region: "us-east-1"})
	defer rs.close()
	rs.creds = Credentials{AccessKeyID: "MA298LOCAL", SecretAccessKey: "ma298-local-test"}
	buf := make([]byte, size)
	if e := rs.readAt("packed", size, buf, 0, true); e != nil || !bytes.Equal(buf, blob) {
		t.Fatal("prime", e)
	}
	for _, x := range []struct{ off, n int }{{11, 1}, {1, 4096}, {int(remotePageBytes) - 77, 77}, {int(remotePageBytes) - 5, 37}, {int(size) - 123, 123}, {int(size) - 1, 1}} {
		a, b := make([]byte, x.n), make([]byte, x.n)
		p, q := rs.ma298StockReadAt("packed", size, a, int64(x.off), true), rs.readAt("packed", size, b, int64(x.off), true)
		if p != nil || q != nil || !bytes.Equal(a, b) || !bytes.Equal(blob[x.off:x.off+x.n], b) {
			t.Fatal(x, p, q)
		}
	}
	if e := rs.readAt("packed", size, make([]byte, 1), size, true); e == nil || !strings.Contains(e.Error(), "outside") {
		t.Fatal("bound", e)
	}
	for variant := range 2 {
		var wg sync.WaitGroup
		start := make(chan struct{})
		errs := make(chan error, 16)
		key := fmt.Sprintf("overlap-%d", variant)
		old := calls.Load()
		for i := range 16 {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-start
				fn := rs.readAt
				if variant == 0 {
					fn = rs.ma298StockReadAt
				}
				p := make([]byte, 4096)
				if e := fn(key, size, p, int64(i*7), true); e != nil || !bytes.Equal(p, blob[i*7:i*7+len(p)]) {
					errs <- fmt.Errorf("read mismatch %d: %v", i, e)
				}
			}(i)
		}
		close(start)
		wg.Wait()
		close(errs)
		for e := range errs {
			t.Fatal(e)
		}
		if calls.Load()-old != 1 {
			t.Fatal("duplicate signed page fetches", variant, calls.Load()-old)
		}
	}
	if testing.Short() {
		return
	}
	for _, layout := range []struct{ off, n int }{{5, 64}, {77, 4096}, {int(remotePageBytes) - 77, 4096}, {11, int(remotePageBytes) * 2}} {
		buf := make([]byte, layout.n)
		for r := range 7 {
			for w := range 3 {
				arm := (r + w) % 3
				fn := rs.ma298StockReadAt
				if arm == 1 {
					fn = rs.readAt
				}
				old := calls.Load()
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				count := max(280, 2000000/max(32, layout.n))
				for range count {
					if e := fn("packed", size, buf, int64(layout.off), true); e != nil {
						t.Fatal(e)
					}
				}
				d := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				if calls.Load() != old || !bytes.Equal(buf, blob[layout.off:layout.off+layout.n]) {
					t.Fatal("warm proof", layout)
				}
				fmt.Printf("MA298 %d %d %d %d %d %d %d\n", layout.off, layout.n, r, arm, count, b.TotalAlloc-a.TotalAlloc, d)
			}
		}
	}
}
