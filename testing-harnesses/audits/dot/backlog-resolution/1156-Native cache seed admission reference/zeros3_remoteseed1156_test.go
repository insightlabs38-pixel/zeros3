package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogRemoteSeed1156(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1156_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "e6cee5d7efb0844c3174cc7dcbaa978ab127849cb68101b01a07b5363cfb3117" {
		t.Fatal("identity", e)
	}
	for _, kind := range []string{"real", "controlled"} {
		for _, lim := range []int64{4 << 20, 24 << 20} {
			for _, mode := range []int32{0, 1, 2} {
				t.Run(fmt.Sprintf("%s/limit=%d/mode=%d", kind, lim, mode), func(t *testing.T) {
					oldMem, oldDisk := remoteCacheBytes, remoteDiskCacheBytes
					remoteCacheBytes, remoteDiskCacheBytes = 2*remotePageBytes, lim
					remoteSeedMode1156.Store(mode)
					defer func() { remoteSeedMode1156.Store(0); remoteCacheBytes, remoteDiskCacheBytes = oldMem, oldDisk }()
					origin, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					defer origin.Close()
					if e = origin.CreateBucket("remote-packs"); e != nil {
						t.Fatal(e)
					}
					// These values are disposable test-only credentials for the owned local server.
					creds := Credentials{AccessKeyID: "LOCAL1156TESTACCESS", SecretAccessKey: "LocalOnlySeedTest1156DummySecret"}
					srv := NewServer(origin, creds, "us-east-1")
					ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if r.Method == http.MethodGet {
							time.Sleep(3 * time.Millisecond)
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
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					bodies := map[string][]byte{}
					rng := rand.New(rand.NewPCG(1156, 1))
					const size = 2 << 20
					for i := range 8 {
						b := bytes.Clone(raw[i*size : (i+1)*size])
						if kind == "controlled" {
							for j := range b {
								b[j] = byte(rng.UintN(256))
							}
						}
						key := fmt.Sprintf("object-%02d", i)
						bodies[key] = b
						end := s.beginOp()
						ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: size})
						if e != nil {
							end()
							t.Fatal(e)
						}
						_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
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
					if e = RemoteInit(dir, remoteConfig{Endpoint: ts.URL, Bucket: "remote-packs", Prefix: "seed1156", Region: "us-east-1"}); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					opt := DefaultRemoteOffloadOptions()
					opt.Apply = true
					rep, e := s.remoteOffload(opt)
					if e != nil || rep.Packs == 0 {
						t.Fatal("offload", e)
					}
					rs, e := remoteStoreFor(dir)
					if e != nil || rs.disk == nil {
						t.Fatal("owned cache", e)
					}
					var physical int64
					for _, p := range s.packSnap().packs {
						if remoteBodyAt(p.path) != nil {
							physical += p.size
						}
					}
					type read struct {
						key    string
						off, n int
					}
					var hot []read
					for _, key := range []string{"object-00", "object-01"} {
						for i := range 4 {
							hot = append(hot, read{key, 32768 + i*131072, 4096})
						}
					}
					get := func(q read) {
						_, sm, e := s.headServed("b", q.key)
						if e != nil {
							t.Fatal(e)
						}
						rd := s.openServedReader(sm, byteRange{int64(q.off), int64(q.off + q.n - 1)})
						defer rd.close()
						var got []byte
						for {
							b, e := rd.next()
							got = append(got, b...)
							if e == io.EOF {
								break
							}
							if e != nil {
								t.Fatal(e)
							}
						}
						if !bytes.Equal(got, bodies[q.key][q.off:q.off+q.n]) {
							t.Fatal("exact read", q.key)
						}
					}
					for range 20 {
						for _, q := range hot {
							get(q)
						}
					}
					before := rs.snapshot()
					for _, q := range hot {
						get(q)
					}
					warm := remoteStatsDelta(rs.snapshot(), before)
					runtime.GC()
					before = rs.snapshot()
					at := time.Now()
					p, e := s.Verify(true)
					elapsed := time.Since(at)
					verify := remoteStatsDelta(rs.snapshot(), before)
					if e != nil || !p.OK() {
						t.Fatal("exact deep", e)
					}
					before = rs.snapshot()
					for _, q := range hot {
						get(q)
					}
					post := remoteStatsDelta(rs.snapshot(), before)
					for k, b := range bodies {
						get(read{k, 0, len(b)})
					}
					t.Logf("remoteseed1156 kind=%s limit=%d mode=%d physical=%d hot_warm_gets=%d hot_warm_diskhits=%d verify_gets=%d verify_bytes=%d verify_diskwrites=%d verify_evictions=%d verify_ns=%d hot_post_gets=%d hot_post_bytes=%d hot_post_diskhits=%d", kind, lim, mode, physical, warm.Gets, warm.DiskHits, verify.Gets, verify.GetBytes, verify.DiskWrites, verify.DiskEvictions, elapsed.Nanoseconds(), post.Gets, post.GetBytes, post.DiskHits)
				})
			}
		}
	}
}
