package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"
)

func TestMA1636FullChecksumPrefixDependency(t *testing.T) {
	body := df78Body("novel", 917123, 12<<20)
	expect := df78Oracle(t, body)
	for _, header := range []string{"X-Amz-Checksum-Crc32c", "X-Amz-Checksum-Sha256"} {
		for _, trial := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%v", header, trial), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				mustOK(t, e)
				defer func() { s.Close(); ma1636Gate = nil; ma1636Wait = nil; ma1636Trial = false }()
				mustOK(t, s.CreateBucket("b"))
				entered, unblock, waited := make(chan struct{}), make(chan struct{}), make(chan struct{}, 1)
				var opened, gated sync.Once
				resume := func() { opened.Do(func() { close(unblock) }) }
				defer resume()
				ma1636Gate = func() { gated.Do(func() { close(entered); <-unblock }) }
				ma1636Wait = func() { waited <- struct{}{} }
				ma1636Trial = trial
				srv, signer := newTestServerAndSignerFor(t, s)
				ts := httptest.NewServer(srv)
				defer ts.Close()
				id, e := s.CreateMultipartUpload("b", "result", "application/octet-stream", nil)
				mustOK(t, e)
				tags := []string{
					fb10UploadPartHTTP(t, ts, signer, "result", id, 1, body[:(6<<20)+13], nil),
					fb10UploadPartHTTP(t, ts, signer, "result", id, 2, body[(6<<20)+13:], nil),
				}
				select {
				case <-entered:
				case <-time.After(6 * time.Second):
					t.Fatal("background prefix did not start")
				}
				xml := []byte(fmt.Sprintf("<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>%s</ETag></Part><Part><PartNumber>2</PartNumber><ETag>%s</ETag></Part></CompleteMultipartUpload>", tags[0], tags[1]))
				uri, query := "/b/result", url.Values{"uploadId": {id}}.Encode()
				req := httptest.NewRequest(http.MethodPost, uri+"?"+query, bytes.NewReader(xml))
				sh := sha256.Sum256(body)
				ck := sh[:]
				if header == "X-Amz-Checksum-Crc32c" {
					h := crc32.New(crc32.MakeTable(crc32.Castagnoli))
					h.Write(body)
					ck = h.Sum(nil)
				}
				req.Header.Set(header, base64.StdEncoding.EncodeToString(ck))
				req.Header.Set("X-Amz-Checksum-Type", "FULL_OBJECT")
				signTestRequest(t, req, signer, uri, query, xml, time.Now(), nil)
				result := make(chan *httptest.ResponseRecorder, 1)
				go func() { w := httptest.NewRecorder(); srv.ServeHTTP(w, req); result <- w }()
				mustWait := !trial || header == "X-Amz-Checksum-Sha256"
				var out *httptest.ResponseRecorder
				select {
				case <-waited:
					resume()
					out = <-result
					if !mustWait {
						t.Fatal("CRC completion waited for unused background result")
					}
				case out = <-result:
					if mustWait {
						t.Fatal("needed baseline wait not exercised")
					}
					resume()
				case <-time.After(8 * time.Second):
					resume()
					<-result
					t.Fatal("completion did not produce a result")
				}
				if out.Code != http.StatusOK {
					t.Fatal("signed complete", out.Code, out.Body.String())
				}
				_, m, e := s.HeadObject("b", "result")
				mustOK(t, e)
				if m.TotalLength != int64(len(body)) || len(m.Chunks) != len(expect.chunks) {
					t.Fatal("result differs")
				}
				for i, c := range m.Chunks {
					if c != expect.chunks[i] {
						t.Fatal("canonical chunk differs", i)
					}
				}
				t.Logf("MA1636 proof checksum=%s trial=%v waited=%v refs=%d digest=%x", header, trial, mustWait, len(m.Chunks), sh)
			})
		}
	}
}
