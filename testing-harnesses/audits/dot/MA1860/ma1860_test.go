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

func TestMA1860SealedScrubBuffers(t *testing.T) {
	df56Writer(t, false)
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	defer func() { ma1844Sized = false }()
	for _, shape := range []struct {
		width, count, packs int
		compressed          bool
	}{
		{4096, 96, 20, false}, {4096, 96, 20, true}, {256 << 10, 24, 4, true},
	} {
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
			var report []byte
			for rep := range 3 {
				for step := range 2 {
					mode := (step + rep) % 2
					t.Run(fmt.Sprintf("rep=%d/mode=%d", rep, mode), func(t *testing.T) {
						ma1844Sized = mode == 1
						s, e := OpenStore(root)
						mustOK(t, e)
						defer s.Close()
						runtime.GC()
						var a, z runtime.MemStats
						var c0, c1 syscall.Rusage
						runtime.ReadMemStats(&a)
						mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &c0))
						start := time.Now()
						out, e := scrubSealedPacks(root, format, 0, 2, "")
						ns := time.Since(start).Nanoseconds()
						mustOK(t, e)
						mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &c1))
						runtime.ReadMemStats(&z)
						if out.IssueCount != 0 || out.Packs != expectedPacks || out.IndexedRecords < shape.packs*shape.count {
							t.Fatal("native sealed scrub failed", out.Packs, out.IndexedRecords, out.Issues)
						}
						encoded, e := json.Marshal(out)
						mustOK(t, e)
						if report == nil {
							report = encoded
						} else if !bytes.Equal(report, encoded) {
							t.Fatal("deep report differed")
						}
						h, sig := newTestServerAndSignerFor(t, s)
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
						cpu := c1.Utime.Nano() + c1.Stime.Nano() - c0.Utime.Nano() - c0.Stime.Nano()
						t.Logf("MA1860 row width=%d compressed=%v rep=%d mode=%d ns=%d cpu_ns=%d alloc=%d mallocs=%d packs=%d chunks=%d", shape.width, shape.compressed, rep, mode, ns, cpu, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, out.Packs, out.IndexedRecords)
					})
				}
			}
		})
	}
}
