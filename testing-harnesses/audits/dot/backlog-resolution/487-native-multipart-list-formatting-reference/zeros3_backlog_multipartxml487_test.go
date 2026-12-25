package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

func xml487Parts(s *Server, w http.ResponseWriter, bucket, key, id, query string) {
	marker, maxParts, e := parseListPartsQuery(query)
	if e != nil {
		writeS3Error(w, "InvalidArgument", e.Error(), "/"+bucket+"/"+key)
		return
	}
	page, e := s.store.ListPartsPage(bucket, key, id, marker, maxParts)
	if e != nil {
		writeMultipartError(w, e, "/"+bucket+"/"+key)
		return
	}
	b := append(make([]byte, 0, 512+len(page.parts)*176), xml.Header+"<ListPartsResult>"...)
	b = xmlAppendElem(b, "Bucket", bucket)
	b = xmlAppendElem(b, "Key", key)
	b = xmlAppendElem(b, "UploadId", id)
	b = xmlAppendInt(b, "PartNumberMarker", int64(marker))
	b = xmlAppendInt(b, "NextPartNumberMarker", int64(page.nextPartNumberMarker))
	b = xmlAppendInt(b, "MaxParts", int64(maxParts))
	b = xmlAppendBool(b, "IsTruncated", page.truncated)
	for _, p := range page.parts {
		b = append(b, "<Part>"...)
		b = xmlAppendInt(b, "PartNumber", int64(p.partNumber))
		b = appendISO8601(append(b, "<LastModified>"...), p.uploadedAt)
		b = xmlAppendETag(append(b, "</LastModified>"...), p.etag)
		b = xmlAppendInt(b, "Size", p.size)
		b = append(b, "</Part>"...)
	}
	writeXMLBody(w, http.StatusOK, append(b, "</ListPartsResult>"...))
}
func xml487Uploads(s *Server, w http.ResponseWriter, bucket, query string) {
	prefix, delimiter, keyMarker, uploadIDMarker, maxUploads, e := parseListMultipartUploadsQuery(query)
	if e != nil {
		writeS3Error(w, "InvalidArgument", e.Error(), "/"+bucket)
		return
	}
	page, e := s.store.ListMultipartUploads(bucket, prefix, delimiter, keyMarker, uploadIDMarker, maxUploads)
	if e != nil {
		writeBucketOrInternalError(w, e, "/"+bucket)
		return
	}
	capHint := 512
	for _, u := range page.uploads {
		capHint += 112 + len(u.key) + len(u.uploadID) + len(u.key)/8
	}
	for _, p := range page.commonPrefixes {
		capHint += 48 + len(p)
	}
	b := append(make([]byte, 0, capHint), xml.Header+"<ListMultipartUploadsResult>"...)
	b = xmlAppendElem(b, "Bucket", bucket)
	b = xmlAppendElem(b, "KeyMarker", keyMarker)
	b = xmlAppendElem(b, "UploadIdMarker", uploadIDMarker)
	b = xmlAppendElem(b, "NextKeyMarker", page.nextKeyMarker)
	b = xmlAppendElem(b, "NextUploadIdMarker", page.nextUploadIDMarker)
	b = xmlAppendElem(b, "Prefix", prefix)
	if delimiter != "" {
		b = xmlAppendElem(b, "Delimiter", delimiter)
	}
	b = xmlAppendInt(b, "MaxUploads", int64(maxUploads))
	b = xmlAppendBool(b, "IsTruncated", page.truncated)
	for _, u := range page.uploads {
		b = append(b, "<Upload>"...)
		b = xmlAppendElem(b, "Key", u.key)
		b = xmlAppendElem(b, "UploadId", u.uploadID)
		b = appendISO8601(append(b, "<Initiated>"...), u.createdAt)
		b = append(b, "</Initiated></Upload>"...)
	}
	for _, p := range page.commonPrefixes {
		b = append(b, "<CommonPrefixes>"...)
		b = xmlAppendElem(b, "Prefix", p)
		b = append(b, "</CommonPrefixes>"...)
	}
	writeXMLBody(w, http.StatusOK, append(b, "</ListMultipartUploadsResult>"...))
}
func TestBacklogMultipartXML487(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	key := "work/release notes & archive"
	id, e := s.CreateMultipartUpload("b", key, "application/octet-stream", nil)
	if e != nil {
		t.Fatal(e)
	}
	for i := 1; i <= 1000; i++ {
		data := []byte(fmt.Sprintf("ordinary local multipart sample %d", i))
		done := s.beginOp()
		tap := s.startMultipartHash("b", key, id, i)
		ing, e := s.ingestStream(tap.wrap(bytes.NewReader(data)), true, ingestOptions{size: int64(len(data)), noObject: tap == nil})
		if e != nil {
			done()
			t.Fatal(e)
		}
		tap.finish(&ing)
		if _, e = s.commitPart("b", key, id, i, ing); e != nil {
			done()
			t.Fatal(e)
		}
		done()
	}
	for i := 0; i < 1100; i++ {
		k := fmt.Sprintf("builds/%02d/artifact-%04d.tar", i%10, i)
		if i%13 == 0 {
			k = fmt.Sprintf("builds/%02d/notes & metadata-%04d.txt", i%10, i)
		}
		if _, e = s.CreateMultipartUpload("b", k, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	srv := &Server{store: s}
	o441Deep(t, s)
	for _, lane := range []struct {
		kind, query string
		reps        int
	}{
		{"parts", "max-parts=1", 300}, {"parts", "max-parts=128", 150}, {"parts", "max-parts=1000", 80}, {"parts", "part-number-marker=960&max-parts=100", 100}, {"uploads", "max-uploads=1", 300}, {"uploads", "max-uploads=128", 150}, {"uploads", "max-uploads=1000", 80}, {"uploads", "prefix=builds%2F&delimiter=%2F", 100},
	} {
		t.Run(lane.kind+"/"+lane.query, func(t *testing.T) {
			run := func(candidate bool) *httptest.ResponseRecorder {
				w := httptest.NewRecorder()
				if lane.kind == "parts" {
					if candidate {
						xml487Parts(srv, w, "b", key, id, lane.query)
					} else {
						srv.handleListParts(w, "b", key, id, lane.query)
					}
				} else {
					if candidate {
						xml487Uploads(srv, w, "b", lane.query)
					} else {
						srv.handleListMultipartUploads(w, "b", lane.query)
					}
				}
				return w
			}
			a, b := run(false), run(true)
			if a.Code != 200 || a.Code != b.Code || a.Header().Get("Content-Type") != b.Header().Get("Content-Type") || !bytes.Equal(a.Body.Bytes(), b.Body.Bytes()) {
				t.Fatal("exact ordinary response", a.Code, b.Code)
			}
			want := sha256.Sum256(a.Body.Bytes())
			t.Logf("kind=%s query=%s body_bytes=%d sha=%x", lane.kind, lane.query, a.Body.Len(), want)
			for rep := 0; rep < 5; rep++ {
				for _, candidate := range []bool{rep%2 == 1, rep%2 == 0} {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for i := 0; i < lane.reps; i++ {
						w := run(candidate)
						if w.Code != 200 || sha256.Sum256(w.Body.Bytes()) != want {
							t.Fatal("exact repeated response")
						}
					}
					d := time.Since(at)
					runtime.ReadMemStats(&b)
					t.Logf("kind=%s query=%s rep=%d candidate=%t wall_ns=%.2f alloc_bytes=%.2f mallocs=%.2f", lane.kind, lane.query, rep, candidate, float64(d.Nanoseconds())/float64(lane.reps), float64(b.TotalAlloc-a.TotalAlloc)/float64(lane.reps), float64(b.Mallocs-a.Mallocs)/float64(lane.reps))
				}
			}
		})
	}
}
