package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"runtime"
	"testing"
	"time"
)

func stockPurge2655(c *xdProgCache) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.gen++
	c.m, c.head, c.tail, c.bytes = map[xdProgKey]*xdProgEnt{}, nil, nil, 0
	c.ghost, c.gi = map[xdProgKey]struct{}{}, 0
	clear(c.gq)
	c.next, c.ni = map[xdScanKey]int64{}, 0
	clear(c.nq)
	c.gWrapped, c.nWrapped = false, false
}
func stockRemember2655(c *xdProgCache, k xdProgKey) {
	if old := c.gq[c.gi]; old != (xdProgKey{}) {
		delete(c.ghost, old)
	}
	c.gq[c.gi], c.gi = k, (c.gi+1)%len(c.gq)
	c.ghost[k] = struct{}{}
}
func stockContinues2655(c *xdProgCache, sha [32]byte, start, end int64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	at := xdScanKey{sha, start / spanSize}
	last, ok := c.next[at]
	if ok = ok && start > 0 && start <= last && end > last; ok {
		delete(c.next, at)
	}
	k := xdScanKey{sha, end / spanSize}
	if _, held := c.next[k]; !held {
		if old := c.nq[c.ni]; old != (xdScanKey{}) {
			delete(c.next, old)
		}
		c.nq[c.ni], c.ni = k, (c.ni+1)%len(c.nq)
	}
	c.next[k] = end
	return ok
}
func TestBacklogProgramRingReset2655(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	keys := make([]xdProgKey, 8192)
	for i := range keys {
		at := i * 31
		keys[i] = xdProgKey{prog: sha256.Sum256(raw[at : at+4096]), frame: int32(i % 6), seg: int32(i % 3)}
	}
	a, b := newXDProgCache(16<<20), newXDProgCache(16<<20)
	rng := rand.New(rand.NewSource(2655))
	for i := 0; i < 42000; i++ {
		k := keys[rng.Intn(len(keys))]
		switch {
		case i%6011 == 0:
			stockPurge2655(a)
			b.purge()
		case i%7619 == 0:
			stockPurge2655(a)
			b.dropTagged(nil, 0)
		case i%7 == 0:
			delete(a.ghost, k)
			delete(b.ghost, k)
		default:
			stockRemember2655(a, k)
			b.remember(k)
			start := int64(rng.Intn(20))*spanSize + 4096
			end := start + int64(rng.Intn(8192)+1)
			if stockContinues2655(a, k.prog, start, end) != b.continues(k.prog, start, end) {
				t.Fatal("scan admission", i)
			}
		}
		if i%17 == 0 && (!maps.Equal(a.ghost, b.ghost) || !maps.Equal(a.next, b.next) || a.gi != b.gi || a.ni != b.ni || a.gen != b.gen) {
			t.Fatal("differential FIFO", i)
		}
	}
	// Actual native warmed ring reset kernel, matched map allocations and no decoder changes.
	for rep := 0; rep < 5; rep++ {
		var wall [2]time.Duration
		var alloc [2]uint64
		for i := 0; i < 2; i++ {
			arm := (i + rep) % 2
			c := newXDProgCache(16 << 20)
			for j, k := range keys {
				c.remember(k)
				c.continues(k.prog, int64(j)*spanSize, int64(j)*spanSize+4096)
			}
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			at := time.Now()
			for j := 0; j < 3000; j++ {
				if arm == 0 {
					stockPurge2655(c)
				} else {
					c.purge()
				}
			}
			wall[arm] = time.Since(at)
			runtime.ReadMemStats(&after)
			alloc[arm] = after.TotalAlloc - before.TotalAlloc
		}
		t.Logf("paired actual cache reset kernel rep=%d 3000 purges stock/new=%v allocation=%v", rep, wall, alloc)
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	bodies := map[string][]byte{}
	var latest []byte
	for i := 0; i < 8; i++ {
		p := bytes.Clone(raw[:1<<20])
		for j := i * 73; j < len(p); j += 16384 {
			p[j] ^= byte(i + 1)
		}
		en, e := s.PutObject("fixture", "history", p, "", nil)
		must(e)
		bodies[en.manifestUUID] = p
		latest = p
	}
	_, e = s.AuthorityMigrate(AuthPolicy{Bucket: "fixture", Apply: true, AllowDelta: true, MinSaving: .001, MinObject: 32768, MaxDepth: 1, MaxBases: 1, Candidates: 8, Workers: 2, Order: "oldest"})
	must(e)
	versions, _, e := s.ListVersions("fixture", "history")
	must(e)
	if len(versions) != 7 {
		t.Fatal(len(versions))
	}
	cred := Credentials{AccessKeyID: "LOCAL2655", SecretAccessKey: "OwnedProgramCacheReference"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
	for arm := 0; arm < 2; arm++ {
		at := time.Now()
		before := s.xdprogs.stats()
		reads := 0
		for rep := 0; rep < 2; rep++ {
			for j := 0; j <= len(versions); j++ {
				path := syncObjectPath("fixture", "history")
				wanted := latest
				if j < len(versions) {
					path += "?versionId=" + url.QueryEscape(versions[j].versionID)
					wanted = bodies[versions[j].manifestUUID]
				}
				if arm == 0 {
					stockPurge2655(s.xdprogs)
				} else {
					s.xdprogs.purge()
				}
				for _, off := range []int{0, 4096, 8192, 65536, 65536, 200000} {
					resp, got, e := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+4095)})
					must(e)
					if resp.StatusCode != http.StatusPartialContent || !bytes.Equal(got, wanted[off:off+4096]) {
						t.Fatal("signed historical range", j, off, resp.StatusCode)
					}
					reads++
				}
			}
		}
		after := s.xdprogs.stats()
		t.Logf("arm=%d actual signed current/history ranges=%d bytes=%d elapsed=%s program stats before=%+v after=%+v", arm, reads, reads*4096, time.Since(at), before, after)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
