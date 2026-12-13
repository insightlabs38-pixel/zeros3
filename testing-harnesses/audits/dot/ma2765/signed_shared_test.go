package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Confirm that a real read-only S3 view keeps correct bytes as
// revisions of authority records arrive via a separate writer handle.
func TestMA2765SignedSharedRefresh(t *testing.T) {
	source := os.Getenv("MA2765_FIXTURE")
	if source == "" {
		t.Skip("requires MA2761 frozen short-pin fixture")
	}
	b9Grouped(t, 16<<10)
	dir := filepath.Join(t.TempDir(), "store")
	mustOK(t, exec.Command("cp", "-a", source, dir).Run())
	w, e := OpenStore(dir)
	mustOK(t, e)
	defer w.Close()
	rd, e := OpenStoreShared(dir)
	mustOK(t, e)
	defer rd.Close()
	server, signer := newTestServerAndSignerFor(t, rd)
	initial := len(b9Groups(t, dir))
	for j := 0; j < 96; j++ {
		i := (j * 37) % ma2761N
		key, data := ma2761Key(i), ma2761Body(i)
		sha := sha256.Sum256(data)
		record, e := w.authLoad(sha)
		mustOK(t, e)
		if record == nil {
			t.Fatal("missing real short-object record", key)
		}
		mustOK(t, rd.agRefresh())
		next := *record
		next.Gen++
		mustOK(t, w.authPublish(&next))
		for k, r := range [][2]int{{0, 63}, {3, 30}, {59, 63}} {
			req, p, q := mustAuthTestRequest("GET", "/b/"+key, nil)
			status := http.StatusOK
			if k != 0 {
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", r[0], r[1]))
				status = http.StatusPartialContent
			}
			signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
			resp := httptest.NewRecorder()
			server.ServeHTTP(resp, req)
			if resp.Code != status || !bytes.Equal(resp.Body.Bytes(), data[r[0]:r[1]+1]) {
				t.Fatalf("signed response differs for %s %v: %d", key, r, resp.Code)
			}
		}
		observed, e := rd.authLoad(sha)
		mustOK(t, e)
		if observed == nil || observed.Gen != next.Gen {
			t.Fatal("shared reader failed to observe published record", key, next.Gen)
		}
	}
	if len(b9Groups(t, dir)) <= initial {
		t.Fatal("no seal/next-group transition")
	}
	mustOK(t, rd.Close())
	mustOK(t, w.Close())
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	vr, e := re.Verify(true)
	mustOK(t, e)
	if !vr.OK() {
		t.Fatal("reopened deep verification", vr.Issues)
	}
	for j := 0; j < ma2761N; j++ {
		_, data, e := re.GetObject("b", ma2761Key(j))
		if e != nil || !bytes.Equal(data, ma2761Body(j)) {
			t.Fatal("reopened body differs", j, e)
		}
	}
	t.Log("MA2765: 288 exact signed responses, 96 observed new records, exact 1536 reopened objects")
}
