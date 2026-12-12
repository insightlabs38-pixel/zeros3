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
	"testing"
	"time"
)

func TestMA1824ExclusiveOutsideCopiesRetained(t *testing.T) {
	df56Writer(t, false)
	const records = 4096
	data := func(i int) []byte { return binary.LittleEndian.AppendUint64(make([]byte, 128), uint64(i)) }
	for _, lane := range []string{"empty", "loose-survivor", "packed-survivor"} {
		t.Run(lane, func(t *testing.T) {
			t.Setenv("ZEROS3_PACK_FDS", "16")
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer func() {
				if s != nil {
					mustOK(t, s.Close())
				}
			}()
			mustOK(t, s.CreateBucket("b"))
			item := data(1)
			sum := sha256.Sum256(item)
			if lane == "loose-survivor" {
				got, e := s.casWrite(item)
				mustOK(t, e)
				if got != sum {
					t.Fatal("fixture digest changed")
				}
			}
			if lane == "packed-survivor" {
				b, e := s.newPackBuilder(tierHot, nil, 1)
				mustOK(t, e)
				b.Add(sum, item)
				p, entries, e := b.Finish()
				mustOK(t, e)
				_, e = s.publishPack(tierHot, p, entries)
				mustOK(t, e)
			}
			b, e := s.newPackBuilder(tierHot, nil, records)
			mustOK(t, e)
			var ing ingestResult
			var whole []byte
			for i := range records {
				p := data(i)
				sum := sha256.Sum256(p)
				b.Add(sum, p)
				if i%4 != 0 {
					ing.chunks = append(ing.chunks, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(p))})
					whole = append(whole, p...)
				}
			}
			p, entries, e := b.Finish()
			mustOK(t, e)
			_, e = s.publishPack(tierHot, p, entries)
			mustOK(t, e)
			ing.size = int64(len(whole))
			ing.objSHA256 = sha256.Sum256(whole)
			ing.etagMD5 = md5.Sum(whole)
			_, e = s.commitIngested("b", "visible", ing, "application/octet-stream", nil, putCondition{})
			mustOK(t, e)
			mustOK(t, s.Close())
			s = nil
			out, e := repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 99, Compress: false, Layout: layoutLocality})
			mustOK(t, e)
			want := records * 3 / 4
			if lane != "empty" {
				want--
			}
			if out.PacksDeleted != 1 || out.RecordsCopied != want {
				t.Fatal("outside copy eligibility changed", lane, out.PacksDeleted, out.RecordsCopied, want)
			}
			s, e = OpenStore(dir)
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
					t.Fatal("signed data differed", lane, i)
				}
			}
			t.Logf("MA1824 row lane=%s copied=%d written=%d", lane, out.RecordsCopied, out.BytesWritten)
		})
	}
}
