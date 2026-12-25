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
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type slide741Wire struct {
	gets, bytes, delay, bps atomic.Int64
	wg                      sync.WaitGroup
}
type slide741Response struct {
	http.ResponseWriter
	n    int64
	rate int64
}

func (w *slide741Response) Write(p []byte) (int, error) {
	if w.rate > 0 {
		time.Sleep(time.Duration(int64(len(p)) * int64(time.Second) / w.rate))
	}
	n, e := w.ResponseWriter.Write(p)
	w.n += int64(n)
	return n, e
}
func (w *slide741Response) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *slide741Response) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
func (w *slide741Wire) wrap(h http.Handler) http.Handler {
	return http.HandlerFunc(func(out http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !strings.HasPrefix(r.URL.Path, "/remote-packs/") {
			h.ServeHTTP(out, r)
			return
		}
		w.wg.Add(1)
		defer w.wg.Done()
		w.gets.Add(1)
		time.Sleep(time.Duration(w.delay.Load()))
		res := &slide741Response{ResponseWriter: out, rate: w.bps.Load()}
		h.ServeHTTP(res, r)
		w.bytes.Add(res.n)
	})
}

type slide741Repeat struct {
	b  []byte
	at int
}

func (r *slide741Repeat) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		k := copy(p[n:], r.b[r.at:])
		n += k
		r.at = (r.at + k) % len(r.b)
	}
	return n, nil
}
func TestBacklogNativeSlideAdaptive741(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_741_ROOT")
	oldDisk, oldCache, oldAdaptive := remoteDiskCacheBytes, remoteCacheBytes, remoteAdaptive
	remoteDiskCacheBytes = 0
	remoteCacheBytes = 32 << 20
	remoteAdaptive = true
	defer func() {
		remoteDiskCacheBytes, remoteCacheBytes, remoteAdaptive = oldDisk, oldCache, oldAdaptive
		backlogSlide741Mode = 0
	}()
	for _, panel := range []struct {
		family string
		raw    bool
	}{{"A", false}, {"B", false}, {"B", true}} {
		family := panel.family
		t.Run(family+fmt.Sprint("/raw=", panel.raw), func(t *testing.T) {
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
				ing, e := s.ingestStream(io.LimitReader(&slide741Repeat{b: x.b}, x.n), true, ingestOptions{size: x.n, overlapFlush: true})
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
			if !panel.raw {
				if rep, e := repackStore(dir, repackOptions{Tier: "cold", TargetBytes: 4 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, BlockLog: 14}); e != nil || !rep.LiveSetOK {
					t.Fatal(rep, e)
				}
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
			creds := Credentials{AccessKeyID: "LOCALZEROS3SLIDE741", SecretAccessKey: "fixture-only-741"}
			t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
			t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
			wire := &slide741Wire{}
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
			}{{"fast", 4 * time.Millisecond, 64 << 20}, {"highbdp", 60 * time.Millisecond, 64 << 20}} {
				if panel.raw && shape.name != "fast" {
					continue
				}
				wire.delay.Store(int64(shape.delay))
				wire.bps.Store(shape.rate)
				for _, x := range objects {
					for pi, profile := range []string{"whole", "short", "early", "early3", "early5"} {
						if panel.raw && profile != "whole" && profile != "early5" {
							continue
						}
						start, n := int64(0), x.n
						if profile == "short" {
							start = x.n / 3
							n = 4096
						}
						switch profile {
						case "early":
							n = 1 << 20
						case "early3":
							n = 3 << 20
						case "early5":
							n = 5 << 20
						}
						expected := sha256.New()
						r := &slide741Repeat{b: x.b, at: int(start % int64(len(x.b)))}
						io.Copy(expected, io.LimitReader(r, n))
						modes := []int{0, 3, 4}
						rounds := 2
						if panel.raw {
							modes = []int{0, 4}
							rounds = 2
						}
						for round := 0; round < rounds; round++ {
							for arm := 0; arm < len(modes); arm++ {
								mode := modes[(arm+pi+round)%len(modes)]
								backlogSlide741Mode = mode
								backlogSlide741Calls.Store(0)
								backlogSlide741MaxLogical.Store(0)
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
								runtime.GC()
								wire.wg.Wait()
								client, e := remoteStoreFor(dir)
								if e != nil {
									s.Close()
									t.Fatal(e)
								}
								beforeCG, beforeCB := client.stats.Gets.Load(), client.stats.GetBytes.Load()
								beforeG, beforeB := wire.gets.Load(), wire.bytes.Load()
								at := time.Now()
								length := n
								if strings.HasPrefix(profile, "early") {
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
								wire.wg.Wait()
								if (mode == 0 || profile == "short" || profile == "early" || panel.raw) && backlogSlide741Calls.Load() != 0 {
									t.Fatal("unexpected physical plan in excluded arm")
								}
								t.Logf("remote741 family=%s raw=%v shape=%s body=%s profile=%s round=%d mode=%d bytes=%d gets=%d wire=%d client_gets=%d client_wire=%d calls=%d max_logical=%d end_ahead=%d end_gap=%d wall=%s complete_sha=%x", family, panel.raw, shape.name, x.name, profile, round, mode, k, wire.gets.Load()-beforeG, wire.bytes.Load()-beforeB, client.stats.Gets.Load()-beforeCG, client.stats.GetBytes.Load()-beforeCB, backlogSlide741Calls.Load(), backlogSlide741MaxLogical.Load(), client.aheadBytes(), client.gapBytes(), wall, got.Sum(nil))
							}
						}
					}
				}
			}
			wire.delay.Store(0)
			wire.bps.Store(0)
			backlogSlide741Mode = 0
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
