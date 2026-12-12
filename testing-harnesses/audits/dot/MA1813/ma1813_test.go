//go:build linux

package main

import (
	"bytes"

	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA1813PackBatchViewsNative(t *testing.T) {
	const n = 32768
	df56Writer(t, false)
	defer func() { ma1813Views = false }()
	makeData := func(i int) []byte { return binary.LittleEndian.AppendUint64(make([]byte, 64), uint64(i)) }
	for _, dead := range []int{5, 50} {
		for pair := range 3 {
			for turn := range 2 {
				m := (pair + turn) % 2
				ma1813Views = m == 1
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
					rr, e := s.reachabilityScan(false, nil)
					mustOK(t, e)
					if !rr.OK() {
						t.Fatal("wrong native repack input")
					}
					var a, z runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					target := int64(defaultPackTargetBytes)
					if dead == 50 {
						target = 512 << 10
					}
					opts := repackOptions{TargetBytes: target, MaxLivePercent: 100, Compress: false, Layout: layoutLocality}
					start := time.Now()
					out, e := s.repack(&rr, opts)
					mustOK(t, e)
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&z)
					if out.PacksDeleted != 1 || out.RecordsCopied < 1 {
						t.Fatal("expected actual native replacement")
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
					t.Logf("MA1813 row dead=%d pair=%d mode=%d alloc=%d mallocs=%d ns=%d retired=%d copied=%d written=%d", dead, pair, m, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, ns, out.PacksDeleted, out.RecordsCopied, out.BytesWritten)
				})
			}
		}
	}
}

func TestMA1813BatchViewsIdentical(t *testing.T) {
	defer func() { ma1813Views = false }()
	for _, n := range []int{0, 1, 8, 35, 2039} {
		c := make([]compactCandidate, n)
		for i := range c {
			c[i].size = int64(1 + (i*3803)%29613)
			c[i].sum = [32]byte{byte(i), byte(i >> 8)}
		}
		before := slices.Clone(c)
		for _, target := range []int64{1 << 10, 16 << 10, 128 << 10, 64 << 20} {
			for _, min := range []int64{0, target / 8, target} {
				ma1813Views = false
				a, ad := planPackBatches(c, target, min)
				ma1813Views = true
				b, bd := planPackBatches(c, target, min)
				if !slices.EqualFunc(a, b, func(x, y []compactCandidate) bool { return slices.Equal(x, y) }) || !slices.Equal(ad, bd) || !slices.Equal(c, before) {
					t.Fatal("batch changed", n, target, min)
				}
				for _, x := range append(b, bd) {
					if cap(x) != len(x) {
						t.Fatal("uncapped alias")
					}
				}
			}
		}
	}
}
