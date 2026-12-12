//go:build linux

package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA1820OfflineNoOutsideCopies(t *testing.T) {
	const n = 16384
	df56Writer(t, false)
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	for _, auth := range []bool{false, true} {
		for arm := range 2 {
			ma1820Fast = arm == 1
			t.Run(fmt.Sprintf("loose=%v/mode=%d", auth, arm), func(t *testing.T) {
				t.Setenv("ZEROS3_PACK_FDS", "16")
				root := t.TempDir()
				s, e := OpenStore(root)
				mustOK(t, e)
				defer func() {
					if s != nil {
						mustOK(t, s.Close())
					}
				}()
				mustOK(t, s.CreateBucket("b"))
				b, e := s.newPackBuilder(tierHot, nil, n)
				mustOK(t, e)
				var ing ingestResult
				var whole []byte
				for i := range n {
					data := make([]byte, 128)
					if auth {
						off := i * 39877 % (len(source) - len(data))
						copy(data, source[off:off+len(data)])
						binary.LittleEndian.PutUint64(data[:8], uint64(i))
					} else {
						rng := rand.NewChaCha8([32]byte{byte(i), byte(i >> 8), 85})
						_, e := rng.Read(data)
						mustOK(t, e)
					}
					sum := sha256.Sum256(data)
					if auth && i == 1 {
						got, e := s.casWrite(data)
						mustOK(t, e)
						if got != sum {
							t.Fatal("loose control changed")
						}
					}
					b.Add(sum, data)
					if i%4 != 0 {
						ing.chunks = append(ing.chunks, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(data))})
						whole = append(whole, data...)
					}
				}
				path, entries, e := b.Finish()
				mustOK(t, e)
				_, e = s.publishPack(tierHot, path, entries)
				mustOK(t, e)
				ing.size = int64(len(whole))
				ing.objSHA256 = sha256.Sum256(whole)
				ing.etagMD5 = md5.Sum(whole)
				_, e = s.commitIngested("b", "visible", ing, "application/octet-stream", nil, putCondition{})
				mustOK(t, e)
				mustOK(t, s.Close())
				s = nil
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				skip := ma1820Skipped.Load()
				start := time.Now()
				out, e := repackStore(root, repackOptions{TargetBytes: 64 << 20, MaxLivePercent: 99, Compress: false, Layout: layoutLocality})
				mustOK(t, e)
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&z)
				if out.PacksDeleted < 1 || out.RecordsCopied < 12000 {
					t.Fatal("root fixture did not carry exact valid set", out.PacksDeleted, out.RecordsCopied)
				}
				skipped := ma1820Skipped.Load() - skip
				if (auth || arm == 0) && skipped != 0 || !auth && arm == 1 && skipped < 12000 {
					t.Fatal("unexpected fallback coverage", auth, arm, skipped)
				}
				s, e = OpenStore(root)
				mustOK(t, e)
				h, sig := newTestServerAndSignerFor(t, s)
				for _, i := range []int{0, len(whole) / 2, len(whole) - 4096} {
					uri := "/b/visible"
					q := httptest.NewRequest(http.MethodGet, uri, nil)
					q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", i, i+4095))
					signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
					w := httptest.NewRecorder()
					h.ServeHTTP(w, q)
					if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), whole[i:i+4096]) {
						t.Fatal("exact normal signed range differed")
					}
				}
				t.Logf("MA1820 row loose=%v arm=%d ns=%d alloc=%d mallocs=%d copied=%d written=%d skipped=%d", auth, arm, ns, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, out.RecordsCopied, out.BytesWritten, skipped)
			})
		}
	}
}
