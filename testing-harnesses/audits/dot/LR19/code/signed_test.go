package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestLR19SignedWide(t *testing.T) {
	c := lr19Cases[1]
	s, m, p, o := lr19SetupCase(t, c)
	handler, signer := newTestServerAndSignerFor(t, s)
	server := httptest.NewServer(handler)
	defer server.Close()
	before := s.rep.rangeReads.Load()
	for i, ind := range []int{0, 1, len(o) / 2, len(o) - 1} {
		start := o[ind]
		n := int64(4096)
		if i == 2 {
			n = 65536
		}
		if i == 0 {
			s.repCache().dropRoot(m.ManifestUUID)
		}
		u := fmt.Sprintf("bytes=%d-%d", start, start+n-1)
		resp := doSignedRequest(t, server.Client(), server.URL, signer, http.MethodGet, "/b/"+c.key, nil, map[string]string{"Range": u})
		data, e := io.ReadAll(resp.Body)
		resp.Body.Close()
		if e != nil || resp.StatusCode != http.StatusPartialContent || resp.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", start, start+n-1, len(p)) || !bytes.Equal(data, p[start:start+n]) {
			t.Fatal(u, resp.Status, resp.Header, e)
		}
		t.Logf("LR19SIGNED %d %s %s %x", i, resp.Status, resp.Header.Get("Content-Range"), sha256.Sum256(data))
	}
	if s.rep.rangeReads.Load()-before != 4 {
		t.Fatal("signed ranges did not traverse the production representation reader")
	}
}
func TestLR19NativeViewUsesFullProof(t *testing.T) {
	if os.Getenv("LR19_FIXTURES") == "" {
		t.Skip("require native fixture")
	}
	c := lr19Cases[1]
	s, m, _, _ := lr19SetupCase(t, c)
	wire, e := os.ReadFile(s.repRootPath(m.ManifestUUID))
	if e != nil {
		t.Fatal(e)
	}
	a, e := unmarshalRepRoot(wire)
	if e != nil {
		t.Fatal(e)
	}
	b, e := unmarshalRepRootView(bytes.Clone(wire), true)
	if e != nil {
		t.Fatal(e)
	}
	if b.readOnlyDesc == nil || b.ObjSHA != a.ObjSHA || b.Rep != a.Rep || b.ObjSize != a.ObjSize {
		t.Fatal("compact native header")
	}
	for id, v := range a.Descs {
		at, ok := b.readOnlyDesc.offset(id)
		if !ok {
			t.Fatal("missing digest")
		}
		d, _, e := parseRepDesc(b.readOnlyDesc.body[at:])
		if e != nil || d.Size != v.Size || !bytes.Equal(d.appendTo(nil), v.appendTo(nil)) {
			t.Fatal("changed exact descriptor", e)
		}
	}
	if _, e := b.marshal(); e == nil {
		t.Fatal("an in-memory request view must not publish new bytes")
	}
	// Normal short-read and checksum refusal contract, not any crafted payload.
	if _, e := unmarshalRepRootView(wire[:len(wire)-1], true); e == nil {
		t.Fatal("short native artifact must not be admitted")
	}
}
