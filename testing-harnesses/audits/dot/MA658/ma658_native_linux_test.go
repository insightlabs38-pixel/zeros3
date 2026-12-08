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
	"slices"
	"testing"
	"time"
)

func TestMA658PhysicalReferenceSigned(t *testing.T) {
	useProductionLayout(t)
	physicalCacheReference658 = os.Getenv("MA658_PHYSICAL") == "1"
	defer func() { physicalCacheReference658 = false }()
	demandOnly657 = false
	dir := os.Getenv("MA657_CORPUS")
	if dir == "" {
		t.Skip("exact archives absent")
	}
	for _, cap := range []int64{512 << 10, 2 << 20, 4 << 20} {
		for _, pattern := range []string{"scatter", "cluster"} {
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
				begin := time.Now()
				for i := range 32 {
					for _, key := range names {
						d := bodies[key]
						lo := (i*329179 + len(d)/2) % (len(d) - 4096)
						if pattern == "cluster" {
							lo = len(d)/2 + i*111
						}
						hi := lo + 4095
						resp := doSignedRequest(t, front.Client(), front.URL, ws, http.MethodGet, "/b/"+key, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, hi)})
						b, e := io.ReadAll(resp.Body)
						mustOK(t, e)
						mustOK(t, resp.Body.Close())
						if resp.StatusCode != http.StatusPartialContent || !bytes.Equal(d[lo:hi+1], b) {
							t.Fatalf("signed exact range failed %s %d", key, resp.StatusCode)
						}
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
				p, n := cachePhysical656(t, rs.disk.dir)
				if p == 0 || post.DiskBytes == 0 || post.Gets == base.Gets {
					t.Fatal("no signed range cache work")
				}
				t.Logf("MA658 cap=%d pattern=%s physicalMode=%t requests=%d files=%d charged=%d actual=%d writes=%d evicts=%d GET=%d transfer=%d ns=%d exact=true", cap, pattern, physicalCacheReference658, 32*len(names), n, post.DiskBytes, p, post.DiskWrites-base.DiskWrites, post.DiskEvictions-base.DiskEvictions, post.Gets-base.Gets, post.GetBytes-base.GetBytes, time.Since(begin).Nanoseconds())
			})
		}
	}
}
