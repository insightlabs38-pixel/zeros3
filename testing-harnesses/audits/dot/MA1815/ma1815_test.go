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
	"testing"
	"time"
)

func TestMA1815ExclusiveStageDescriptorScope(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	df56Writer(t, false)

	for pair := range 1 {
		for turn := range 2 {
			arm := (pair + turn) % 2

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
				if arm == 0 {
					t.Setenv("ZEROS3_PACK_FDS", "0")
				} else {
					t.Setenv("ZEROS3_PACK_FDS", "16")
				}
				mustOK(t, s.Close())
				s = nil
				r, e := repackStore(root, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 99, Compress: false, Layout: layoutLocality})
				mustOK(t, e)
				if r.PacksDeleted != packs || r.PacksWritten < 2 {
					t.Fatal("expected full native multi-pack replacement", r.PacksDeleted, r.PacksWritten)
				}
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
				t.Logf("MA1815 row pair=%d cap=%d source_packs=%d output_packs=%d copied=%d written=%d", pair, arm*16, r.PacksDeleted, r.PacksWritten, r.RecordsCopied, r.BytesWritten)
			})
		}
	}
}
