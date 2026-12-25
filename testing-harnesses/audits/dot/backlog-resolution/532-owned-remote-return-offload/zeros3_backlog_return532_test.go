package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type return532Count struct{ get, put, del, getBytes, putBytes atomic.Int64 }

func (c *return532Count) snap() [5]int64 {
	return [5]int64{c.get.Load(), c.put.Load(), c.del.Load(), c.getBytes.Load(), c.putBytes.Load()}
}
func return532Diff(a, b [5]int64) (d [5]int64) {
	for i := range d {
		d[i] = b[i] - a[i]
	}
	return
}

type return532Writer struct {
	http.ResponseWriter
	n *atomic.Int64
}

func (w return532Writer) Write(p []byte) (int, error) {
	n, e := w.ResponseWriter.Write(p)
	w.n.Add(int64(n))
	return n, e
}
func (w return532Writer) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w return532Writer) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

type return532Reader struct {
	io.ReadCloser
	n *atomic.Int64
}

func (r return532Reader) Read(b []byte) (int, error) {
	n, e := r.ReadCloser.Read(b)
	r.n.Add(int64(n))
	return n, e
}
func return532Inventory(t *testing.T, root string) (count int, total int64) {
	t.Helper()
	rs, e := remoteStoreFor(root)
	if e != nil {
		t.Fatal(e)
	}
	v, e := rs.list(t.Context(), "")
	if e != nil {
		t.Fatal(e)
	}
	for _, o := range v {
		if remoteObjectKeyOK(o.Key) {
			count++
			total += o.Size
		}
	}
	return
}
func TestBacklogReturn532(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	oldMem, oldDisk := remoteCacheBytes, remoteDiskCacheBytes
	remoteCacheBytes, remoteDiskCacheBytes = 0, 0
	defer func() { remoteCacheBytes, remoteDiskCacheBytes = oldMem, oldDisk }()
	for _, f := range []struct{ name, path string }{{"ELF", "elf116-corpus/rg-15.1.0.elf"}, {"DEX", "dex111-corpus/loop-20302.dex"}} {
		raw, e := os.ReadFile(filepath.Join(root, f.path))
		if e != nil || len(raw) < 4<<20 {
			t.Fatal("corpus", e, len(raw))
		}
		for _, hold := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hold%v", f.name, hold), func(t *testing.T) {
				dst, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer dst.Close()
				if e = dst.CreateBucket("remote-packs"); e != nil {
					t.Fatal(e)
				}
				creds := Credentials{AccessKeyID: "AKIAZEROLOCAL532TEST", SecretAccessKey: "ZeroS3LocalOnly532FixtureTesting"}
				h := NewServer(dst, creds, "us-east-1")
				var count return532Count
				ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					payload := !strings.Contains(r.URL.Path, "/meta/") && !strings.HasSuffix(r.URL.Path, "/remote-packs")
					if payload {
						switch r.Method {
						case http.MethodGet:
							count.get.Add(1)
							h.ServeHTTP(return532Writer{w, &count.getBytes}, r)
							return
						case http.MethodPut:
							count.put.Add(1)
							if r.Body != nil {
								r.Body = return532Reader{r.Body, &count.putBytes}
							}
						case http.MethodDelete:
							count.del.Add(1)
						}
					}
					h.ServeHTTP(w, r)
				}))
				defer ts.Close()
				t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
				t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				put := func(s *Store, key string, b []byte) {
					done := s.beginOp()
					ioOpt := ingestOptions{size: int64(len(b))}
					// Exercise the valid loose-chunk ingest and explicit cold
					// compaction route for returning objects. The prior
					// default route did not produce eligible return packs.
					if strings.HasPrefix(key, "return/") {
						ioOpt.sink = looseSink{s.newCASBatch()}
					}
					ing, e := s.ingestStream(bytes.NewReader(b), true, ioOpt)
					if e == nil {
						_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
				}
				bodies := make([][]byte, 32)
				for i := range bodies {
					bodies[i] = bytes.Clone(raw[i*(128<<10) : (i+1)*(128<<10)])
					put(s, fmt.Sprintf("old/%02d", i), bodies[i])
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				if e = RemoteInit(dir, remoteConfig{Endpoint: ts.URL, Bucket: "remote-packs", Region: "us-east-1"}); e != nil {
					t.Fatal(e)
				}
				if _, e = RemoteManage(dir, RemoteManageOptions{Init: true, ConfirmNoCopies: true, Apply: true}); e != nil {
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
				of, e := s.remoteOffload(opt)
				if e != nil || of.Packs == 0 {
					t.Fatal("initial owned offload", e, of.Packs)
				}
				oldCount, oldBytes := return532Inventory(t, dir)
				for i := range bodies {
					if e = s.DeleteObject("b", fmt.Sprintf("old/%02d", i)); e != nil {
						t.Fatal(e)
					}
				}
				keep := 0
				pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
				if e != nil || len(pr.Versions) != len(bodies) {
					t.Fatal("explicit ordinary prune", e, len(pr.Versions))
				}
				if e = s.ApplyHistoryPrune(&pr); e != nil {
					t.Fatal(e)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				if !hold {
					if _, e = repackStore(dir, repackOptions{Tier: "cold", TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: false}); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					c, e := s.remoteCollect(0, true)
					if e != nil || len(c.Deleted) == 0 {
						t.Fatal("collect ordinary unreferenced fixture", e, len(c.Deleted))
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
				}
				retainedCount, retainedBytes := return532Inventory(t, dir)
				if hold && (retainedBytes != oldBytes || retainedCount != oldCount) {
					t.Fatal("reserved prior pack changed")
				}
				if !hold && retainedBytes >= oldBytes {
					t.Fatal("collected pack not released")
				}
				start := count.snap()
				at := time.Now()
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				for i, b := range bodies {
					if i%8 == 0 {
						b = bytes.Clone(b)
						b[4096] ^= 0x1
						bodies[i] = b
					}
					put(s, fmt.Sprintf("return/%02d", i), b)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				ingest := return532Diff(start, count.snap())
				mid := count.snap()
				cp, e := compactStore(dir, compactOptions{Tier: tierCold, TargetBytes: 2 << 20, MinBytes: 1, Compress: false, Layout: layoutLocality})
				if e != nil {
					t.Fatal("explicit native cold compaction", e)
				}
				t.Logf("family=%s hold=%v returned_compact_packs=%d returned_compact_bytes=%d chunks=%d", f.name, hold, cp.PacksWritten, cp.PackBytes, cp.ChunksPacked)
				if !hold && cp.PacksWritten == 0 {
					t.Fatal("collection control produced no return cold packs")
				}
				if _, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); e != nil {
					t.Fatal(e)
				}
				if _, e = repackStore(dir, repackOptions{Tier: "cold", TargetBytes: 2 << 20, MaxLivePercent: 75, Compress: false}); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				rr, e := s.reachabilityScan(false, nil)
				if e != nil || !rr.OK() {
					t.Fatal("native placement mark", e)
				}
				for _, p := range s.packUsagesLive(rr.liveSet()) {
					t.Logf("family=%s hold=%v pack_tier=%s size=%d live_records=%d live_manifests=%d", f.name, hold, p.Tier, p.Size, p.LiveRecords, p.LiveManifestRecords)
				}
				of, e = s.remoteOffload(opt)
				if e != nil || !hold && of.Packs == 0 {
					t.Fatal("actual return offload control", e, of.Packs, of.KeptMetadata)
				}
				t.Logf("family=%s hold=%v actual_new_offload=%d kept_metadata=%d", f.name, hold, of.Packs, of.KeptMetadata)
				transfer := return532Diff(mid, count.snap())
				_, peakBytes := return532Inventory(t, dir)
				elapsed := time.Since(at)
				// Measure proof traffic separately from returning write and placement.
				proofStart := count.snap()
				for i, b := range bodies {
					ent, m, e := s.headServed("b", fmt.Sprintf("return/%02d", i))
					if e != nil || ent.size != int64(len(b)) {
						t.Fatal(e)
					}
					got, e := s.readServedRange(m, 0, ent.size)
					if e != nil || !bytes.Equal(got, b) {
						t.Fatal("return body exact", i, e)
					}
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal("native deep", e, v.Issues)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				t.Logf("family=%s hold=%v original_remote=%d reserved_bytes=%d client_return_input=%d ingest(get,put,del,getB,putB)=%v place=%v proof=%v new_offload_packs=%d new_offload_bytes=%d final_remote=%d wall=%s exact=32", f.name, hold, oldBytes, retainedBytes, 32*(128<<10), ingest, transfer, return532Diff(proofStart, count.snap()), of.Packs, of.PackBytes, peakBytes, elapsed)
			})
		}
	}
}
