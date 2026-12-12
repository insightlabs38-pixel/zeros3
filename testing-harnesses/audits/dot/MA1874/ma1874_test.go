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

var ma1874Opens atomic.Int64

func TestMA1874WholeObjectVisitOrder(t *testing.T) {
	df56Writer(t, false)
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	if len(source) < 1<<20 {
		t.Fatal("missing fixture")
	}
	defer func() { ma1874Sorted = false }()
	const packs, groups, parts, width = 48, 8, 3, 32768
	for _, layout := range []string{"interleaved", "split", "grouped"} {
		t.Run(layout, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			type chunk struct {
				data []byte
				id   string
			}
			var chunks [packs][groups * parts]chunk
			for i := range packs {
				b, e := s.newPackBuilder(tierHot, nil, groups*parts)
				mustOK(t, e)
				for j := range groups * parts {
					x := make([]byte, width)
					off := (i*402743 + j*63947) % (len(source) - width)
					copy(x, source[off:off+width])
					binary.LittleEndian.PutUint64(x[:8], uint64(i*1000+j))
					sum := sha256.Sum256(x)
					b.Add(sum, x)
					chunks[i][j] = chunk{x, hex.EncodeToString(sum[:])}
				}
				path, entries, e := b.Finish()
				mustOK(t, e)
				_, e = s.publishPack(tierHot, path, entries)
				mustOK(t, e)
			}
			expected := map[int][]byte{}
			for ordinal := range packs * groups {
				pi, gi := ordinal%packs, ordinal/packs
				if layout == "grouped" {
					pi, gi = ordinal/groups, ordinal%groups
				}
				var ing ingestResult
				var obj []byte
				for k := range parts {
					dest := pi
					if layout == "split" {
						dest = (pi + k*13) % packs
					}
					x := chunks[dest][gi*parts+k]
					obj = append(obj, x.data...)
					ing.chunks = append(ing.chunks, chunkRef{SHA256: x.id, Length: width})
				}
				ing.size = int64(len(obj))
				ing.objSHA256 = sha256.Sum256(obj)
				ing.etagMD5 = md5.Sum(obj)
				_, e = s.commitIngested("b", fmt.Sprintf("o-%03d", ordinal), ing, "application/octet-stream", nil, putCondition{})
				mustOK(t, e)
				if ordinal == 0 || ordinal == packs*groups/2 || ordinal == packs*groups-1 {
					expected[ordinal] = bytes.Clone(obj[width-2048 : width+2048])
				}
			}
			mustOK(t, s.Close())
			var report []byte
			for rep := range 3 {
				for step := range 2 {
					mode := (step + rep) % 2
					t.Run(fmt.Sprintf("rep=%d/mode=%d", rep, mode), func(t *testing.T) {
						ma1874Sorted = mode == 1
						s, e := OpenStore(root)
						mustOK(t, e)
						defer s.Close()
						runtime.GC()
						var a, z runtime.MemStats
						var c0, c1 syscall.Rusage
						base := ma1874Opens.Load()
						runtime.ReadMemStats(&a)
						mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &c0))
						start := time.Now()
						out, e := s.Verify(true)
						ns := time.Since(start).Nanoseconds()
						mustOK(t, e)
						mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &c1))
						runtime.ReadMemStats(&z)
						opens := ma1874Opens.Load() - base
						if !out.OK() || out.CurrentRootCount != packs*groups || opens < 1 {
							t.Fatal("wrong verification scope", out, opens)
						}
						b, e := json.Marshal(out)
						mustOK(t, e)
						if report == nil {
							report = b
						} else if !bytes.Equal(report, b) {
							t.Fatal("verify report differed")
						}
						h, sig := newTestServerAndSignerFor(t, s)
						for i, want := range expected {
							uri := fmt.Sprintf("/b/o-%03d", i)
							q := httptest.NewRequest(http.MethodGet, uri, nil)
							q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", width-2048, width+2047))
							signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
							w := httptest.NewRecorder()
							h.ServeHTTP(w, q)
							if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), want) {
								t.Fatal("signed range differed", i, w.Code)
							}
						}
						cpu := c1.Utime.Nano() + c1.Stime.Nano() - c0.Utime.Nano() - c0.Stime.Nano()
						t.Logf("MA1874 row layout=%s rep=%d mode=%d ns=%d cpu_ns=%d alloc=%d opens=%d roots=%d", layout, rep, mode, ns, cpu, z.TotalAlloc-a.TotalAlloc, opens, out.CurrentRootCount)
					})
				}
			}
		})
	}
}
