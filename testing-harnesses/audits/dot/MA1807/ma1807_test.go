//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

func TestMA1807LargePackCondemnOnline(t *testing.T) {
	const n = 32768
	df56Writer(t, false)
	defer func() { ma1805Projection = false }()
	makeData := func(i int) []byte { return binary.LittleEndian.AppendUint64(make([]byte, 64), uint64(i)) }
	for _, dead := range []int{5, 50} {
		for pair := range 3 {
			for turn := range 2 {
				m := (pair + turn) % 2
				ma1805Projection = m == 1
				t.Run(fmt.Sprintf("dead=%d/pair=%d/mode=%d", dead, pair, m), func(t *testing.T) {
					root := t.TempDir()
					s, e := openStoreWith(root, true, true, true)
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
						data := makeData(i)
						sum := sha256.Sum256(data)
						b.Add(sum, data)
						if i%100 >= dead {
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
					var a, z runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					opts := defaultMaintOptions()
					opts.Compress = false
					opts.RecompressRaw = false
					opts.MaxLivePercent = 100
					start := time.Now()
					out, e := s.maintainOnline(context.Background(), opts)
					mustOK(t, e)
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&z)
					if out.PacksRetired < 1 || out.RecordsCopied < 1 || out.Deferred != "" {
						t.Fatal("maintenance did not replace native fixture", out.PacksRetired, out.RecordsCopied, out.Deferred)
					}
					mustOK(t, s.Close())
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
							t.Fatal("actual restored bytes differ", w.Code)
						}
					}
					t.Logf("MA1807 row dead=%d pair=%d mode=%d alloc=%d mallocs=%d ns=%d retired=%d copied=%d written=%d", dead, pair, m, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, ns, out.PacksRetired, out.RecordsCopied, out.BytesWritten)
				})
			}
		}
	}
}
