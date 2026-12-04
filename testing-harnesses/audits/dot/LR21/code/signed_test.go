package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestLR21SignedRetained(t *testing.T) {
	l := newRepLab(t, repModePrefer)
	p := lr21Synthetic(t, 1, "rotate")
	for i, raw := range p {
		l.put(fmt.Sprintf("r%03d", i), raw)
	}
	keep := len(p) - 3
	for i := range keep {
		key := fmt.Sprintf("r%03d", i)
		if e := l.s.DeleteObject("b", key); e != nil {
			t.Fatal(e)
		}
		delete(l.want, key)
	}
	l.offline(func() {
		zero := 0
		for i := range keep {
			key := fmt.Sprintf("r%03d", i)
			if _, e := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", Key: key, KeepLast: &zero}, true); e != nil {
				t.Fatal(e)
			}
		}
		if g, e := gcCollect(l.dir, true); e != nil || !g.LiveSetOK {
			t.Fatalf("post-prune GC: %+v %v", g, e)
		}
	})
	l.exact("retained representation")
	server, signer := newTestServerAndSignerFor(t, l.s)
	var picked atomic.Int64
	server.researchReplay = func(_ context.Context, _, _ string, m *servedManifest) (objectReader, error) {
		man := m.manifest()
		r, e := l.s.repOpenReader(man, byteRange{start: 0, end: man.TotalLength - 1})
		if r != nil && e == nil {
			picked.Add(1)
		}
		return r, e
	}
	ts := httptest.NewServer(server)
	defer ts.Close()
	for i := keep; i < len(p); i++ {
		url := fmt.Sprintf("/b/r%03d", i)
		r := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, url, nil, nil)
		data, e := io.ReadAll(r.Body)
		r.Body.Close()
		if r.StatusCode != 200 || e != nil || !bytes.Equal(data, p[i]) || r.Header.Get("Content-Length") != fmt.Sprint(len(p[i])) {
			t.Fatalf("signed retained mismatch: %d %v bytes=%d", r.StatusCode, e, len(data))
		}
		t.Logf("LR21SIGNED key=%s len=%d sha=%x", url, len(data), sha256.Sum256(data))
	}
	if picked.Load() != int64(len(p)-keep) {
		t.Fatalf("actual forced rep routes=%d want %d", picked.Load(), len(p)-keep)
	}
	r := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b/r000", nil, nil)
	r.Body.Close()
	if r.StatusCode != http.StatusNotFound {
		t.Fatalf("recently pruned object still served: %d", r.StatusCode)
	}
}
