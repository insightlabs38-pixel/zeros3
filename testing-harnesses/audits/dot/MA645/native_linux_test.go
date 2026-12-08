package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestMA645OnlineReportDuringSignedReads(t *testing.T) {
	useProductionLayout(t)
	for _, once := range []bool{false, true} {
		t.Run(fmt.Sprintf("defer-%t", once), func(t *testing.T) {
			backend := newDF22Remote(t)
			root, older := df22Store(t, 8, 1200000)
			df22Init(t, root, backend, "ma645")
			s, e := OpenStore(root)
			mustOK(t, e)
			o := DefaultRemoteOffloadOptions()
			o.BundleBelow = 0
			o.Apply = true
			first, e := s.remoteOffload(o)
			mustOK(t, e)
			if first.Objects < 4 || first.ObjectBytes != first.VerifyBytes {
				t.Fatal("initial offload missing")
			}
			for i := range 8 {
				b := genRandomBytes(int64(i)+645, 1200000)
				_, e := s.PutObject("b", fmt.Sprintf("later-%d", i), b, "application/octet-stream", nil)
				mustOK(t, e)
			}
			mustOK(t, s.Close())
			_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
			mustOK(t, e)
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			rs, e := remoteStoreFor(root)
			mustOK(t, e)
			cacheDir := filepath.Join(t.TempDir(), "pages")
			const limit = 8 << 20
			rs.disk = openRemoteDiskCache(cacheDir, limit, &rs.stats)
			if rs.disk == nil {
				t.Fatal("could not open owned test cache")
			}
			for i := range 300 {
				rs.disk.put(fmt.Sprintf("seed-%08d.rpc", i), 0, genRandomBytes(int64(i)+646, int(remotePageBytes)))
			}
			if n := rs.disk.bytes(); n < 5<<20 || n > limit {
				t.Fatalf("cache did not start at intended occupancy: %d", n)
			}
			app, sig := newTestServerAndSignerFor(t, s)
			h := httptest.NewServer(app)
			defer h.Close()
			client := h.Client()
			client.Timeout = 5 * time.Second
			type check struct {
				req    *http.Request
				want   []byte
				header string
			}
			const n = 256
			qs := make([]check, 0, n)
			keys := slices.Sorted(maps.Keys(older))
			for i := range n {
				key := keys[i%len(keys)]
				b := older[key]
				a := (i * 34341) % (len(b) - 4096)
				path := "/b/" + key
				// Use the real auth helper on the main test goroutine.
				req := mustSignedRequest(t, sig, http.MethodGet, h.URL+path, nil)
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", a, a+4095))
				qs = append(qs, check{req, b[a : a+4096], fmt.Sprintf("bytes %d-%d/%d", a, a+4095, len(b))})
			}
			one, demand := make(chan struct{}), make(chan struct{})
			var started sync.Once
			testHook = func(point string) {
				if point == hookRemoteBeforeUpload {
					started.Do(func() { close(one); <-demand })
				}
			}
			defer func() { testHook = nil }()
			type result struct {
				rep RemoteOffloadReport
				e   error
			}
			done := make(chan result, 1)
			o.online, o.ctx, o.reportOnce644 = true, context.Background(), once
			go func() { rep, e := s.remoteOffload(o); done <- result{rep, e} }()
			select {
			case <-one:
			case first := <-done:
				close(demand)
				t.Fatalf("offload did not enter the real upload: %+v", first)
			case <-time.After(5 * time.Second):
				close(demand)
				t.Fatal("offload did not begin")
			}
			errs := make(chan error, n)
			read := func(q check) error {
				r, e := client.Do(q.req)
				if e != nil {
					return e
				}
				data, e := io.ReadAll(r.Body)
				ce := r.Body.Close()
				if e != nil {
					return e
				}
				if ce != nil {
					return ce
				}
				if r.StatusCode != 206 || r.Header.Get("Content-Range") != q.header || !bytes.Equal(data, q.want) {
					return fmt.Errorf("wrong signed body/status %d", r.StatusCode)
				}
				return nil
			}
			// Ensure exact reads take the actual in-process remote/cache path
			// before releasing the offloader, then overlap the remaining reads.
			var firstError error
			for _, q := range qs[:16] {
				if e := read(q); e != nil && firstError == nil {
					firstError = e
				}
			}
			close(demand)
			var wg sync.WaitGroup
			for lane := range 4 {
				wg.Go(func() {
					for i := 16 + lane; i < n; i += 4 {
						errs <- read(qs[i])
					}
				})
			}
			wg.Wait()
			close(errs)
			final := <-done
			testHook = nil
			mustOK(t, firstError)
			mustOK(t, final.e)
			for e := range errs {
				mustOK(t, e)
			}
			if final.rep.Objects < 4 || final.rep.VerifyBytes != final.rep.ObjectBytes || final.rep.Remote.DiskBytes > limit {
				t.Fatalf("offload did not preserve exact components: %+v", final.rep)
			}
			// Stop asynchronous prefetched requests before observing physical
			// occupancy; the writer fstat remains the independent policy check.
			deadline := time.Now().Add(5 * time.Second)
			for rs.ahead.Load() != 0 && time.Now().Before(deadline) {
				time.Sleep(time.Millisecond)
			}
			if rs.ahead.Load() != 0 {
				t.Fatal("pending prefetch did not settle")
			}
			expected, e := os.ReadDir(cacheDir)
			mustOK(t, e)
			var physical int64
			for _, f := range expected {
				fi, e := os.Lstat(filepath.Join(cacheDir, f.Name()))
				mustOK(t, e)
				physical += fi.Sys().(*syscall.Stat_t).Blocks * 512
			}
			if got := rs.disk.bytes(); got != physical || got > limit || rs.stats.DiskWrites.Load() <= 300 {
				t.Fatalf("real physical/demand accounting differs: native %d actual %d writes %d", got, physical, rs.stats.DiskWrites.Load())
			}
			t.Logf("MA645 exact defer=%t requests=%d groups=%d reportDisk=%d actualFinal=%d writes=%d evictions=%d", once, n, final.rep.Objects, final.rep.Remote.DiskBytes, physical, rs.stats.DiskWrites.Load(), rs.stats.DiskEvictions.Load())
		})
	}
}
