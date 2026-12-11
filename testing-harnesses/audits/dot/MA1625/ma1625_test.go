package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma1625Verify(t *testing.T, s *Store, key string, body []byte) {
	t.Helper()
	h, signer := newTestServerAndSignerFor(t, s)
	uri := "/b/" + key
	off := len(body) / 2
	q := httptest.NewRequest(http.MethodGet, uri, nil)
	q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+4095))
	signTestRequest(t, q, signer, uri, "", nil, time.Now(), nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, q)
	if w.Code != http.StatusPartialContent || !bytes.Equal(w.Body.Bytes(), body[off:off+4096]) {
		t.Fatalf("signed range %s: %d, length %d", key, w.Code, w.Body.Len())
	}
}

// Partition controls both the 64 KiB boundary and the transaction publication mode.
func TestMA1625ManifestFilePublication(t *testing.T) {
	src := ma1624SmallCut(t, 117911)
	small, large := bytes.Repeat(src, 32), bytes.Repeat(src, 1862)
	for _, txn := range []bool{false, true} {
		for _, compact := range []bool{false, true} {
			for _, big := range []bool{false, true} {
				t.Run(fmt.Sprintf("txn=%v/compact=%v/file=%v", txn, compact, big), func(t *testing.T) {
					df56Writer(t, txn)
					s, e := OpenStore(t.TempDir())
					mustOK(t, e)
					dir := s.root
					if !s.segmentsEnabled() || s.txnOn() != txn {
						t.Fatal("publication fixture configured incorrectly", s.txnOn())
					}
					s.writeBinaryManifests, s.writeCompactManifests = compact, compact
					mustOK(t, s.CreateBucket("b"))
					body := small
					if big {
						body = large
					}
					h, signer := newTestServerAndSignerFor(t, s)
					q := httptest.NewRequest(http.MethodPut, "/b/src", bytes.NewReader(body))
					q.Header.Set("Content-Type", "application/octet-stream")
					signTestRequest(t, q, signer, "/b/src", "", body, time.Now(), nil)
					w := httptest.NewRecorder()
					h.ServeHTTP(w, q)
					if w.Code != http.StatusOK {
						t.Fatal("signed put", w.Code, w.Body.String())
					}
					obj, man, e := s.HeadObject("b", "src")
					mustOK(t, e)
					raw, e := s.loadManifestBytes(man.ManifestUUID, obj.manifestSHA256)
					mustOK(t, e)
					_, st := os.Stat(filepath.Join(dir, "manifests", man.ManifestUUID+".json"))
					if (len(raw) > segInlineManifestMax) != big || (st == nil) != big || sha256.Sum256(raw) != obj.manifestSHA256 || isBinaryManifest(raw) != compact {
						t.Fatal("manifest shape/seal", len(raw), st, man.TotalLength)
					}
					checks := []string{"src"}
					// This exercises the normal signed COPY path, including the unchanged
					// availability loop, plus destination encoding and journal publication.
					for round := range 5 {
						key := fmt.Sprintf("copy-%d", round)
						copyReq := httptest.NewRequest(http.MethodPut, "/b/"+key, nil)
						copyReq.Header.Set("X-Amz-Copy-Source", "/b/src")
						signTestRequest(t, copyReq, signer, "/b/"+key, "", nil, time.Now(), nil)
						rec := httptest.NewRecorder()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						c := ma1624CPU(t)
						h.ServeHTTP(rec, copyReq)
						ns := ma1624CPU(t) - c
						runtime.ReadMemStats(&b)
						if rec.Code != http.StatusOK {
							t.Fatal("signed copy", rec.Code, rec.Body.String())
						}
						t.Logf("MA1625 copy txn=%v compact=%v file=%v round=%d bytes=%d alloc=%d count=%d cpu_ns=%d", txn, compact, big, round, len(raw), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, ns)
						checks = append(checks, key)
					}
					mustOK(t, s.Close())
					s, e = OpenStore(dir)
					mustOK(t, e)
					defer s.Close()
					for _, key := range checks {
						o, m, e := s.HeadObject("b", key)
						mustOK(t, e)
						data, e := s.loadManifestBytes(m.ManifestUUID, o.manifestSHA256)
						mustOK(t, e)
						_, st := os.Stat(filepath.Join(dir, "manifests", m.ManifestUUID+".json"))
						if m.ObjectSHA256 != man.ObjectSHA256 || m.TotalLength != int64(len(body)) || (st == nil) != big || sha256.Sum256(data) != o.manifestSHA256 || isBinaryManifest(data) != compact {
							t.Fatal("manifest copy/reopen mismatch", key)
						}
						ma1625Verify(t, s, key, body)
					}
				})
			}
		}
	}
}
func ma1624CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func ma1624SmallCut(t *testing.T, seed int) []byte {
	for n := seed; n < seed+500; n++ {
		b := b4Body(n, cdcMaxChunkSize)
		cut := findCDCBoundary(b)
		if cut >= cdcMinChunkSize && cut <= 24<<10 {
			return bytes.Clone(b[:cut])
		}
	}
	t.Fatal("no bounded exact CDC fixture")
	return nil
}
