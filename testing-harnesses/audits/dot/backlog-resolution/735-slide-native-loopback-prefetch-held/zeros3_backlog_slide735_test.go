package main

import (
	"bytes"
	"crypto/sha256"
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

type slide735Wire struct{ gets, bytes, delay, bps atomic.Int64 }
type slide735Response struct {
	http.ResponseWriter
	n    int64
	rate int64
}

func (w *slide735Response) Write(p []byte) (int, error) {
	if w.rate > 0 {
		time.Sleep(time.Duration(int64(len(p)) * int64(time.Second) / w.rate))
	}
	n, e := w.ResponseWriter.Write(p)
	w.n += int64(n)
	return n, e
}
func (w *slide735Response) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *slide735Response) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
func (w *slide735Wire) wrap(h http.Handler) http.Handler {
	return http.HandlerFunc(func(out http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !strings.HasPrefix(r.URL.Path, "/remote-packs/") {
			h.ServeHTTP(out, r)
			return
		}
		w.gets.Add(1)
		time.Sleep(time.Duration(w.delay.Load()))
		res := &slide735Response{ResponseWriter: out, rate: w.bps.Load()}
		h.ServeHTTP(res, r)
		w.bytes.Add(res.n)
	})
}

type slide735Repeat struct {
	b  []byte
	at int
}

func (r *slide735Repeat) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		k := copy(p[n:], r.b[r.at:])
		n += k
		r.at = (r.at + k) % len(r.b)
	}
	return n, nil
}
func TestBacklogNativeSlideRemote735(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_735_ROOT")
	oldDisk, oldCache, oldAdaptive := remoteDiskCacheBytes, remoteCacheBytes, remoteAdaptive
	remoteDiskCacheBytes = 0
	remoteCacheBytes = 32 << 20
	remoteAdaptive = false
	defer func() {
		remoteDiskCacheBytes, remoteCacheBytes, remoteAdaptive = oldDisk, oldCache, oldAdaptive
		backlogSlide735Mode = 0
	}()
	for _, family := range []string{"A", "B"} {
		t.Run(family, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("src"); e != nil {
				t.Fatal(e)
			}
			exe, e := os.ReadFile(filepath.Join(root, "ext94", "tree"+family, "bin", "zeros3"))
			if e != nil {
				t.Fatal(e)
			}
			code, e := os.ReadFile(filepath.Join(root, "ext94", "tree"+family, "src", "new.go"))
			if e != nil {
				t.Fatal(e)
			}
			objects := []struct {
				name string
				b    []byte
				n    int64
			}{{"exe", exe, int64(len(exe))}, {"repeated", code, 40 << 20}}
			for _, x := range objects {
				release := s.beginOp()
				ing, e := s.ingestStream(io.LimitReader(&slide735Repeat{b: x.b}, x.n), true, ingestOptions{size: x.n, overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("src", x.name, ing, "application/octet-stream", nil, putCondition{})
				}
				release()
				if e != nil {
					t.Fatal(e)
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			if _, e = compactStore(dir, compactOptions{Tier: tierHot, TargetBytes: 4 << 20, MinBytes: 128 << 10, Layout: layoutLocality, Compress: false}); e != nil {
				t.Fatal(e)
			}
			if _, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); e != nil {
				t.Fatal(e)
			}
			if rep, e := repackStore(dir, repackOptions{Tier: "cold", TargetBytes: 4 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, BlockLog: 14}); e != nil || !rep.LiveSetOK {
				t.Fatal(rep, e)
			}
			peer, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer peer.Close()
			if e = peer.CreateBucket("remote-packs"); e != nil {
				t.Fatal(e)
			}
			// Disposable credentials authorize only this in-process test server and its
			// two owned temporary stores; never use external or user credentials.
			creds := Credentials{AccessKeyID: "LOCALZEROS3SLIDE735", SecretAccessKey: "fixture-only-735"}
			t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
			t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
			wire := &slide735Wire{}
			ts := httptest.NewServer(wire.wrap(NewServer(peer, creds, "us-east-1")))
			defer ts.Close()
			if e = RemoteInit(dir, remoteConfig{Endpoint: ts.URL, Bucket: "remote-packs", Region: "us-east-1"}); e != nil {
				t.Fatal(e)
			}
			if rep, e := RemoteManage(dir, RemoteManageOptions{Init: true, Apply: true}); e != nil || rep.Role != remoteRoleOwner {
				t.Fatal(rep, e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			opt := DefaultRemoteOffloadOptions()
			opt.Apply = true
			if rep, e := s.remoteOffload(opt); e != nil || rep.Objects == 0 {
				t.Fatal(rep, e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			for _, shape := range []struct {
				name  string
				delay time.Duration
				rate  int64
			}{{"fast", 4 * time.Millisecond, 64 << 20}, {"slow", 22 * time.Millisecond, 12 << 20}} {
				wire.delay.Store(int64(shape.delay))
				wire.bps.Store(shape.rate)
				for _, x := range objects {
					for pi, profile := range []string{"whole", "short", "early"} {
						start, n := int64(0), x.n
						if profile == "short" {
							start = x.n / 3
							n = 4096
						}
						if profile == "early" {
							n = 1 << 20
						}
						expected := sha256.New()
						r := &slide735Repeat{b: x.b, at: int(start % int64(len(x.b)))}
						io.Copy(expected, io.LimitReader(r, n))
						for arm := 0; arm < 3; arm++ {
							mode := (arm + pi) % 3
							backlogSlide735Mode = mode
							s, e := OpenStore(dir)
							if e != nil {
								t.Fatal(e)
							}
							_, sm, e := s.headServed("src", x.name)
							if e != nil {
								s.Close()
								t.Fatal(e)
							}
							if s.remoteStatus().RemotePacks == 0 {
								s.Close()
								t.Fatal("no remote stubs")
							}
							in := s.composeManifest(sm.man.ManifestUUID, sm.sha, x.n)
							beforeG, beforeB := wire.gets.Load(), wire.bytes.Load()
							at := time.Now()
							length := n
							if profile == "early" {
								length = x.n
							}
							rd := in.open(start, length)
							got := sha256.New()
							k, e := io.Copy(got, io.LimitReader(rd, n))
							rd.Close()
							wall := time.Since(at)
							if e != nil || k != n || !bytes.Equal(got.Sum(nil), expected.Sum(nil)) {
								s.Close()
								t.Fatal("selected exact", profile, k, e)
							}
							if e = s.Close(); e != nil {
								t.Fatal(e)
							}
							t.Logf("remote735 family=%s shape=%s body=%s profile=%s mode=%d bytes=%d gets=%d wire=%d wall=%s complete_sha=%x", family, shape.name, x.name, profile, mode, k, wire.gets.Load()-beforeG, wire.bytes.Load()-beforeB, wall, got.Sum(nil))
						}
					}
				}
			}
			wire.delay.Store(0)
			wire.bps.Store(0)
			backlogSlide735Mode = 0
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal(v, e)
			}
		})
	}
}
