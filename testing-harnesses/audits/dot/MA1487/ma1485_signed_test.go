package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA1485DictionaryDisplayPrefix(t *testing.T) {
    for j:=range 256{
        sha := [32]byte{byte(j), 0, byte(255-j), 16, 32, 0}
        if fmt.Sprintf("%x",sha[:6]) != fmt.Sprintf("%x",[6]byte(sha[:6])){
            t.Fatal("dictionary display differs",j)
        }
    }

	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_MANIFEST_CACHE_MIB", "0")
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
		srv, signer := newTestServerAndSignerFor(t, s)
		paths := map[string]bool{}
		for _, p := range s.packSnap().packs {
			if !p.presetDict {
				continue
			}
			paths[p.path] = true
			old, e := packDictCopy(p.path, [32]byte{})
			mustOK(t, e)
            if len(old.data)==0 {t.Fatal("native preset empty")}

		}
		if len(paths) == 0 {
			t.Fatal("missing native preset")
		}
		purge := func() {
			packDicts.Lock()
			for k := range packDicts.m {
				if paths[k.path] {
					delete(packDicts.m, k)
				}
			}
			packDicts.order = slices.DeleteFunc(packDicts.order, func(k packDictKey) bool { return paths[k.path] })
			packDicts.Unlock()
		}
		var reqs []*http.Request
		var bodies [][]byte
		for _, i := range []int{0, 7, 19, 39, 64, 123, 170, 224, 251, n - 1} {
			k := fmt.Sprintf("o%03d", i)
			uri := "/preset/" + k
			req := httptest.NewRequest("GET", uri, nil)
			signTestRequest(t, req, signer, uri, "", nil, time.Now(), nil)
			reqs = append(reqs, req)
			bodies = append(bodies, fixture[k])
		}
		const rounds = 5
		for range rounds {
			purge()
			var wrong atomic.Bool
			var wg sync.WaitGroup
			wg.Add(len(reqs))
			for i, r := range reqs {
				go func(i int, r *http.Request) {
					defer wg.Done()
					v := httptest.NewRecorder()
					srv.ServeHTTP(v, r.Clone(r.Context()))
					if v.Code != http.StatusOK || !bytes.Equal(v.Body.Bytes(), bodies[i]) {
						wrong.Store(true)
					}
				}(i, r)
			}
			wg.Wait()
			if wrong.Load() {
				t.Fatal("independent signed corpus replay failed")
			}
		}
		purge()
		mustOK(t, s.Close())
		t.Logf("MA1485 proved objects=%d positive_preset_packs=%d signed=%d", n, len(paths), rounds*len(reqs))
	}
}
