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
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma1876OrderNanos, ma1876Descending, ma1876Switches, ma1876Radix atomic.Int64

func TestMA1876DeepAdaptivePackOrder(t *testing.T) {
	df56Writer(t, false)
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	defer func() { ma1857Mode = 0; ma1876Mode = 0 }()
	for _, shape := range []struct {
		width, count, packs int
		striped             bool
	}{
		{1024, 1024, 16, false}, {1024, 1024, 64, false}, {1024, 1024, 64, true},
	} {
		t.Run(fmt.Sprintf("packs=%d/striped=%v", shape.packs, shape.striped), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			expected := map[int][]byte{}
			ingests := make([]ingestResult, shape.packs)
			objects := make([][]byte, shape.packs)
			for i := range shape.packs {
				b, e := s.newPackBuilder(tierHot, nil, shape.count)
				mustOK(t, e)
				for j := range shape.count {
					body := make([]byte, shape.width)
					off := (i*193871 + j*60103) % (len(source) - shape.width)
					copy(body, source[off:off+len(body)])
					binary.LittleEndian.PutUint64(body[:8], uint64(i*10000+j))
					sum := sha256.Sum256(body)
					b.Add(sum, body)
					owner := i
					if shape.striped {
						owner = (i + j) % shape.packs
					}
					ingests[owner].chunks = append(ingests[owner].chunks, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(body))})
					objects[owner] = append(objects[owner], body...)
				}
				path, rows, e := b.Finish()
				mustOK(t, e)
				_, e = s.publishPack(tierHot, path, rows)
				mustOK(t, e)
			}
			for i, obj := range objects {
				ing := ingests[i]
				if len(ing.chunks) != shape.count {
					t.Fatal("incorrect striped owner shape")
				}
				ing.size = int64(len(obj))
				ing.objSHA256 = sha256.Sum256(obj)
				ing.etagMD5 = md5.Sum(obj)
				_, e = s.commitIngested("b", fmt.Sprintf("object-%02d", i), ing, "application/octet-stream", nil, putCondition{})
				mustOK(t, e)
				expected[i] = bytes.Clone(obj[len(obj)-4096:])
			}
			objects = nil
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
					mode := (step + rep) % 4
					t.Run(fmt.Sprintf("rep=%d/mode=%d", rep, mode), func(t *testing.T) {
						ma1857Mode = 3
						ma1876Mode = mode
						s, e := OpenStore(root)
						mustOK(t, e)
						defer s.Close()
						runtime.GC()
						var a, z runtime.MemStats
						var c0, c1 syscall.Rusage
						runtime.ReadMemStats(&a)
						mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &c0))
						sort0, desc0, switch0, radix0 := ma1876OrderNanos.Load(), ma1876Descending.Load(), ma1876Switches.Load(), ma1876Radix.Load()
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
						t.Logf("MA1876 row shape_packs=%d striped=%v rep=%d mode=%d ns=%d cpu_ns=%d order_ns=%d descents=%d pack_switches=%d radix=%d alloc=%d mallocs=%d packs=%d chunks=%d", shape.packs, shape.striped, rep, mode, ns, cpu, ma1876OrderNanos.Load()-sort0, ma1876Descending.Load()-desc0, ma1876Switches.Load()-switch0, ma1876Radix.Load()-radix0, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, out.PacksChecked, out.ChunksChecked)
					})
				}
			}
		})
	}
}
