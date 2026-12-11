package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"
	"time"
)

func TestMA1639ChecksummedMultipart(t *testing.T) {
	body := df78Body("novel", 147795, 12<<20)
	want := df78Oracle(t, body)
	v := sha256.Sum256(body)
	for _, header := range []string{"X-Amz-Checksum-Crc32c", "X-Amz-Checksum-Sha256", "none"} {
		t.Run(header, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer func() { s.Close() }()
			mustOK(t, s.CreateBucket("b"))
			srv, signer := newTestServerAndSignerFor(t, s)
			ts := httptest.NewServer(srv)
			id, e := s.CreateMultipartUpload("b", "object", "application/octet-stream", nil)
			mustOK(t, e)
			tags := []string{
				fb10UploadPartHTTP(t, ts, signer, "object", id, 1, body[:(6<<20)+21], nil),
				fb10UploadPartHTTP(t, ts, signer, "object", id, 2, body[(6<<20)+21:], nil),
			}
			ts.Close()
			xml := []byte(fmt.Sprintf("<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>%s</ETag></Part><Part><PartNumber>2</PartNumber><ETag>%s</ETag></Part></CompleteMultipartUpload>", tags[0], tags[1]))
			uri, q := "/b/object", url.Values{"uploadId": {id}}.Encode()
			req := httptest.NewRequest(http.MethodPost, uri+"?"+q, bytes.NewReader(xml))
			if header != "none" {
				sum := v[:]
				if header == "X-Amz-Checksum-Crc32c" {
					h := crc32.New(crc32.MakeTable(crc32.Castagnoli))
					h.Write(body)
					sum = h.Sum(nil)
				}
				req.Header.Set(header, base64.StdEncoding.EncodeToString(sum))
				req.Header.Set("X-Amz-Checksum-Type", "FULL_OBJECT")
			}
			signTestRequest(t, req, signer, uri, q, xml, time.Now(), nil)
			out := httptest.NewRecorder()
			srv.ServeHTTP(out, req)
			if out.Code != http.StatusOK {
				t.Fatal("signed completion", out.Code, out.Body.String())
			}
			mustOK(t, s.Close())
			s, e = OpenStore(dir)
			mustOK(t, e)
			_, m, e := s.HeadObject("b", "object")
			mustOK(t, e)
			if m.ObjectSHA256 != hex.EncodeToString(want.objSHA256[:]) || !slices.Equal(m.Chunks, want.chunks) {
				t.Fatal("canonical manifest changed")
			}
			srv, signer = newTestServerAndSignerFor(t, s)
			for _, off := range []int{0, (6 << 20) - 512, len(body) - 4096} {
				read := httptest.NewRequest(http.MethodGet, uri, nil)
				read.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+4095))
				signTestRequest(t, read, signer, uri, "", nil, time.Now(), nil)
				w := httptest.NewRecorder()
				srv.ServeHTTP(w, read)
				if w.Code != http.StatusPartialContent || !bytes.Equal(w.Body.Bytes(), body[off:off+4096]) {
					t.Fatal("signed range", w.Code)
				}
			}
			t.Logf("MA1639 exact checksum=%s signed=3 refs=%d digest=%x", header, len(m.Chunks), v)
		})
	}
}
