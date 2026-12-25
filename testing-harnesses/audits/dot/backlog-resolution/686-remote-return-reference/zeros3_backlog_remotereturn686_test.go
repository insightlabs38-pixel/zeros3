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

type returning686Wire struct{ gets, getBytes, puts, putBytes atomic.Int64 }

func (w *returning686Wire) snapshot() RemoteStatsSnapshot {
	return RemoteStatsSnapshot{Gets: w.gets.Load(), GetBytes: w.getBytes.Load(), Puts: w.puts.Load(), PutBytes: w.putBytes.Load()}
}

type returning686Body struct {
	io.ReadCloser
	n int64
}

func (r *returning686Body) Read(p []byte) (int, error) {
	n, e := r.ReadCloser.Read(p)
	r.n += int64(n)
	return n, e
}

type returning686Response struct {
	http.ResponseWriter
	n      int64
	status int
}

func (r *returning686Response) Write(p []byte) (int, error) {
	if r.status == 0 {
		r.status = 200
	}
	n, e := r.ResponseWriter.Write(p)
	r.n += int64(n)
	return n, e
}
func (r *returning686Response) WriteHeader(n int)           { r.status = n; r.ResponseWriter.WriteHeader(n) }
func (r *returning686Response) Unwrap() http.ResponseWriter { return r.ResponseWriter }
func (r *returning686Response) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
func (w *returning686Wire) wrap(h http.Handler) http.Handler {
	return http.HandlerFunc(func(out http.ResponseWriter, r *http.Request) {
		parts := strings.SplitN(strings.TrimPrefix(r.URL.Path, "/"), "/", 3)
		if len(parts) != 3 || parts[0] != "remote-packs" || !remoteObjectKeyOK(parts[2]) {
			h.ServeHTTP(out, r)
			return
		}
		rd := &returning686Body{ReadCloser: r.Body}
		r.Body = rd
		wr := &returning686Response{ResponseWriter: out}
		h.ServeHTTP(wr, r)
		if wr.status != 0 && (wr.status < 200 || wr.status >= 300) {
			return
		}
		switch r.Method {
		case http.MethodGet:
			w.gets.Add(1)
			w.getBytes.Add(wr.n)
		case http.MethodPut:
			w.puts.Add(1)
			w.putBytes.Add(rd.n)
		}
	})
}
func returning686Put(t *testing.T, s *Store, b []byte) {
	t.Helper()
	done := s.beginOp()
	ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
	if e == nil {
		_, e = s.commitIngested("b", "arrival", ing, "application/octet-stream", nil, putCondition{})
	}
	done()
	if e != nil {
		t.Fatal(e)
	}
}
func returning686Place(t *testing.T, dir string) {
	t.Helper()
	if _, e := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); e != nil {
		t.Fatal(e)
	}
	if _, e := repackStore(dir, repackOptions{Tier: "cold", TargetBytes: 8 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, BlockLog: 16}); e != nil {
		t.Fatal(e)
	}
}
func TestBacklogNativeRemoteReturning686(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_686_ROOT")
	a, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	oldDisk := remoteDiskCacheBytes
	remoteDiskCacheBytes = 0
	defer func() { remoteDiskCacheBytes = oldDisk }()
	for panel, arrival := range [][]byte{a, b} {
		for _, hold := range []bool{false, true} {
			t.Run(fmt.Sprintf("arrival-%d-held-%t", panel, hold), func(t *testing.T) {
				dst, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer dst.Close()
				if e = dst.CreateBucket("remote-packs"); e != nil {
					t.Fatal(e)
				}
				creds := Credentials{AccessKeyID: "AKIAZEROLOCAL686TEST", SecretAccessKey: "ZeroS3LocalOnly686FixtureTesting"}
				wire := &returning686Wire{}
				ts := httptest.NewServer(wire.wrap(NewServer(dst, creds, "us-east-1")))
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
				returning686Put(t, s, a)
				id := ""
				if hold {
					entries, e := s.captureSnapshotEntries("b", "")
					if e != nil || len(entries) != 1 {
						t.Fatal(e)
					}
					id = newUUIDv7()
					d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
					if e = s.publishSnapshot(d); e != nil {
						t.Fatal(e)
					}
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				if e = RemoteInit(dir, remoteConfig{Endpoint: ts.URL, Bucket: "remote-packs", Region: "us-east-1"}); e != nil {
					t.Fatal(e)
				}
				// This is a newly created, exclusively owned local fixture bucket.
				// Establish managed ownership through the supported native operation.
				if rep, e := RemoteManage(dir, RemoteManageOptions{Init: true, Apply: true}); e != nil || rep.Role != remoteRoleOwner {
					t.Fatal("managed local fixture", rep, e)
				}

				returning686Place(t, dir)
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				opt := DefaultRemoteOffloadOptions()
				opt.Apply = true
				x, e := s.remoteOffload(opt)
				if e != nil || x.Objects == 0 {
					t.Fatal("initial actual remote offload", x, e)
				}
				initial := s.remoteStatus()
				if initial.RemotePacks == 0 {
					t.Fatal("native source stubs")
				}
				if e = s.DeleteObject("b", "arrival"); e != nil {
					t.Fatal(e)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				zero := 0
				if _, e = pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: &zero}, true); e != nil {
					t.Fatal(e)
				}
				if _, e = gcCollect(dir, true); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				cr, e := s.remoteCollect(0, true)
				if e != nil {
					t.Fatal(e)
				}
				before := s.remoteStatus()
				if hold && before.RemotePacks == 0 || !hold && before.RemotePacks != 0 {
					t.Fatal("actual hold/free remote state", before, cr)
				}
				st0 := wire.snapshot()
				at := time.Now()
				returning686Put(t, s, arrival)
				ingestWall := time.Since(at)
				afterIngest := wire.snapshot()
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				returning686Place(t, dir)
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				y, e := s.remoteOffload(opt)
				if e != nil {
					t.Fatal(e)
				}
				total := remoteStatsDelta(wire.snapshot(), st0)
				if y.Objects > 0 && (total.Puts == 0 || total.PutBytes == 0) {
					t.Fatal("independent HTTP measurement missed actual uploads", y, total)
				}
				during := remoteStatsDelta(afterIngest, st0)
				after := s.remoteStatus()
				t.Logf("returning_remote panel=%d held=%t arrival=%d initial_remote_bytes=%d retained_remote_bytes=%d collected=%d ingest_wall=%s ingest_gets=%d ingest_puts=%d repack_offload_objects=%d remote_puts=%d remote_put_bytes=%d remote_gets=%d remote_get_bytes=%d remote_after_bytes=%d", panel, hold, len(arrival), initial.RemoteBytes, before.RemoteBytes, len(cr.Deleted), ingestWall, during.Gets, during.Puts, y.Objects, total.Puts, total.PutBytes, total.Gets, total.GetBytes, after.RemoteBytes)
				_, m, e := s.headServed("b", "arrival")
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, int64(len(arrival)))
				if e != nil || !bytes.Equal(got, arrival) {
					t.Fatal("exact returning source body", e)
				}
				if hold {
					d, e := s.readSnapshot(id)
					if e != nil || len(d.Entries) != 1 {
						t.Fatal(e)
					}
					entry := d.Entries[0]
					sum, e := decodeHexSHA256(entry.ManifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					m, e := s.servedManifest(entry.ManifestUUID, sum)
					if e != nil {
						t.Fatal(e)
					}
					got, e := s.readServedRange(m, 0, int64(len(a)))
					if e != nil || !bytes.Equal(got, a) {
						t.Fatal("held original exact", e)
					}
				}
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatal("actual source deep", e, v.Issues)
				}
			})
		}
	}
}
