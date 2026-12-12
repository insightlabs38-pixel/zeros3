//go:build linux

package main

import (
	"archive/tar"
	"bytes"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestMA1897BenignRepresentationPublicationBoundary(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("MA1897_CORPUS"))
	mustOK(t, e)
	defer func() { ma1897Mode = 0; ma1897AfterRoster = nil }()
	for _, tree := range []string{"initially-empty", "already-present"} {
		for mode := range 3 {
			t.Run(fmt.Sprintf("%s/%d", tree, mode), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				mustOK(t, e)
				defer s.Close()
				s.setRepMode(repModeOff)
				mustOK(t, s.CreateBucket("b"))
				for i := range 70 {
					b := make([]byte, 1024)
					binary.LittleEndian.PutUint64(b, uint64(i))
					_, e := s.PutObject("b", fmt.Sprintf("flat-%d", i), b, "application/octet-stream", nil)
					mustOK(t, e)
				}
				data := ma1892FixtureTar(t, source, 2)
				for _, k := range []string{"known.tar", "touch.tar"} {
					_, e := s.PutObject("b", k, data, "application/x-tar", nil)
					mustOK(t, e)
				}
				_, late := repManifestOf(t, s, "b", "touch.tar")
				if tree == "already-present" {
					_, known := repManifestOf(t, s, "b", "known.tar")
					mustOK(t, s.repBuild(known))
				}
				rootsBefore, e := s.repRootFiles()
				mustOK(t, e)
				ma1897Mode = mode
				hookCount := 0
				ma1897AfterRoster = func() {
					hookCount++
					mustOK(t, s.repBuild(late))
				}
				got, e := s.Verify(true)
				mustOK(t, e)
				ma1897AfterRoster = nil
				if !got.OK() || hookCount != 1 {
					t.Fatal("verify sequences", got, hookCount)
				}
				want := len(rootsBefore) + 1
				if mode == 1 {
					want--
				}
				if got.RepresentationsVerified != want {
					t.Fatalf("root publication boundary mismatch: mode=%d got=%d want=%d", mode, got.RepresentationsVerified, want)
				}
				h, sig := newTestServerAndSignerFor(t, s)
				q := httptest.NewRequest(http.MethodGet, "/b/touch.tar", nil)
				q.Header.Set("Range", "bytes=1111-5206")
				signTestRequest(t, q, sig, "/b/touch.tar", "", nil, time.Now(), nil)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, q)
				if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), data[1111:5207]) {
					t.Fatal("optional publication changed signed response")
				}
				t.Logf("MA1897 row tree=%s mode=%d counted_before=%d verified=%d opens=%d", tree, mode, got.RepresentationRoots, got.RepresentationsVerified, ma1897Opens.Load())
				ma1897Opens.Store(0)
			})
		}
	}
}
func ma1892FixtureTar(t *testing.T, source []byte, n int) []byte {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for i := range n {
		width := 320 << 10
		off := (i * 313579) % (len(source) - width)
		d := source[off : off+width]
		mustOK(t, w.WriteHeader(&tar.Header{Name: fmt.Sprintf("member-%05d.txt", i), Size: int64(width), Mode: 0644}))
		_, e := w.Write(d)
		mustOK(t, e)
	}
	mustOK(t, w.Close())
	return b.Bytes()
}
