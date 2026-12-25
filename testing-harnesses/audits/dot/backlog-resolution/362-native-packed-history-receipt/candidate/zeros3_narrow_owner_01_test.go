package main

// Exact owner test helper declarations extracted from zeros3_df143_test.go.
import (
	"bytes"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"io"
	"crypto/md5"
	"crypto/sha256"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

type df143Lab struct {
	t      *testing.T
	srv    *Server
	ts     *httptest.Server
	signer testSigner
}

func newDF143Lab(t *testing.T, store *Store) *df143Lab {
	t.Helper()
	srv, signer := newTestServerAndSignerFor(t, store)
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	l := &df143Lab{t: t, srv: srv, ts: ts, signer: signer}
	_ = doCreateBucket(t, ts.Client(), ts.URL, signer, "b")
	return l
}

func (l *df143Lab) do(method, key string, body []byte, hdr map[string]string) (int, string, http.Header) {
	l.t.Helper()
	resp := doSignedRequest(l.t, l.ts.Client(), l.ts.URL, l.signer, method, "/b/"+key, body, hdr)
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b), resp.Header
}

func (l *df143Lab) appendAt(key string, off int64, body []byte, extra map[string]string) (int, string, http.Header) {
	h := map[string]string{"x-amz-write-offset-bytes": strconv.FormatInt(off, 10)}
	for k, v := range extra {
		h[k] = v
	}
	return l.do(http.MethodPut, key, body, h)
}

func (l *df143Lab) get(key string) []byte {
	l.t.Helper()
	code, body, _ := l.do(http.MethodGet, key, nil, nil)
	if code != http.StatusOK {
		l.t.Fatalf("GET %s: %d %s", key, code, body)
	}
	return []byte(body)
}

func df143Cuts(data []byte) []int64 {
	var cuts []int64
	var off int64
	for len(data) > 0 {
		n, _, _ := cdcCut(data[:min(len(data), cdcMaxChunkSize)], 0, 0)
		if n == 0 {
			break
		}
		off, data = off+int64(n), data[n:]
		cuts = append(cuts, off)
	}
	return cuts
}

func (l *df143Lab) check(key string, want []byte) {
	l.t.Helper()
	if got := l.get(key); !bytes.Equal(got, want) {
		l.t.Fatalf("%s: content differs (%d vs %d bytes)", key, len(got), len(want))
	}
	entry, sm, err := l.srv.store.headServed("b", key)
	if err != nil {
		l.t.Fatal(err)
	}
	sum, md := sha256.Sum256(want), md5.Sum(want)
	if entry.size != int64(len(want)) || sm.man.ObjectSHA256 != hex.EncodeToString(sum[:]) || entry.etag != hex.EncodeToString(md[:]) {
		l.t.Fatalf("%s: size/sha/etag mismatch: %d %s %s", key, entry.size, sm.man.ObjectSHA256, entry.etag)
	}
	if sm, err = l.srv.store.listWhole(sm); err != nil { // a paged list (DF145) as the flat one
		l.t.Fatal(err)
	}
	cuts := df143Cuts(want)
	if len(sm.ends) < len(cuts) || !slices.Equal(sm.ends[:len(cuts)], cuts) {
		l.t.Fatalf("%s: chunks end at %v, want the cuts %v first", key, sm.ends, cuts)
	}
	if n := len(sm.ends) - len(cuts); n > appendMaxPieces+1 {
		l.t.Fatalf("%s: %d pieces after the last cut", key, n)
	}
}

func (l *df143Lab) root(key string) *objectEntry {
	l.t.Helper()
	e, _, err := l.srv.store.headServed("b", key)
	if err != nil {
		l.t.Fatal(err)
	}
	return e
}

type df143Flaky struct {
	h     http.Handler
	mu    sync.Mutex
	n     int
	lose  func(n int) bool
	after func() // runs after a lost append was applied
	old   bool   // hide the append announcement, as a server without it
	noOps bool   // hide operation receipts (DF146), as a server without them
	puts  int
}

func (f *df143Flaky) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, r)
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Method == http.MethodPut {
		f.puts++
	}
	body := rec.Body.Bytes()
	if f.old {
		body = bytes.Replace(body, []byte(`"append_write_offset":true`), []byte(`"append_other":true`), 1)
	}
	if f.noOps {
		body = bytes.Replace(body, []byte(`"operation_window_seconds"`), []byte(`"operation_other"`), 1)
	}
	if strings.HasPrefix(r.URL.Path, zeros3AppendPath) {
		if f.n++; f.lose != nil && f.lose(f.n) {
			if f.after != nil {
				f.after()
			}
			panic(http.ErrAbortHandler)
		}
	}
	for k, v := range rec.Header() {
		w.Header()[k] = v
	}
	if r.Method != http.MethodHead {
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	}
	w.WriteHeader(rec.Code)
	w.Write(body)
}
