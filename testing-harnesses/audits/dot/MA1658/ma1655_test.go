package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMA1655ExactBlockCapacity(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j1")
	df56Writer(t, true)
	old := segMinSealBytes
	segMinSealBytes = 64 << 20
	t.Cleanup(func() { segMinSealBytes = old })
	for _, n := range []int{256, 3182} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			body := []byte("durable fixed-prefix objects")
			for i := range n {
				_, e = s.PutObject("b", fmt.Sprintf("blob-%05d", i), body, "text/plain", nil)
				mustOK(t, e)
			}
			f := s.formatSnapshot()
			mustOK(t, s.nsConsolidate(true))
			mustOK(t, s.Close())
			files, e := os.ReadDir(filepath.Join(dir, segDirName))
			mustOK(t, e)
			var total int
			for _, d := range files {
				if _, _, ok := parseSegName(d.Name()); !ok || d.IsDir() {
					continue
				}
				p := filepath.Join(dir, segDirName, d.Name())
				v, e := scanSegmentFile(p)
				mustOK(t, e)
				if v.sealed || v.badHdr {
					continue
				}
				if n >= 1024 && len(v.entries) > 1024 && cap(v.entries) != len(v.entries) {
					t.Fatal("large validated list retained slack", len(v.entries), cap(v.entries))
				}
				total += len(v.entries)
			}
			if total < n || n >= 1024 && total <= 1024 {
				t.Fatal("fixture did not hit native segment", total)
			}
			u, e := txnUnitsOf(dir, f, false, nil)
			mustOK(t, e)
			if len(u) < n {
				t.Fatal("stored unit count changed")
			}
			for _, owner := range []bool{true, false} {
				if owner {
					s, e = OpenStore(dir)
				} else {
					s, e = openStore(dir, false, true)
				}
				mustOK(t, e)
				h, signer := newTestServerAndSignerFor(t, s)
				uri := fmt.Sprintf("/b/blob-%05d", n-1)
				q := httptest.NewRequest(http.MethodGet, uri, nil)
				signTestRequest(t, q, signer, uri, "", nil, time.Now(), nil)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, q)
				if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), body) {
					t.Fatal("signed reopened output", w.Code)
				}
				mustOK(t, s.Close())
			}
			t.Logf("MA1655 exact: unit_rows=%d segment_rows=%d signed=2", len(u), total)
		})
	}
}
