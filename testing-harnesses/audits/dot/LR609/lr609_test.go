//go:build linux && amd64

package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestLR609DeepVerifyChargedReads(t *testing.T) {
	df56Writer(t, false)
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	defer func() { ma1857Mode = 0 }()
	for _, shape := range []struct {
		width, count, packs int
		compressed          bool
	}{
		{65536, 32, 16, false},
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
			for rep := range 3 {
				for step := range 4 {
					lane := (step + rep) % 4
					mode := 3 * (lane % 2)
					cold := lane >= 2
					t.Run(fmt.Sprintf("rep=%d/cold=%v/mode=%d", rep, cold, mode), func(t *testing.T) {
						ma1857Mode = mode
						s, e := OpenStore(root)
						mustOK(t, e)
						defer s.Close()
						for _, p := range s.packSnap().packs {
							f, e := os.Open(p.path)
							mustOK(t, e)
							if cold {
								_, _, errno := syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0)
								if errno != 0 {
									mustOK(t, errno)
								}
							} else {
								_, e = io.Copy(io.Discard, f)
								mustOK(t, e)
							}
							mustOK(t, f.Close())
						}
						runtime.GC()
						var a, z runtime.MemStats
						var c0, c1 syscall.Rusage
						runtime.ReadMemStats(&a)
						mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &c0))
						rb0 := lr609ReadBytes(t)
						start := time.Now()
						out, e := s.Verify(true)
						ns := time.Since(start).Nanoseconds()
						rb := lr609ReadBytes(t) - rb0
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
						t.Logf("LR609 row width=%d compressed=%v rep=%d mode=%d cold=%v ns=%d cpu_ns=%d kernel_read_bytes=%d alloc=%d mallocs=%d packs=%d chunks=%d", shape.width, shape.compressed, rep, mode, cold, ns, cpu, rb, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, out.PacksChecked, out.ChunksChecked)
					})
				}
			}
		})
	}
}

func lr609ReadBytes(t *testing.T) int64 {
	b, e := os.ReadFile("/proc/self/io")
	mustOK(t, e)
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "read_bytes:"); ok {
			n, e := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			mustOK(t, e)
			return n
		}
	}
	t.Fatal("Linux did not return read_bytes")
	return 0
}
