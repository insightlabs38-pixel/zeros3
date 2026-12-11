package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA1470DictionaryScanAllocation(t *testing.T) {
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_MANIFEST_CACHE_MIB", "16")
	defer func() { ma1470DictRead = nil; ma1470ParsedManifest = nil }()
	for _, n := range []int{400, 1536} {
		root := t.TempDir()
		src, e := OpenStore(root)
		mustOK(t, e)
		mustOK(t, src.CreateBucket("preset"))
		fixture := df47SmallObjects(n)
		for i := 0; i < n; i++ {
			k := fmt.Sprintf("o%03d", i)
			_, e = src.PutObject("preset", k, fixture[k], "application/json", nil)
			mustOK(t, e)
		}
		src.sealSegments()
		mustOK(t, src.Close())
		_, e = repackStore(root, repackOptions{Compress: true, Recompress: true, MaxLivePercent: 100, TargetBytes: 64 << 20})
		mustOK(t, e)
		s, e := OpenStore(root)
		mustOK(t, e)
		defer s.Close()
		srv, signer := newTestServerAndSignerFor(t, s)
		paths := map[string]bool{}
		for _, p := range s.packSnap().packs {
			if p.presetDict {
				paths[p.path] = true
			}
		}
		if len(paths) == 0 {
			t.Fatal("fixture did not generate a paid native preset")
		}
		purgeDict := func() {
			packDicts.Lock()
			for p := range packDicts.m {
				if paths[p.path] {
					delete(packDicts.m, p)
				}
			}
			packDicts.order = slices.DeleteFunc(packDicts.order, func(p packDictKey) bool { return paths[p.path] })
			packDicts.Unlock()
		}
		request := func(key string) {
			uri := "/preset/" + key
			r := httptest.NewRequest("GET", uri, nil)
			signTestRequest(t, r, signer, uri, "", nil, time.Now(), nil)
			w := httptest.NewRecorder()
			srv.ServeHTTP(w, r)
			if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), fixture[key]) {
				t.Fatal("signed native GET did not match", n, key, w.Code)
			}
		}
		var keys []string
		for _, i := range []int{0, 7, 19, 27, 39, 64, 79, 123, 131, 170, 181, 224, 251, 279, 333, n - 1} {
			key := fmt.Sprintf("o%03d", i)
			purgeDict()
			s.mcache.purge()
			touched := 0
			ma1470DictRead = func(p, k int) {
				if p == 1 {
					touched += k
				}
			}
			request(key)
			if touched > 0 {
				keys = append(keys, key)
			}
		}
		if len(keys) < 6 {
			t.Fatal("could not identify relevant dictionary reads", len(keys))
		}
		for pair := 0; pair < 5; pair++ {
			for j := 0; j < 2; j++ {
				arm := (pair + j) % 2
				ma1470ReuseScan = arm == 1
				const mode = 0
				coldManifest, coldDict := mode&1 == 0, mode&2 == 0
				ma1470DictRead = nil
				ma1470ParsedManifest = nil
				for _, k := range keys {
					request(k)
				}
				manifests := 0
				var reads, bytesRead [2]int
				ma1470DictRead = func(part, k int) { reads[part]++; bytesRead[part] += k }
				ma1470ParsedManifest = func() { manifests++ }
				var pre, post runtime.MemStats
				runtime.ReadMemStats(&pre)
				start := time.Now()
				for r := 0; r < 4; r++ {
					for _, k := range keys {
						if coldManifest {
							s.mcache.purge()
						}
						if coldDict {
							purgeDict()
						}
						request(k)
					}
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&post)
				ma1470DictRead = nil
				ma1470ParsedManifest = nil
				count := 4 * len(keys)
				if coldManifest && manifests != count || !coldManifest && manifests != 0 {
					t.Fatal("manifest control differs", mode, manifests, count)
				}
				if coldDict && reads[1] != count || !coldDict && reads[1] != 0 {
					t.Fatal("dictionary control differs", mode, reads, count)
				}
				t.Logf("MA1470 pair=%d n=%d arm=%d requests=%d manifests=%d index_reads=%d index_bytes=%d dict_reads=%d dict_bytes=%d ns=%d alloc=%d allocations=%d",
					pair, n, arm, count, manifests, reads[0], bytesRead[0], reads[1], bytesRead[1], elapsed.Nanoseconds(), post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs)
			}
		}
		purgeDict()
	}
}
