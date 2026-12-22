package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
)

func TestBacklogF49CrossRevision(t *testing.T) {
	dir := os.Getenv("ZEROS3_F49_COMPAT_DIR")
	mode := os.Getenv("ZEROS3_F49_COMPAT_MODE")
	if dir == "" || (mode != "write" && mode != "read") {
		t.Fatal("explicit scratch directory and mode required")
	}
	store, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	srv, signer := newTestServerAndSignerFor(t, store)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	req := func(method, path string, b []byte, headers map[string]string) (int, []byte) {
		resp := doSignedRequest(t, ts.Client(), ts.URL, signer, method, path, b, headers)
		defer resp.Body.Close()
		data, e := io.ReadAll(resp.Body)
		if e != nil {
			t.Fatal(e)
		}
		return resp.StatusCode, data
	}
	if mode == "write" {
		_ = doCreateBucket(t, ts.Client(), ts.URL, signer, "b")
		code, b := doSyncRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, zeros3SyncInfoPath, nil)
		var cap map[string]any
		if code != http.StatusOK || json.Unmarshal(b, &cap) != nil || cap["append_write_offset"] != true {
			t.Fatal("explicit capability not advertised")
		}
	}
	r := rand.New(rand.NewSource(49053))
	var want []byte
	for i := 0; i < 48; i++ {
		n := []int{13, 4096, 97, 65536, 170, 300000}[i%6]
		b := make([]byte, n)
		r.Read(b)
		if mode == "write" {
			c, _ := req(http.MethodPut, "/b/cross", b, map[string]string{"x-amz-write-offset-bytes": strconv.Itoa(len(want))})
			if c != http.StatusOK {
				t.Fatalf("ordinary append %d status %d", i, c)
			}
		}
		want = append(want, b...)
	}
	c, b := req(http.MethodGet, "/b/cross", nil, nil)
	if c != http.StatusOK || !bytes.Equal(b, want) {
		t.Fatal("whole differs")
	}
	for _, off := range []int{0, 17, 65535, len(want) / 2, len(want) - 273} {
		end := min(off+273, len(want))
		c, b = req(http.MethodGet, "/b/cross", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, end-1)})
		if c != http.StatusPartialContent || !bytes.Equal(b, want[off:end]) {
			t.Fatal("range differs")
		}
	}
	if hist := store.tHist("b", "cross"); len(hist) != 0 {
		t.Fatalf("unexpected history count %d", len(hist))
	}
	rep, err := store.Verify(true)
	if err != nil || !rep.OK() {
		t.Fatalf("deep verification failed: %v", err)
	}
	t.Logf("mode=%s exact bytes=%d sha256=%x", mode, len(want), sha256.Sum256(want))
}
