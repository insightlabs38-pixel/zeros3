package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func ok4528(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestMA4528FIFOAndQueue(t *testing.T) {
	c := newRepReadCache(2500)
	root := func(id string) *repRoot { return &repRoot{ManifestUUID: id} }
	old, next := repFileSignature{ino: 1}, repFileSignature{ino: 2}
	for _, id := range []string{"a", "b", "c"} {
		c.putRoot(root(id), 3, old)
	}
	c.putRoot(root("a"), 3, next)
	for _, id := range []string{"d", "e"} {
		c.putRoot(root(id), 3, old)
	}
	aAlive := c.getRoot("a", next) != nil
	bAlive := c.getRoot("b", old) != nil
	if aAlive != ma4528Candidate || bAlive == ma4528Candidate || c.getRoot("a", old) != nil {
		t.Fatal("unexpected FIFO generations", aAlive, bAlive)
	}
	c = newRepReadCache(1 << 20)
	for i := 0; i < 8192; i++ {
		u := fmt.Sprintf("round-%04d", i)
		r := root(u)
		c.putRoot(r, 3, old)
		c.dropRoot(u)
	}
	q := len(c.order)
	if len(c.roots) != 0 || c.cost != 0 || (ma4528Candidate && q >= 128) || (!ma4528Candidate && q != 8192) {
		t.Fatal("orphan FIFO slots", q, len(c.roots), c.cost)
	}
	for i := 0; i < 1024; i++ {
		c.putRoot(root("same"), 3, old)
	}
	duplicates := len(c.order)
	if ma4528Candidate && duplicates != q+1 || !ma4528Candidate && duplicates != q+1024 {
		t.Fatal("same-signature loads", q, duplicates)
	}
	c.purge()
	if len(c.order) != 0 || len(c.roots) != 0 || c.cost != 0 {
		t.Fatal("purge mismatch")
	}
	t.Logf("MA4528 model newer_alive=%t old_neighbor_alive=%t churn_slots=%d repeat_slots=%d", aAlive, bAlive, q, duplicates)
}
func TestMA4528RealRootReplacement(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	ok4528(t, e)
	defer s.Close()
	auth := Credentials{AccessKeyID: "MA4528", SecretAccessKey: "test-only"}
	h := httptest.NewServer(NewServer(s, auth, "us-east-1"))
	defer h.Close()
	c := syncClientConfig{Endpoint: h.URL, Bucket: "b", Creds: auth, Region: "us-east-1", HTTPClient: h.Client()}
	ok4528(t, s.CreateBucket("b"))
	raw := make([]byte, 320<<10)
	for i := range raw {
		raw[i] = byte(i*29 + i/71 + i/4097)
	}
	u := "/b/a.bin"
	st, p, e := c.signAndDo(t.Context(), http.MethodPut, u, raw, nil)
	ok4528(t, e)
	if st.StatusCode != 200 {
		t.Fatal("put", st.StatusCode, string(p))
	}
	_, m, e := s.HeadObject("b", "a.bin")
	ok4528(t, e)
	var roots [2]*repRoot
	for i, k := range []int{16 << 10, 20 << 10} {
		r := &repObject{Kind: repKindConcat, Size: int64(len(raw))}
		p := s.newPackSink(r.Size)
		p.hold = true
		p.flushMin = 1
		func() {
			defer p.Abort()
			for o := 0; o < len(raw); o += k {
				b := raw[o:min(o+k, len(raw))]
				x := sha256.Sum256(b)
				ok4528(t, p.Put(x, b))
				r.Members = append(r.Members, repMember{Role: repStored, Size: int64(len(b)), SHA: x})
			}
			w, e := r.marshal()
			ok4528(t, e)
			id := sha256.Sum256(w)
			ok4528(t, p.Put(id, w))
			ok4528(t, p.Flush())
			roots[i] = &repRoot{ManifestUUID: m.ManifestUUID, ObjSHA: sha256.Sum256(raw), ObjSize: int64(len(raw)), Rep: id}
		}()
	}
	cache := newRepReadCache(8 << 20)
	s.rep.rc.Store(cache)
	s.setRepMode(repModePrefer)
	s.SetWindowCache(0)
	const count = 252
	before := s.rep.rangeReads.Load()
	for i := 0; i < count; i++ {
		r := roots[i&1]
		ok4528(t, s.publishRepRoot(r))
		o := i * 1097 % (len(raw) - 63)
		st, p, e := c.signAndDo(t.Context(), http.MethodGet, u, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", o, o+63)})
		ok4528(t, e)
		if st.StatusCode != 206 || !bytes.Equal(p, raw[o:o+64]) {
			t.Fatal("replacement read", i, st.StatusCode)
		}
		cache.mu.Lock()
		actual := cache.roots[m.ManifestUUID].root
		cache.mu.Unlock()
		if actual == nil || actual.Rep != r.Rep {
			t.Fatal("root did not update", i)
		}
	}
	if s.rep.rangeReads.Load()-before != count {
		t.Fatal("native fallback")
	}
	cache.mu.Lock()
	q := len(cache.order)
	r := len(cache.roots)
	charge := cache.cost
	cache.mu.Unlock()
	if r != 1 || charge > cache.max/4 || ma4528Candidate && q > 132 || !ma4528Candidate && q < count {
		t.Fatal("actual FIFO", q, r, charge)
	}
	v, e := s.Verify(true)
	ok4528(t, e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("MA4528 published=%d signed_exact=%d resident=%d queued=%d charged=%d", count, count, r, q, charge)
}
