package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func TestMA4510PublishExistingConcat(t *testing.T) {
	d := os.Getenv("MA4494_FILES")
	tr, e := os.Open(os.Getenv("MA4494_TRACE"))
	ok4494(t, e)
	defer tr.Close()
	spans := map[string][]ma4494Span{}
	q := bufio.NewScanner(tr)
	for q.Scan() {
		var f ma4494Span
		ok4494(t, json.Unmarshal(q.Bytes(), &f))
		spans[f.Variant] = append(spans[f.Variant], f)
	}
	ok4494(t, q.Err())
	path, e := os.MkdirTemp(os.Getenv("MA4510_PHYS_ROOT"), "native-concat-")
	ok4494(t, e)
	defer os.RemoveAll(path)
	s, e := OpenStore(path)
	ok4494(t, e)
	auth := Credentials{AccessKeyID: "MA4510", SecretAccessKey: "test-only"}
	init := func(s *Store) (*httptest.Server, syncClientConfig) {
		h := httptest.NewServer(NewServer(s, auth, "us-east-1"))
		return h, syncClientConfig{Endpoint: h.URL, Bucket: "b", Creds: auth, Region: "us-east-1", HTTPClient: h.Client()}
	}
	h, c := init(s)
	ok4494(t, s.CreateBucket("b"))
	var names = []string{"base", "append-tail"}
	evidence := map[string][]byte{}
	for _, n := range names {
		b, e := os.ReadFile(filepath.Join(d, n+".vortex"))
		ok4494(t, e)
		evidence[n] = b
		res, p, e := c.signAndDo(t.Context(), http.MethodPut, "/b/"+n+".vortex", b, nil)
		ok4494(t, e)
		if res.StatusCode != 200 {
			t.Fatal("put", res.StatusCode, string(p))
		}
		rr := spans[n]
		if len(rr) != 128 {
			t.Fatal("missing verified field extents", n, len(rr))
		}
		sort.Slice(rr, func(i, j int) bool { return rr[i].Leaf[0][0] < rr[j].Leaf[0][0] })
		ro := &repObject{Kind: repKindConcat, Size: int64(len(b))}
		pack := s.newPackSink(ro.Size)
		pack.flushMin = 1
		pack.hold = true
		var off int64
		func() {
			defer pack.Abort()
			add := func(a, z int64) {
				if a == z {
					return
				}
				if a < 0 || z < a || z > int64(len(b)) {
					t.Fatal("frame limits", a, z)
				}
				r := b[a:z]
				id := sha256.Sum256(r)
				ok4494(t, pack.Put(id, r))
				ro.Members = append(ro.Members, repMember{Role: repStored, SHA: id, Size: z - a})
			}
			for _, row := range rr {
				a, z := row.Leaf[0][0], row.Leaf[0][1]
				if fmt.Sprintf("%x", sha256.Sum256(b[a:z])) != row.Shas[0] {
					t.Fatal("leaf evidence differs", n, row.Col)
				}
				add(off, a)
				for i := a; i < z; i += 4096 {
					add(i, min(i+4096, z))
				}
				off = z
			}
			add(off, int64(len(b)))
			wire, e := ro.marshal()
			ok4494(t, e)
			id := sha256.Sum256(wire)
			ok4494(t, pack.Put(id, wire))
			ok4494(t, pack.Flush())
			_, m, e := s.HeadObject("b", n+".vortex")
			ok4494(t, e)
			root := &repRoot{ManifestUUID: m.ManifestUUID, ObjSHA: sha256.Sum256(b), ObjSize: ro.Size, Rep: id}
			closure, e := s.repClosureOf(root)
			ok4494(t, e)
			if len(closure.chunks) < 128 {
				t.Fatal("small closure", len(closure.chunks))
			}
			ok4494(t, s.publishRepRoot(root))
		}()
	}
	h.Close()
	ok4494(t, s.Close())
	s, e = OpenStore(path)
	ok4494(t, e)
	defer s.Close()
	s.setRepMode(repModePrefer)
	s.SetWindowCache(0)
	h, c = init(s)
	defer h.Close()
	var count int64
	snapshots := s.rep.rangeReads.Load()
	fall := s.rep.fallbacks.Load()
	for _, n := range names {
		key := "/b/" + n + ".vortex"
		b := evidence[n]
		for _, r := range spans[n] {
			a, z := r.Leaf[0][0], r.Leaf[0][1]
			for _, lim := range []int64{a + 64, z} {
				res, got, e := c.signAndDo(t.Context(), http.MethodGet, key, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", a, lim-1)})
				ok4494(t, e)
				if res.StatusCode != 206 || !bytes.Equal(got, b[a:lim]) {
					t.Fatal("signed reopen", n, a, lim, res.StatusCode)
				}
				count++
			}
		}
		whole, out, e := c.signAndDo(t.Context(), http.MethodGet, key, nil, nil)
		ok4494(t, e)
		if whole.StatusCode != 200 || !bytes.Equal(out, b) {
			t.Fatal("signed whole after reopen")
		}
	}
	if s.rep.rangeReads.Load()-snapshots != count || s.rep.fallbacks.Load() != fall {
		t.Fatal("native fallback or incomplete", count, s.rep.rangeReads.Load()-snapshots, s.rep.fallbacks.Load()-fall)
	}
	proof, e := s.Verify(true)
	ok4494(t, e)
	if !proof.OK() {
		t.Fatal("deep root verify", proof.Issues)
	}
	t.Logf("MA4510 signed_native=%d whole=2 no_fallback=true deep=true", count)
}
