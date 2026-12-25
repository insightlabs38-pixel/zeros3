package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type pace521Link struct {
	mu          sync.Mutex
	enabled     atomic.Bool
	gets, bytes atomic.Int64
}
type pace521Writer struct {
	http.ResponseWriter
	link *pace521Link
}

func (w pace521Writer) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w pace521Writer) Write(b []byte) (int, error) {
	total := 0
	for total < len(b) {
		n := min(32<<10, len(b)-total)
		w.link.mu.Lock()
		time.Sleep(time.Duration(float64(n) / float64(8<<20) * float64(time.Second)))
		m, e := w.ResponseWriter.Write(b[total : total+n])
		w.link.mu.Unlock()
		w.link.bytes.Add(int64(m))
		total += m
		if e != nil {
			return total, e
		}
		if m != n {
			return total, fmt.Errorf("short local fixture write")
		}
	}
	return total, nil
}
func (w pace521Writer) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
func setup521(t *testing.T, url, prefix string, raw []byte, n int) (*Store, [][]byte) {
	t.Helper()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	var want [][]byte
	for i := 0; i < n; i++ {
		b := bytes.Clone(raw[i*(128<<10) : (i+1)*(128<<10)])
		want = append(want, b)
		func() {
			defer s.beginOp()()
			ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
			if e != nil {
				t.Fatal(e)
			}
			if _, e = s.commitIngested("b", fmt.Sprintf("k/%04d", i), ing, "application/octet-stream", nil, putCondition{}); e != nil {
				t.Fatal(e)
			}
		}()
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if e = RemoteInit(dir, remoteConfig{Endpoint: url, Bucket: "remote-packs", Prefix: prefix, Region: "us-east-1"}); e != nil {
		t.Fatal(e)
	}
	if _, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); e != nil {
		t.Fatal(e)
	}
	if _, e = repackStore(dir, repackOptions{Tier: "cold", TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: false}); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	opt.BundleBelow = 0
	off, e := s.remoteOffload(opt)
	if e != nil || off.Packs == 0 {
		t.Fatal("ordinary local offload", e, off.Packs)
	}
	t.Logf("fixture=%s offloaded_packs=%d bytes=%d", prefix, off.Packs, off.PackBytes)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	return s, want
}
func TestBacklogLinkPace521(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	bulkRaw, e := os.ReadFile(filepath.Join(root, "elf116-corpus/rg-14.1.1.elf"))
	if e != nil {
		t.Fatal(e)
	}
	frontRaw, e := os.ReadFile(filepath.Join(root, "dex111-corpus/loop-20302.dex"))
	if e != nil {
		t.Fatal(e)
	}
	oldMem, oldDisk, oldWin := remoteCacheBytes, remoteDiskCacheBytes, remoteScanWindow
	defer func() { remoteCacheBytes, remoteDiskCacheBytes, remoteScanWindow = oldMem, oldDisk, oldWin }()
	remoteCacheBytes, remoteDiskCacheBytes = 0, 0
	for rep := 0; rep < 2; rep++ {
		for _, small := range []bool{rep%2 == 1, rep%2 == 0} {
			t.Run(fmt.Sprintf("rep%d-small%t", rep, small), func(t *testing.T) {
				remoteScanWindow = oldWin
				if small {
					remoteScanWindow = 512 << 10
				}
				dst, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer dst.Close()
				if e = dst.CreateBucket("remote-packs"); e != nil {
					t.Fatal(e)
				}
				// Fixture-only credentials; the endpoint is an owned loopback server.
				creds := Credentials{AccessKeyID: "AKIAZEROLOCAL521TEST", SecretAccessKey: "ZeroS3LocalOnly521FixtureTesting"}
				t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
				t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
				handler := NewServer(dst, creds, "us-east-1")
				var l pace521Link
				ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if l.enabled.Load() && r.Method == http.MethodGet {
						l.gets.Add(1)
						time.Sleep(20 * time.Millisecond)
						handler.ServeHTTP(pace521Writer{w, &l}, r)
						return
					}
					handler.ServeHTTP(w, r)
				}))
				defer ts.Close()
				bulk, wBulk := setup521(t, ts.URL, "bulk", bulkRaw, 48)
				defer bulk.Close()
				front, wFront := setup521(t, ts.URL, "front", frontRaw, 32)
				defer front.Close()
				var recallDone atomic.Bool
				var bulkWall time.Duration
				var bulkRep RemoteRecallReport
				var bulkErr error
				l.enabled.Store(true)
				start := time.Now()
				finished := make(chan struct{})
				go func() {
					at := time.Now()
					bulkRep, bulkErr = bulk.remoteRecall(nil, true)
					bulkWall = time.Since(at)
					recallDone.Store(true)
					close(finished)
				}()
				var service, sojourn []time.Duration
				overlap := 0
				for i := 0; i < 32; i++ {
					offered := start.Add(time.Duration(i) * 20 * time.Millisecond)
					if d := time.Until(offered); d > 0 {
						time.Sleep(d)
					}
					if !recallDone.Load() {
						overlap++
					}
					at := time.Now()
					_, m, e := front.headServed("b", fmt.Sprintf("k/%04d", i))
					if e != nil {
						t.Fatal(e)
					}
					b, e := front.readServedRange(m, 0, 16<<10)
					if e != nil || !bytes.Equal(b, wFront[i][:16<<10]) {
						t.Fatal("exact ordinary foreground range", e)
					}
					service = append(service, time.Since(at))
					sojourn = append(sojourn, time.Since(offered))
				}
				<-finished
				l.enabled.Store(false)
				if bulkErr != nil || bulkRep.Packs < 2 {
					t.Fatal("actual multi-pack local recall", bulkErr, bulkRep.Packs)
				}
				if overlap < 4 {
					t.Fatal("not enough mixed overlap", overlap)
				}
				slices.Sort(service)
				slices.Sort(sojourn)
				p95 := (len(service) - 1) * 95 / 100
				t.Logf("rep=%d small=%t window=%d foreground=%d overlap=%d foreground_service_p95=%s offered_sojourn_p95=%s recall_packs=%d recall_bytes=%d recall_wall=%s actual_gets=%d actual_bytes=%d", rep, small, remoteScanWindow, len(service), overlap, service[p95], sojourn[p95], bulkRep.Packs, bulkRep.Bytes, bulkWall, l.gets.Load(), l.bytes.Load())
				for _, z := range []struct {
					s *Store
					w [][]byte
				}{{bulk, wBulk}, {front, wFront}} {
					for i, w := range z.w {
						_, m, e := z.s.headServed("b", fmt.Sprintf("k/%04d", i))
						if e != nil {
							t.Fatal(e)
						}
						b, e := z.s.readServedRange(m, 0, int64(len(w)))
						if e != nil || !bytes.Equal(b, w) {
							t.Fatal("complete ordinary body", i, e)
						}
					}
					v, e := z.s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal("native deep", e, v.Issues)
					}
				}
			})
		}
	}
}
