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
	"testing"
	"time"
)

func TestBacklogRemoteSeed1169(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1169_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "e6cee5d7efb0844c3174cc7dcbaa978ab127849cb68101b01a07b5363cfb3117" {
		t.Fatal("identity", e)
	}
	for _, kind := range []string{"elf-holdout", "mixed-holdout"} {
		for _, lim := range []int64{4 << 20, 12 << 20, 20 << 20} {
			for rot := range 2 {
				variant := os.Getenv("ZEROS3_BACKLOG_1169_VARIANT")
				t.Run(fmt.Sprintf("%s/limit=%d/rot=%d", kind, lim, rot), func(t *testing.T) {
					oldMem, oldDisk := remoteCacheBytes, remoteDiskCacheBytes
					remoteCacheBytes, remoteDiskCacheBytes = 2*remotePageBytes, lim

					defer func() { remoteCacheBytes, remoteDiskCacheBytes = oldMem, oldDisk }()
					origin, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					defer origin.Close()
					if e = origin.CreateBucket("remote-packs"); e != nil {
						t.Fatal(e)
					}
					// These values are disposable test-only credentials for the owned local server.
					creds := Credentials{AccessKeyID: "LOCAL1169TESTACCESS", SecretAccessKey: "LocalOnlySeedTest1169DummySecret"}
					srv := NewServer(origin, creds, "us-east-1")
					ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if r.Method == http.MethodGet {
							time.Sleep(15 * time.Millisecond)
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
					elf := raw[16<<20 : 32<<20]
					corpus := elf
					if kind == "mixed-holdout" {
						corpus = nil
						for _, item := range [][2]string{{"wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "4d4a1dfb12f6459d594a1c5edfe3e7bb67669f2b744de7f4355a7f9ee61bd38e"}, {"dex111-corpus/loop-20302.dex", "300b9bfca43691ddfef33bc0dc21f871b148f11195b3010320df73bf6bb22c03"}, {"ckshard700-native/base-qkv.safetensors", "db11b2e63335e52fee44adc7058b459926296664c92a967f429db6c61aa8fed3"}, {"ckshard700-native/instruct-qkv.safetensors", "19618577644f98fdfab8d6c2f14605f129a370927c3b1312e6f97933f1c61678"}} {
							x, e := os.ReadFile(filepath.Join(root, item[0]))
							if e != nil || fmt.Sprintf("%x", sha256.Sum256(x)) != item[1] {
								t.Fatal("mixed source fixture", item[0], e)
							}
							corpus = append(corpus, x...)
						}
						if len(corpus) < 16<<20 {
							t.Fatal("mixed fixture too short")
						}
					}
					const size = 2 << 20
					for i := range 8 {
						b := bytes.Clone(corpus[i*size : (i+1)*size])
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
					if e = RemoteInit(dir, remoteConfig{Endpoint: ts.URL, Bucket: "remote-packs", Prefix: "seed1169", Region: "us-east-1"}); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer func() { s.Close() }()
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
					getChecked := func(q read) error {
						_, sm, e := s.headServed("b", q.key)
						if e != nil {
							return e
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
								return e
							}
						}
						if !bytes.Equal(got, bodies[q.key][q.off:q.off+q.n]) {
							return fmt.Errorf("exact read %s", q.key)
						}
						return nil
					}
					get := func(q read) {
						if e := getChecked(q); e != nil {
							t.Fatal(e)
						}
					}
					spaceReceipt := func(phase string) {
						avail, total, e := statfsSpace(dir)
						if e != nil {
							t.Fatal(e)
						}
						t.Logf("seedspace1169 kind=%s limit=%d rot=%d variant=%s phase=%s avail=%d total=%d floor=%d", kind, lim, rot, variant, phase, avail, total, 2*spaceFloorAuto(total))
					}
					spaceReceipt("pre-warm")
					for range 20 {
						for _, q := range hot {
							get(q)
						}
					}
					// Reopen the fixture store to clear all in-process caches, preserving native disk cache.
					reopen := func() {
						if e := s.Close(); e != nil {
							t.Fatal(e)
						}
						s, e = OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						rs, e = remoteStoreFor(dir)
						if e != nil || rs.disk == nil {
							t.Fatal("persistent cache reopen", e)
						}
					}
					reopen()
					before := rs.snapshot()
					for _, q := range hot {
						get(q)
					}
					warm := remoteStatsDelta(rs.snapshot(), before)
					spaceReceipt("before-verify")
					runtime.GC()
					before = rs.snapshot()
					at := time.Now()
					p, e := s.Verify(true)
					elapsed := time.Since(at)
					verify := remoteStatsDelta(rs.snapshot(), before)
					spaceReceipt("after-verify")
					if e != nil || !p.OK() {
						t.Fatal("exact deep", e)
					}
					reopen()
					before = rs.snapshot()
					for _, q := range hot {
						get(q)
					}
					post := remoteStatsDelta(rs.snapshot(), before)
					before = rs.snapshot()
					// Subsequent demand uses retained old-hot plus shifted real source ranges.
					for round := range 4 {
						for _, q := range hot {
							get(q)
						}
						for i := range 8 {
							get(read{fmt.Sprintf("object-%02d", 4+i%4), 65536 + round*32768 + (i/4)*262144, 4096})
						}
					}
					follow := remoteStatsDelta(rs.snapshot(), before)
					for k, b := range bodies {
						get(read{k, 0, len(b)})
					}
					verifyDone := make(chan error, 1)
					go func() {
						v, e := s.Verify(true)
						if e == nil && !v.OK() {
							e = fmt.Errorf("concurrent native deep failed")
						}
						verifyDone <- e
					}()
					var demandErr error
					for _, q := range hot {
						if e := getChecked(q); e != nil {
							demandErr = e
							break
						}
					}
					if e := <-verifyDone; e != nil {
						t.Fatal(e)
					}
					if demandErr != nil {
						t.Fatal(demandErr)
					}

					t.Logf("remoteseed1169 kind=%s limit=%d rot=%d variant=%s physical=%d hot_warm_gets=%d hot_warm_diskhits=%d verify_gets=%d verify_bytes=%d verify_diskwrites=%d verify_evictions=%d verify_ns=%d hot_post_gets=%d hot_post_bytes=%d hot_post_diskhits=%d verify_skips=%d warm_skips=%d post_skips=%d follow_gets=%d follow_bytes=%d follow_diskhits=%d follow_skips=%d", kind, lim, rot, variant, physical, warm.Gets, warm.DiskHits, verify.Gets, verify.GetBytes, verify.DiskWrites, verify.DiskEvictions, elapsed.Nanoseconds(), post.Gets, post.GetBytes, post.DiskHits, verify.DiskSkips, warm.DiskSkips, post.DiskSkips, follow.Gets, follow.GetBytes, follow.DiskHits, follow.DiskSkips)
				})
			}
		}
	}
}
