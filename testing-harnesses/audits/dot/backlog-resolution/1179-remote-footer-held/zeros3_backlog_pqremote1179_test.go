package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type pqRemote1179Reader struct {
	s                         *Store
	sm                        *servedManifest
	size, width               int64
	tail                      []byte
	start                     int64
	reads, logical, fallbacks int64
}

func (r *pqRemote1179Reader) native(p []byte, off int64) (int, error) {
	r.reads++
	r.logical += int64(len(p))
	if len(p) == 0 {
		return 0, nil
	}
	if off < 0 || off > r.size-int64(len(p)) {
		return 0, io.EOF
	}
	rd := r.s.openServedReader(r.sm, byteRange{off, off + int64(len(p)) - 1})
	defer rd.close()
	n := 0
	for {
		b, e := rd.next()
		if len(b) > len(p)-n {
			return n, fmt.Errorf("read outside exact local request")
		}
		n += copy(p[n:], b)
		if e == io.EOF {
			break
		}
		if e != nil {
			return n, e
		}
	}
	if n != len(p) {
		return n, io.ErrUnexpectedEOF
	}
	return n, nil
}
func (r *pqRemote1179Reader) ReadAt(p []byte, off int64) (int, error) {
	if r.width > 0 && r.tail == nil && off == r.size-8 && len(p) == 8 {
		l := min(r.width, r.size)
		start := r.size - l
		a := make([]byte, l)
		n, e := r.native(a, start)
		if e == nil && int64(n) == l {
			r.tail = a
			r.start = start
		} else {
			r.fallbacks++
		}
	}
	if r.tail != nil && off >= r.start && off <= r.size-int64(len(p)) {
		return copy(p, r.tail[off-r.start:]), nil
	}
	return r.native(p, off)
}
func TestBacklogPQRemote1179(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1179_ROOT")
	fixtures := []string{"pq245-study/fixtures/wide-1024-stats.parquet", "pq245-study/fixtures/wide-1024-nostats.parquet", "pq245-study/fixtures/wide-256-stats.parquet", "pq103-acquisition/fixtures/plain-lz4.parquet", "pq103-acquisition/fixtures/mixed.parquet", "pq103-acquisition/fixtures/large-brotli.parquet"}
	bodies := make([][]byte, len(fixtures))
	ref := make([]*repPQFile, len(fixtures))
	for i, fn := range fixtures {
		b, e := os.ReadFile(filepath.Join(root, fn))
		if e != nil {
			t.Fatal(e)
		}
		f, e := repPQOpen(bytes.NewReader(b), int64(len(b)), repPQLimits{})
		if e != nil {
			t.Fatal(fn, e)
		}
		bodies[i], ref[i] = b, f
		t.Logf("source1179 file=%s sha=%x size=%d footer=%d", fn, sha256.Sum256(b), len(b), f.FooterLen)
	}
	for _, delay := range []time.Duration{0, 8 * time.Millisecond} {
		for _, width := range []int64{0, 4 << 10, 16 << 10, 64 << 10, 128 << 10} {
			t.Run(fmt.Sprintf("delay=%d/width=%d", delay.Milliseconds(), width), func(t *testing.T) {
				oldMem, oldDisk := remoteCacheBytes, remoteDiskCacheBytes
				remoteCacheBytes, remoteDiskCacheBytes = 4<<20, 0
				defer func() { remoteCacheBytes, remoteDiskCacheBytes = oldMem, oldDisk }()
				origin, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer origin.Close()
				if e = origin.CreateBucket("remote-packs"); e != nil {
					t.Fatal(e)
				}
				creds := Credentials{AccessKeyID: "LOCAL1179TESTACCESS", SecretAccessKey: "LocalOnlyFooterTest1179DummySecret"}
				srv := NewServer(origin, creds, "us-east-1")
				ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method == http.MethodGet && delay != 0 {
						time.Sleep(delay)
					}
					srv.ServeHTTP(w, r)
				}))
				defer ts.Close()
				t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
				t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				for i, b := range bodies {
					end := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
					if e != nil {
						end()
						t.Fatal(e)
					}
					_, e = s.commitIngested("b", fmt.Sprint(i), ing, "application/vnd.apache.parquet", nil, putCondition{})
					end()
					if e != nil {
						t.Fatal(e)
					}
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				if _, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); e != nil {
					t.Fatal(e)
				}
				if e = RemoteInit(dir, remoteConfig{Endpoint: ts.URL, Bucket: "remote-packs", Prefix: "footer1179", Region: "us-east-1"}); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				opt := DefaultRemoteOffloadOptions()
				opt.Apply = true
				rep, e := s.remoteOffload(opt)
				if e != nil || rep.Packs == 0 {
					t.Fatal("offload", e, rep)
				}
				var physical int64
				for _, p := range s.packSnap().packs {
					if remoteBodyAt(p.path) != nil {
						physical += p.size
					}
				}
				if physical <= 0 {
					t.Fatal("no actual remote body")
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				remoteDiskCacheBytes = 16 << 20
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				reopen := func() {
					if e := s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
				}
				for _, phase := range []string{"fresh-disk", "memory-warm", "persistent-reopen"} {
					if phase == "persistent-reopen" {
						reopen()
					}
					rs, e := remoteStoreFor(dir)
					if e != nil || rs.disk == nil {
						t.Fatal("disk", e)
					}
					avail, total, e := statfsSpace(dir)
					if e != nil || avail <= 2*spaceFloorAuto(total) {
						t.Fatal("actual fixture space", avail, total, e)
					}
					t.Logf("space1179 delay=%d width=%d phase=%s avail=%d floor=%d physical=%d", delay.Milliseconds(), width, phase, avail, 2*spaceFloorAuto(total), physical)
					for i, b := range bodies {
						_, sm, e := s.headServed("b", fmt.Sprint(i))
						if e != nil {
							t.Fatal(e)
						}
						if sm.man.ObjectSHA256 != fmt.Sprintf("%x", sha256.Sum256(b)) {
							t.Fatal("native manifest identity")
						}
						reader := &pqRemote1179Reader{s: s, sm: sm, size: int64(len(b)), width: width}
						rs.fills.settle()
						before := rs.snapshot()
						var m0, m1 runtime.MemStats
						runtime.ReadMemStats(&m0)
						start := time.Now()
						f, e := repPQOpen(reader, int64(len(b)), repPQLimits{})
						elapsed := time.Since(start)
						runtime.ReadMemStats(&m1)
						rs.fills.settle()
						delta := remoteStatsDelta(rs.snapshot(), before)
						if e != nil || !reflect.DeepEqual(f, ref[i]) {
							t.Fatal("exact metadata", i, e)
						}
						spans, e := f.Spans()
						if e != nil {
							t.Fatal(e)
						}
						want, e := ref[i].Spans()
						if e != nil || !reflect.DeepEqual(spans, want) {
							t.Fatal("exact spans", e)
						}
						t.Logf("footer1179 delay=%d width=%d phase=%s file=%s n=%d fl=%d native=%d logical=%d fallback=%d gets=%d bytes=%d diskhits=%d diskwrites=%d diskskips=%d wall_ns=%d alloc=%d", delay.Milliseconds(), width, phase, filepath.Base(fixtures[i]), len(b), f.FooterLen, reader.reads, reader.logical, reader.fallbacks, delta.Gets, delta.GetBytes, delta.DiskHits, delta.DiskWrites, delta.DiskSkips, elapsed.Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc)
					}
				}
				for i, b := range bodies {
					_, sm, e := s.headServed("b", fmt.Sprint(i))
					if e != nil {
						t.Fatal(e)
					}
					r := &pqRemote1179Reader{s: s, sm: sm, size: int64(len(b))}
					a := make([]byte, len(b))
					if n, e := r.native(a, 0); e != nil || n != len(a) || !bytes.Equal(a, b) {
						t.Fatal("full native exact", n, e)
					}
				}
				vr, e := s.Verify(true)
				if e != nil || !vr.OK() {
					t.Fatal("deep", e, vr.Issues)
				}
			})
		}
	}
}
