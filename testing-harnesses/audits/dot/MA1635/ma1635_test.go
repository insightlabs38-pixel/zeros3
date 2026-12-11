package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma1635CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}

func TestMA1635MultipartReferences(t *testing.T) {
	defer func() { ma1635Experiment.Store(false) }()
	for _, lane := range []string{"aligned", "misaligned", "reopened", "zero", "small"} {
		t.Run(lane, func(t *testing.T) {
			var body []byte
			switch lane {
			case "aligned":
				for i := range 2000 {
					b := b4Body(28056+i%3, cdcMaxChunkSize)
					n := findCDCBoundary(b)
					body = append(body, b[:n]...)
				}
			case "zero":
				body = make([]byte, 18<<20)
			case "misaligned", "reopened":
				body = df78Body("novel", 4567, 18<<20)
			default:
				body = df78Body("novel", 41231, 384<<10)
			}
			want := df78Oracle(t, body)
			var sizes []int
			if lane != "small" {
				if lane == "aligned" {
					cut := 0
					for _, r := range want.chunks[:len(want.chunks)/2] {
						cut += int(r.Length)
					}
					if cut < minMultipartPartSize {
						t.Fatal("fixture too small")
					}
					sizes = append(sizes, cut)
				} else {
					sizes = append(sizes, 8<<20+13)
				}
			}
			parts := df78Split(body, sizes)
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for pair := range 7 {
				for _, trial := range []bool{pair%2 == 0, pair%2 != 0} {
					ma1635Experiment.Store(trial)
					h, signer := newTestServerAndSignerFor(t, s)
					ts := httptest.NewServer(h)
					key := fmt.Sprintf("%s-%d-%v", lane, pair, trial)
					id, e := s.CreateMultipartUpload("b", key, "application/octet-stream", nil)
					mustOK(t, e)
					var xml bytes.Buffer
					xml.WriteString("<CompleteMultipartUpload>")
					for n, p := range parts {
						tag := fb10UploadPartHTTP(t, ts, signer, key, id, n+1, p, nil)
						fmt.Fprintf(&xml, "<Part><PartNumber>%d</PartNumber><ETag>%s</ETag></Part>", n+1, tag)
					}
					xml.WriteString("</CompleteMultipartUpload>")
					ts.Close()
					if lane == "reopened" {
						mustOK(t, s.Close())
						s, e = OpenStore(dir)
						mustOK(t, e)
						h, signer = newTestServerAndSignerFor(t, s)
					}
					uri, query := "/b/"+key, url.Values{"uploadId": {id}}.Encode()
					req := httptest.NewRequest(http.MethodPost, uri+"?"+query, bytes.NewReader(xml.Bytes()))
					signTestRequest(t, req, signer, uri, query, xml.Bytes(), time.Now(), nil)
					rec := httptest.NewRecorder()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := ma1635CPU(t)
					h.ServeHTTP(rec, req)
					ns := ma1635CPU(t) - cpu
					runtime.ReadMemStats(&b)
					if rec.Code != http.StatusOK {
						t.Fatal("signed complete", rec.Code, rec.Body.String())
					}
					_, man, e := s.HeadObject("b", key)
					mustOK(t, e)
					if man.ObjectSHA256 != hex.EncodeToString(want.objSHA256[:]) || !slices.Equal(man.Chunks, want.chunks) {
						t.Fatal("canonical restoration differs", lane)
					}
					if pair == 6 {
						mustOK(t, s.Close())
						s, e = OpenStore(dir)
						mustOK(t, e)
					}
					h, signer = newTestServerAndSignerFor(t, s)
					off := len(body) / 2
					q := httptest.NewRequest(http.MethodGet, uri, nil)
					q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+4095))
					signTestRequest(t, q, signer, uri, "", nil, time.Now(), nil)
					w := httptest.NewRecorder()
					h.ServeHTTP(w, q)
					if w.Code != http.StatusPartialContent || !bytes.Equal(w.Body.Bytes(), body[off:off+4096]) {
						t.Fatal("signed exact range", w.Code)
					}
					t.Logf("MA1635 row lane=%s pair=%d trial=%v parts=%d refs=%d alloc=%d count=%d cpu_ns=%d proof=%x", lane, pair, trial, len(parts), len(want.chunks), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, ns, sha256.Sum256(w.Body.Bytes()))
				}
			}
			mustOK(t, s.Close())
		})
	}
}
