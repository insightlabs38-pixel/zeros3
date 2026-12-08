package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA636SignedCorpus(t *testing.T) {
	root := os.Getenv("LR304_CORPUS")
	if root == "" {
		t.Skip("explicit exact release history required")
	}
	useProductionLayout(t)
	families := []struct{ name, old, new string }{
		{"curl", "curl-8.22.0.tar.gz", "curl-8.23.0.tar.gz"},
		{"nginx", "nginx-1.26.2.tar.gz", "nginx-1.26.3.tar.gz"},
		{"jq", "jq-1.8.1.tar.gz", "jq-1.8.2.tar.gz"},
	}
	if os.Getenv("MA636_REVERSE") == "1" {
		slices.Reverse(families)
	}
	for _, f := range families {
		t.Run(f.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			mustOK(t, s.CreateBucket("source"))
			old, _ := lr304OneArchive(t, s, filepath.Join(root, f.old), nil)
			tierPublishSnapshot(t, s, "source")
			curr, _ := lr304OneArchive(t, s, filepath.Join(root, f.new), old)
			s.sealSegments()
			keys := slices.Sorted(maps.Keys(curr))
			srv, signer := newTestServerAndSignerFor(t, s)
			type pair struct {
				rangeReq, wholeReq *http.Request
				want               []byte
				sum                [32]byte
				header             string
			}
			queries := make([]pair, 0, 256)
			eligible := 0
			for i := 0; i < len(keys) && len(queries) < 256; i += max(1, len(keys)/300) {
				key := keys[i]
				ent, body, e := s.GetObject("source", key)
				mustOK(t, e)
				if sha256.Sum256(body) != curr[key] {
					t.Fatal("released source digest changed")
				}
				if len(body) < 256 {
					continue
				}
				a := min(i%173+17, len(body)-192)
				p := (&url.URL{Path: "/source/" + key}).EscapedPath()
				q := pair{rangeReq: httptest.NewRequest(http.MethodGet, p, nil), wholeReq: httptest.NewRequest(http.MethodGet, p, nil), want: bytes.Clone(body[a : a+192]), sum: curr[key], header: fmt.Sprintf("bytes %d-%d/%d", a, a+191, len(body))}
				q.rangeReq.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", a, a+191))
				// Use raw escaped request target, as in the existing signed shape fixture.
				signTestRequest(t, q.rangeReq, signer, p, "", nil, time.Now(), &signOpts{extraSignedHeaders: []string{"range"}})
				signTestRequest(t, q.wholeReq, signer, p, "", nil, time.Now(), nil)
				sm, e := s.servedManifest(ent.manifestUUID, ent.manifestSHA256)
				mustOK(t, e)
				j := sm.locate(int64(a))
				if sm.start(j)+sm.length(j) > int64(a+191) {
					st := s.packSnap()
					if l, ok := packPrimary(s, st, nil, sm.sum(j), sm.length(j)); ok && l.codec == packCodecRaw && !st.spanReadable(l) {
						eligible++
					}
				}
				queries = append(queries, q)
			}
			if len(queries) < 32 {
				t.Fatal("need diverse current keys")
			}
			for _, partial := range []bool{true, false} {
				serve := func(q pair) {
					r := q.wholeReq
					if partial {
						r = q.rangeReq
					}
					w := httptest.NewRecorder()
					srv.ServeHTTP(w, r)
					if partial {
						if w.Code != 206 || w.Header().Get("Content-Range") != q.header || !bytes.Equal(w.Body.Bytes(), q.want) {
							t.Fatalf("range path %s got %d", r.URL.Path, w.Code)
						}
					} else if w.Code != 200 || sha256.Sum256(w.Body.Bytes()) != q.sum {
						t.Fatalf("whole path %s got %d", r.URL.Path, w.Code)
					}
				}
				for range 3 {
					for _, q := range queries {
						serve(q)
					}
				}
				var ns, bs, os []int64
				for range 5 {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					for range 20 {
						for _, q := range queries {
							serve(q)
						}
					}
					n := int64(20 * len(queries))
					ns = append(ns, time.Since(start).Nanoseconds()/n)
					runtime.ReadMemStats(&b)
					bs = append(bs, int64(b.TotalAlloc-a.TotalAlloc)/n)
					os = append(os, int64(b.Mallocs-a.Mallocs)/n)
				}
				slices.Sort(ns)
				slices.Sort(bs)
				slices.Sort(os)
				t.Logf("MA636 family=%s partial=%v keys=%d structuralEligible=%d ns=%v bytes=%v objects=%v", f.name, partial, len(queries), eligible, ns, bs, os)
			}
		})
	}
}
