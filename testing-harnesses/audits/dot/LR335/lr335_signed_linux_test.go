package main

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestLR335ReclaimSigned(t *testing.T) {
	useProductionLayout(t)
	concurrentReceipts660 = true
	punch335 = os.Getenv("LR335_MODE") == "punch"
	defer func() { concurrentReceipts660 = false; punch335 = false }()

	demandOnly657 = false
	oldRam := remoteCacheBytes
	remoteCacheBytes = 256 << 10
	defer func() { remoteCacheBytes = oldRam }()

	dir := os.Getenv("MA657_CORPUS")
	if dir == "" {
		t.Skip("exact archives absent")
	}
	for _, cap := range []int64{512 << 10, 4 << 20, 8 << 20} {
		for _, pattern := range []string{"scatter", "cluster", "scanmix"} {
			t.Run(fmt.Sprintf("%d-%s", cap, pattern), func(t *testing.T) {
				remote := newDF22Remote(t)
				root := t.TempDir()
				s, e := OpenStore(root)
				mustOK(t, e)
				mustOK(t, s.CreateBucket("b"))
				bodies := map[string][]byte{}
				for _, name := range []string{"curl-8.20.0.tar.gz", "curl-8.21.0.tar.gz", "nginx-1.26.0.tar.gz", "nginx-1.26.1.tar.gz", "jq-1.7.1.tar.gz", "jq-1.8.0.tar.gz"} {
					p, e := os.ReadFile(filepath.Join(dir, name))
					mustOK(t, e)
					bodies[name] = p
					_, e = s.PutObject("b", name, p, "application/octet-stream", nil)
					mustOK(t, e)
				}
				s.sealSegments()
				mustOK(t, s.Close())
				_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
				mustOK(t, e)
				df22Init(t, root, remote, "ma657")
				s, e = OpenStore(root)
				mustOK(t, e)
				defer s.Close()
				opt := DefaultRemoteOffloadOptions()
				opt.Apply = true
				opt.BundleBelow = 0
				rep, e := s.remoteOffload(opt)
				mustOK(t, e)
				if rep.Packs < 6 || rep.VerifyBytes != rep.ObjectBytes {
					t.Fatalf("not an actual verified remote fixture: %+v", rep)
				}
				rs, e := remoteStoreFor(root)
				mustOK(t, e)
				rs.disk = openRemoteDiskCache(filepath.Join(t.TempDir(), "pages"), cap, &rs.stats)
				if rs.disk == nil {
					t.Fatal("owned cache could not open")
				}
				h, ws := newTestServerAndSignerFor(t, s)
				front := httptest.NewServer(h)
				defer front.Close()
				names := slices.Sorted(maps.Keys(bodies))
				base := rs.snapshot()
				oldPunch, oldReclaimed := punches335.Load(), reclaimed335.Load()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				begin := time.Now()
				for i := range 96 {
					type expected struct {
						req  *http.Request
						data []byte
					}
					q := make([]expected, 0, len(names))
					for _, key := range names {
						d := bodies[key]
						lo := (i%32*329179 + len(d)/2) % (len(d) - 4096)
						switch pattern {
						case "cluster":
							lo = ((i%4)*233021 + (i/4%4)*4096 + len(d)/3) % (len(d) - 4096)
						case "scanmix":
							if i%3 != 0 {
								lo = (i*16384 + len(d)/8) % (len(d) - 4096)
							} else {
								lo = (i % 5) * 88111
							}
						}
						hi := lo + 4095
						req := mustSignedRequest(t, ws, http.MethodGet, front.URL+"/b/"+key, nil)
						req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", lo, hi))
						q = append(q, expected{req, d[lo : hi+1]})
					}
					errors := make(chan error, len(q))
					for _, task := range q {
						go func(task expected) {
							resp, e := front.Client().Do(task.req)
							if e != nil {
								errors <- e
								return
							}
							data, e := io.ReadAll(resp.Body)
							if closeErr := resp.Body.Close(); e == nil {
								e = closeErr
							}
							if e == nil && (resp.StatusCode != http.StatusPartialContent || !bytes.Equal(task.data, data)) {
								e = fmt.Errorf("non-exact signed range status %d", resp.StatusCode)
							}
							errors <- e
						}(task)
					}
					for range q {
						mustOK(t, <-errors)
					}
				}
				deadline := time.Now().Add(5 * time.Second)
				for rs.ahead.Load() != 0 && time.Now().Before(deadline) {
					time.Sleep(time.Millisecond)
				}
				if rs.ahead.Load() != 0 {
					t.Fatal("prefetch not quiescent")
				}
				post := rs.snapshot()
				runtime.ReadMemStats(&after)
				p, n := cachePhysical656(t, rs.disk.dir)
				if p == 0 || post.DiskBytes == 0 || post.Gets == base.Gets {
					t.Fatal("no signed range cache work")
				}
				t.Logf("LR335 cap=%d pattern=%s mode=%s requests=%d files=%d charged=%d actual=%d writes=%d evicts=%d GET=%d transfer=%d ns=%d alloc=%d punches=%d reclaimed=%d exact=true", cap, pattern, os.Getenv("LR335_MODE"), 96*len(names), n, post.DiskBytes, p, post.DiskWrites-base.DiskWrites, post.DiskEvictions-base.DiskEvictions, post.Gets-base.Gets, post.GetBytes-base.GetBytes, time.Since(begin).Nanoseconds(), after.TotalAlloc-before.TotalAlloc, punches335.Load()-oldPunch, reclaimed335.Load()-oldReclaimed)
				if post.DiskBytes != p || p > cap {
					t.Fatalf("physical invariant: charged %d physical %d cap %d", post.DiskBytes, p, cap)
				}
			})
		}
	}
}
