package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"
)

type pace4496 struct {
	http.ResponseWriter
	mux  *sync.Mutex
	rate int64
}

func (w pace4496) Write(b []byte) (int, error) {
	w.mux.Lock()
	defer w.mux.Unlock()
	// Intentional shared byte clock; not a simulation of TCP or S3.
	time.Sleep(time.Duration(int64(len(b)) * int64(time.Second) / w.rate))
	return w.ResponseWriter.Write(b)
}
func TestMA4496VortexLoopbackPacing(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("MA4488_FILE"))
	ok4488(t, e)
	s, e := OpenStore(t.TempDir())
	ok4488(t, e)
	defer s.Close()
	ok4488(t, s.CreateBucket("b"))
	auth := Credentials{AccessKeyID: "MA4496", SecretAccessKey: "test-only"}
	engine := NewServer(s, auth, "us-east-1")
	key := "/b/pacing.vortex"
	// MA4488 established exact sizes and union from pinned native reader geometry.
	meta := [][2]int64{{5960936, 6030153}, {6030153, 6095688}}
	split := [][2]int64{{8, 11468}, {975696, 987156}, {1950136, 1961596}, {2936040, 2947500}, {3910480, 3921940}, {4884920, 4896380}}
	mid := [][2]int64{{8, 11468}, {975696, 987156}, {1950136, 1961596}, {2936040, 4896380}}
	fuse := [][2]int64{{8, 4896380}}
	shapes := [][][2]int64{fuse, mid, split}
	for _, rt := range []time.Duration{4 * time.Millisecond, 25 * time.Millisecond} {
		t.Run(rt.String(), func(t *testing.T) {
			var mu sync.Mutex
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet && r.Header.Get("Range") != "" {
					time.Sleep(rt)
					engine.ServeHTTP(pace4496{w, &mu, 80 << 20}, r)
				} else {
					engine.ServeHTTP(w, r)
				}
			}))
			defer srv.Close()
			c := syncClientConfig{Endpoint: srv.URL, Bucket: "b", Creds: auth, Region: "us-east-1", HTTPClient: srv.Client()}
			r, _, e := c.signAndDo(t.Context(), http.MethodPut, key, raw, nil)
			ok4488(t, e)
			if r.StatusCode != 200 {
				t.Fatal("put", r.StatusCode)
			}
			run := func(x [][2]int64, pc int) (int64, error) {
				var mu sync.Mutex
				var sum int64
				errs := make(chan error, len(x))
				sem := make(chan struct{}, pc)
				for _, a := range x {
					sem <- struct{}{}
					go func() {
						defer func() { <-sem }()
						r, b, e := c.signAndDo(t.Context(), http.MethodGet, key, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", a[0], a[1]-1)})
						if e == nil && (r.StatusCode != 206 || !bytes.Equal(b, raw[a[0]:a[1]])) {
							e = fmt.Errorf("range %v differs", a)
						}
						mu.Lock()
						sum += int64(len(b))
						mu.Unlock()
						errs <- e
					}()
				}
				var first error
				for range x {
					if e := <-errs; e != nil && first == nil {
						first = e
					}
				}
				mu.Lock()
				defer mu.Unlock()
				return sum, first
			}
			for _, workers := range []int{1, 4} {
				for r := 0; r < 5; r++ {
					for i := range shapes {
						arm := (i + r) % len(shapes)
						a := shapes[arm]
						y, e := run(meta, workers)
						ok4488(t, e)
						if y != 134752 {
							t.Fatal("meta", y)
						}
						start := time.Now()
						b, e := run(a, workers)
						ok4488(t, e)
						spent := time.Since(start)
						if wanted := []int64{4896372, 1994720, 68760}[arm]; b != wanted {
							t.Fatal("leaf accounting", b, wanted)
						}
						t.Logf("MA4496 workers=%d delay=%s leaf_requests=%d ns=%d bytes=%d", workers, rt, len(a), spent.Nanoseconds(), b)
					}
				}
			}
		})
	}
}
