//go:build linux

package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA1873CombinedVerifyAndScrub(t *testing.T) {
	df56Writer(t, false)
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	kind := os.Getenv("MA1873_LAYOUT")
	shape := struct {
		width, count, packs int
		compressed          bool
	}{}
	switch kind {
	case "tiny":
		shape.width, shape.count, shape.packs = 1024, 32, 64
	case "raw":
		shape.width, shape.count, shape.packs = 65536, 32, 16
	case "deflate":
		shape.width, shape.count, shape.packs, shape.compressed = 65536, 32, 16, true
	case "small-compressed":
		shape.width, shape.count, shape.packs, shape.compressed = 4096, 96, 20, true
	default:
		t.Fatal("bad fixture", kind)
	}
	for range 1 {
		t.Run(fmt.Sprintf("width=%d/compressed=%v", shape.width, shape.compressed), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			expected := map[int][]byte{}
			for i := range shape.packs {
				var comp *packCompressor
				if shape.compressed {
					comp = newPackCompressor()
				}
				b, e := s.newPackBuilder(tierHot, comp, shape.count)
				mustOK(t, e)
				var obj []byte
				var ing ingestResult
				for j := range shape.count {
					body := make([]byte, shape.width)
					off := (i*193871 + j*60103) % (len(source) - shape.width)
					copy(body, source[off:off+len(body)])
					binary.LittleEndian.PutUint64(body[:8], uint64(i*10000+j))
					sum := sha256.Sum256(body)
					b.Add(sum, body)
					ing.chunks = append(ing.chunks, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(body))})
					obj = append(obj, body...)
				}
				path, rows, e := b.Finish()
				mustOK(t, e)
				_, e = s.publishPack(tierHot, path, rows)
				mustOK(t, e)
				ing.size = int64(len(obj))
				ing.objSHA256 = sha256.Sum256(obj)
				ing.etagMD5 = md5.Sum(obj)
				_, e = s.commitIngested("b", fmt.Sprintf("object-%02d", i), ing, "application/octet-stream", nil, putCondition{})
				mustOK(t, e)
				expected[i] = bytes.Clone(obj[len(obj)-4096:])
			}
			mustOK(t, s.Close())
			sealed, e := OpenStore(root)
			mustOK(t, e)
			expectedPacks := 0
			for _, p := range sealed.packSnap().packs {
				if !p.open {
					expectedPacks++
				}
			}
			format := sealed.formatSnapshot().StoreFormatVersion
			mustOK(t, sealed.Close())
			// A normal Verify includes the open manifest segment; this CLI
			// inspects only sealed packs, so count only those in the snapshot.
			if expectedPacks < shape.packs {
				t.Fatal("data packs not sealed", expectedPacks)
			}
			verifier, e := OpenStore(root)
			mustOK(t, e)
			defer verifier.Close()
			runtime.GC()
			var m0, m1, m2 runtime.MemStats
			var c0, c1, c2 syscall.Rusage
			runtime.ReadMemStats(&m0)
			mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &c0))
			start := time.Now()
			v, e := verifier.Verify(true)
			verifyNS := time.Since(start).Nanoseconds()
			mustOK(t, e)
			mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &c1))
			runtime.ReadMemStats(&m1)
			verifyAlloc := m1.TotalAlloc - m0.TotalAlloc
			verifyCPU := c1.Utime.Nano() + c1.Stime.Nano() - c0.Utime.Nano() - c0.Stime.Nano()
			if !v.OK() || v.CurrentRootCount != shape.packs {
				t.Fatal("inexact Verify report", v)
			}
			runtime.GC()
			runtime.ReadMemStats(&m1)
			mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &c1))
			start = time.Now()
			p, e := scrubSealedPacks(root, format, 0, 2, "")
			scrubNS := time.Since(start).Nanoseconds()
			mustOK(t, e)
			mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &c2))
			runtime.ReadMemStats(&m2)
			if p.IssueCount != 0 || p.Packs != expectedPacks || p.IndexedRecords != shape.packs*shape.count {
				t.Fatal("inexact sealed scrub report", p)
			}
			scrubCPU := c2.Utime.Nano() + c2.Stime.Nano() - c1.Utime.Nano() - c1.Stime.Nano()
			vJSON, e := json.Marshal(v)
			mustOK(t, e)
			pJSON, e := json.Marshal(p)
			mustOK(t, e)
			h, sig := newTestServerAndSignerFor(t, verifier)
			for _, i := range []int{0, shape.packs / 2, shape.packs - 1} {
				uri := fmt.Sprintf("/b/object-%02d", i)
				q := httptest.NewRequest(http.MethodGet, uri, nil)
				n := shape.count * shape.width
				q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", n-4096, n-1))
				signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, q)
				if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), expected[i]) {
					t.Fatal("signed data differed", i, w.Code)
				}
			}
			t.Logf("MA1873 row layout=%s verify_ns=%d verify_cpu_ns=%d verify_alloc=%d scrub_ns=%d scrub_cpu_ns=%d scrub_alloc=%d verify_digest=%x scrub_digest=%x", kind, verifyNS, verifyCPU, verifyAlloc, scrubNS, scrubCPU, m2.TotalAlloc-m1.TotalAlloc, sha256.Sum256(vJSON), sha256.Sum256(pJSON))

		})
	}
}
