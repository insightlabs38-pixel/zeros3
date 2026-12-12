package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
)

func TestMA2047RecordActualPackedDemandGeometry(t *testing.T) {
	r := newDF22Remote(t)
	oldCap, oldMem := remoteDiskCacheBytes, remoteCacheBytes
	defer func() { remoteDiskCacheBytes, remoteCacheBytes = oldCap, oldMem; ma2047DemandTrace.Store(nil) }()
	remoteDiskCacheBytes, remoteCacheBytes = 0, 1<<20
	for _, lane := range []string{"curl", "zstd"} {
		dir, _, older := lr642Seed(t, lane)
		df22Init(t, dir, r, "page-geometry-"+lane)
		out, e := tierRebalance(dir, rebalanceOptions{Apply: true, Offload: true, Compress: true, TargetBytes: 512 << 10})
		if e != nil || out.Offload == nil || out.Offload.Packs < 2 {
			t.Fatalf("remote fixture %v %+v", e, out)
		}
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		var keys []string
		for k, b := range older {
			if len(b) > 512<<10 {
				keys = append(keys, k)
			}
		}
		slices.Sort(keys)
		keys = keys[:min(5, len(keys))]
		if len(keys) < 3 {
			t.Fatal("need real old archive members")
		}
		for _, k := range keys {
			h := historyFor(t, s, "b", k)
			if len(h) < 2 {
				t.Fatal("need old retained history")
			}
			if _, _, e = s.RestoreObjectVersion("b", k, h[0].versionID); e != nil {
				t.Fatal(e)
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		for _, pattern := range []struct {
			name    string
			size, n int
		}{{"sparse", 4096, 20}, {"clustered", 64 << 10, 18}, {"whole", 0, 5}} {
			closeRemoteStore(dir)
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			rs, e := remoteStoreFor(dir)
			if e != nil {
				t.Fatal(e)
			}
			f, sig := newTestServerAndSignerFor(t, s)
			front := httptest.NewServer(f)
			var mu sync.Mutex
			objects := map[string]int{}
			var index, events int
			hook := func(name string, size, offset int64, length int) {
				mu.Lock()
				defer mu.Unlock()
				id, ok := objects[name]
				if !ok {
					id = len(objects)
					objects[name] = id
				}
				events++
				t.Logf("MA2047 extent family=%s pattern=%s request=%d object=%d object_size=%d offset=%d length=%d",
					lane, pattern.name, index, id, size, offset, length)
			}
			before := rs.snapshot()
			ma2047DemandTrace.Store(&hook)
			for i := range pattern.n {
				mu.Lock()
				index = i
				mu.Unlock()
				k := keys[i%len(keys)]
				check := older[k]
				h := map[string]string{}
				expected := http.StatusOK
				if pattern.size > 0 {
					var off int
					if pattern.name == "sparse" {
						off = (i*131253 + 4099) % (len(check) - pattern.size)
					} else {
						off = (i / len(keys)) * pattern.size
					}
					expected = http.StatusPartialContent
					h["Range"] = fmt.Sprintf("bytes=%d-%d", off, off+pattern.size-1)
					check = check[off : off+pattern.size]
				}
				re := doSignedRequest(t, front.Client(), front.URL, sig, http.MethodGet, "/b/"+k, nil, h)
				got, e := io.ReadAll(re.Body)
				re.Body.Close()
				if e != nil || re.StatusCode != expected || !bytes.Equal(got, check) {
					t.Fatalf("signed %s/%s %d %v", lane, pattern.name, re.StatusCode, e)
				}
			}
			df80Idle(t, rs)
			ma2047DemandTrace.Store(nil)
			status := rs.snapshot()
			if events == 0 || status.GetBytes == before.GetBytes {
				t.Fatal("fixture did not exercise real packed remote demand")
			}
			front.Close()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			closeRemoteStore(dir)
			t.Logf("MA2047 row family=%s pattern=%s requests=%d extents=%d native_gets=%d native_wire=%d", lane, pattern.name, pattern.n, events, status.Gets-before.Gets, status.GetBytes-before.GetBytes)
		}
	}
}
