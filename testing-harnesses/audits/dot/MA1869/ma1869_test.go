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

func TestMA1869DeepPrivateReadAndHeaderBuffers(t *testing.T) {
	t.Run("legacy-v1", ma1869LegacyPackProof)
	df56Writer(t, false)
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)

	for _, shape := range []struct {
		width, count, packs int
		compressed          bool
	}{
		{1024, 32, 64, false}, {4096, 96, 20, true}, {65536, 32, 16, true}, {65536, 32, 16, false},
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
			expectedPacks := len(sealed.packSnap().packs)
			mustOK(t, sealed.Close())
			// A native manifest segment can seal into an additional metadata
			// pack when the store closes; count the actual sealed snapshot.
			if expectedPacks < shape.packs {
				t.Fatal("data packs not sealed", expectedPacks)
			}
			var report []byte
			for rep := range 2 {
				t.Run(fmt.Sprintf("rep=%d", rep), func(t *testing.T) {
					s, e := OpenStore(root)
					mustOK(t, e)
					defer s.Close()
					runtime.GC()
					var a, z runtime.MemStats
					var c0, c1 syscall.Rusage
					runtime.ReadMemStats(&a)
					mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &c0))
					start := time.Now()
					out, e := s.Verify(true)
					ns := time.Since(start).Nanoseconds()
					mustOK(t, e)
					mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &c1))
					runtime.ReadMemStats(&z)
					if !out.OK() || out.PacksChecked != expectedPacks || out.CurrentRootCount != shape.packs {
						t.Fatal("native deep scan failed", out.OK(), out.PacksChecked, out.CurrentRootCount, out.Issues)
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
					t.Logf("MA1869 row width=%d compressed=%v rep=%d ns=%d cpu_ns=%d alloc=%d mallocs=%d packs=%d chunks=%d", shape.width, shape.compressed, rep, ns, cpu, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, out.PacksChecked, out.ChunksChecked)
				})
			}
		})
	}
}

func ma1869LegacyPackProof(t *testing.T) {
	t.Setenv("ZEROS3_PACK_FORMAT", "1")
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	b, e := s.newPackBuilder(tierHot, nil, 4)
	mustOK(t, e)
	for i, size := range []int{64, 4096, 20000, 256 << 10} {
		data := bytes.Repeat([]byte{byte(i + 1)}, size)
		b.Add(sha256.Sum256(data), data)
	}
	stage, rows, e := b.Finish()
	mustOK(t, e)
	if len(rows) != 4 || rows[0].v2 {
		t.Fatal("legacy format not exercised")
	}
	info, e := s.publishPack(tierHot, stage, rows)
	mustOK(t, e)
	if info.v2 {
		t.Fatal("legacy pack published in unexpected format")
	}
	mustOK(t, checkPackRecords(info.path))
}
