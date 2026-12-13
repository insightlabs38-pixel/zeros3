package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA2480FullRemoteVerify(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	oldCache, oldWin := remoteCacheBytes, remoteScanWindow
	oldSmall, oldPack, oldDisk, oldAhead := smallObjectSegments, directPackTarget, remoteDiskCacheBytes, remoteReadahead
	smallObjectSegments = false
	directPackTarget = 12 << 20
	remoteDiskCacheBytes = 0
	remoteReadahead = true
	defer func() {
		smallObjectSegments = oldSmall
		directPackTarget = oldPack
		remoteDiskCacheBytes = oldDisk
		remoteReadahead = oldAhead
		ma2467Align = false
		ma2467Mark = nil
		remoteCacheBytes, remoteScanWindow = oldCache, oldWin
	}()
	const oBytes = 7_500_000
	for _, name := range []string{"wide-curl", "stock-curl"} {
		t.Run(name, func(t *testing.T) {
			var body []byte
			{
				f, e := os.Open(filepath.Join(os.Getenv("LR631_CORPUS"), "curl-8.24.0.tar.gz"))
				mustOK(t, e)
				r, e := gzip.NewReader(f)
				mustOK(t, e)
				body = make([]byte, 3*oBytes)
				_, e = io.ReadFull(r, body)
				mustOK(t, e)
				mustOK(t, r.Close())
				mustOK(t, f.Close())
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			_, e = s.PutObject("b", "cup", body, "application/octet-stream", nil)
			mustOK(t, e)
			s.sealSegments()
			mustOK(t, s.Close())
			moved, e := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
			mustOK(t, e)
			if moved.PacksMoved < 2 {
				t.Fatal("insufficient bundle membership")
			}
			backend := newDF22Remote(t)
			var delay atomic.Int64
			keys := Credentials{AccessKeyID: os.Getenv("ZEROS3_REMOTE_ACCESS_KEY_ID"), SecretAccessKey: os.Getenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY")}
			signed := NewServer(backend.store, keys, "us-east-1")
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet && r.Header.Get("Range") != "" {
					time.Sleep(time.Duration(delay.Load()))
				}
				signed.ServeHTTP(w, r)
			}))
			defer ts.Close()

			mustOK(t, RemoteInit(dir, remoteConfig{Endpoint: ts.URL, Bucket: backend.bucket, Region: "us-east-1"}))
			s, e = OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			opt := DefaultRemoteOffloadOptions()
			opt.Apply = true
			if name == "wide-curl" {
				opt.BundleBelow = 24 << 20
				opt.BundleTarget = 64 << 20
			}
			rep, e := s.remoteOffload(opt)
			mustOK(t, e)
			if (name == "wide-curl") != (rep.Bundles > 0) {
				t.Fatalf("unexpected owner-cohort layout: %+v", rep)
			}
			var base []byte
			for rep := range 5 {
				for _, lat := range []int64{0, 15} {
					for _, win := range []int64{4 << 20} {
						for _, cap := range []int64{4 << 20, oldCache} {
							{
								for j := range 3 {
									mode := (rep + j) % 3
									ma2467Align = (mode == 2)
									adjust0 := ma2467Adjust.Load()
									closeRemoteStore(dir)
									delay.Store(lat * int64(time.Millisecond))
									remoteCacheBytes, remoteScanWindow = cap, win
									r, e := remoteStoreFor(dir)
									mustOK(t, e)
									var phase [5][3]int64
									marks := 0
									ma2467Mark = func(i int) {
										phase[i] = [3]int64{r.stats.Gets.Load(), r.stats.GetBytes.Load(), r.stats.Evictions.Load()}
										marks++
									}
									start := time.Now()
									prev := r.snapshot()

									got, e := s.Verify(true)
									ma2467Mark = nil
									mustOK(t, e)
									if marks != len(phase) {
										t.Fatalf("wrong hook count: %d", marks)
									}
									limit := time.Now().Add(4 * time.Second)
									for r.ahead.Load() != 0 && time.Now().Before(limit) {
										time.Sleep(time.Millisecond)
									}
									if r.ahead.Load() != 0 {
										t.Fatal("outstanding prefetch")
									}
									duration := time.Since(start)
									d := remoteStatsDelta(r.snapshot(), prev)

									if !got.OK() || got.CurrentRootCount != 1 {
										t.Fatalf("full remote verify failed: %+v", got)
									}
									res, e := json.Marshal(got)
									mustOK(t, e)
									if base == nil {
										base = res
									}
									if !bytes.Equal(base, res) {
										t.Fatal("public deep Verify report differs", name, mode, rep)
									}
									t.Logf("MA2480 row lane=%s added_ms=%d window=%d cap=%d rep=%d mode=%d adjusted=%d gets=%d bytes=%d evictions=%d ns=%d phases=%v", name, lat, win, cap, rep, mode, ma2467Adjust.Load()-adjust0, d.Gets, d.GetBytes, d.Evictions, duration.Nanoseconds(), phase)
								}
							}
						}
					}
				}
			}
		})
	}
}

func TestMA2480ScanPartition(t *testing.T) {
	const page, win = 16 << 10, 512 << 10
	for _, base := range []int64{0, 7, 17000, 271234} {
		for _, n := range []int64{1, win - 1, win, win + 1, 2*win - 1, 2 * win, 2*win + 1, 19*win + 1811} {
			pos, windows := int64(0), int64(0)
			for pos < n {
				size := ma2467SeedSize(base, pos, n, win, page)
				if size <= 0 || size > win || pos+size > n {
					t.Fatal("bad range")
				}
				pos += size
				windows++
			}
			if pos != n || windows != (n+win-1)/win {
				t.Fatal("changed partition cost", base, n, pos, windows)
			}
		}
	}
}
