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
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA1812MultiplePackStageFDs(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	df56Writer(t, false)
	defer func() { ma1811Mode = false }()
	for pair := range 3 {
		for turn := range 2 {
			arm := (pair + turn) % 2
			ma1811Mode = arm == 1
			t.Run(fmt.Sprintf("%d/%d", pair, arm), func(t *testing.T) {
				root := t.TempDir()
				s, e := OpenStore(root)
				mustOK(t, e)
				defer func() {
					if s != nil {
						mustOK(t, s.Close())
					}
				}()
				mustOK(t, s.CreateBucket("b"))
				var ing ingestResult
				var whole []byte
				const packs = 24
				for group := range packs {
					b, e := s.newPackBuilder(tierHot, nil, 512)
					mustOK(t, e)
					for j := range 512 {
						i := group*512 + j
						pos := (i * 51037) % (len(source) - 2048)
						p := append([]byte(nil), source[pos:pos+1024+i%1024]...)
						binary.LittleEndian.PutUint64(p[:8], uint64(i))
						sum := sha256.Sum256(p)
						b.Add(sum, p)
						if i%7 < 4 {
							ing.chunks = append(ing.chunks, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(p))})
							whole = append(whole, p...)
						}
					}
					p, entries, e := b.Finish()
					mustOK(t, e)
					_, e = s.publishPack(tierHot, p, entries)
					mustOK(t, e)
				}
				ing.size = int64(len(whole))
				ing.objSHA256 = sha256.Sum256(whole)
				ing.etagMD5 = md5.Sum(whole)
				_, e = s.commitIngested("b", "visible", ing, "application/octet-stream", nil, putCondition{})
				mustOK(t, e)
				rr, e := s.reachabilityScan(false, nil)
				mustOK(t, e)
				if !rr.OK() || rr.CurrentRootCount != 1 {
					t.Fatal("wrong actual input")
				}
				var a, z runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				before := ma1811Opens
				start := time.Now()
				r, e := s.repack(&rr, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 99, Compress: false, Layout: layoutLocality})
				mustOK(t, e)
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&z)
				opens := ma1811Opens - before
				if r.PacksDeleted != packs || r.PacksWritten < 2 {
					t.Fatal("expected full native multi-pack replacement", r.PacksDeleted, r.PacksWritten)
				}
				if arm == 1 && (opens < packs || opens >= packs*8) {
					t.Fatal("private cache did not exercise bounded locality", opens)
				}
				mustOK(t, s.Close())
				s, e = OpenStore(root)
				mustOK(t, e)
				h, sig := newTestServerAndSignerFor(t, s)
				for i := range 16 {
					at := i * (len(whole) - 4096) / 15
					uri := "/b/visible"
					q := httptest.NewRequest(http.MethodGet, uri, nil)
					q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", at, at+4095))
					signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
					w := httptest.NewRecorder()
					h.ServeHTTP(w, q)
					if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), whole[at:at+4096]) {
						t.Fatal("signed data changed", at, w.Code)
					}
				}
				t.Logf("MA1812 row pair=%d arm=%d ns=%d alloc=%d mallocs=%d opens=%d source_packs=%d output_packs=%d copied=%d written=%d", pair, arm, ns, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, opens, r.PacksDeleted, r.PacksWritten, r.RecordsCopied, r.BytesWritten)
			})
		}
	}
}
