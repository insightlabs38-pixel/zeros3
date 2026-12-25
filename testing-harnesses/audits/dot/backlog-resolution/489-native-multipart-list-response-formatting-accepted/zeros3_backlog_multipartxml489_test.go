package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync"
	"testing"
	"time"
)

func (srv *Server) legacy489handleListParts(w http.ResponseWriter, bucket, key, uploadID, rawQuery string) {
	partNumberMarker, maxParts, err := parseListPartsQuery(rawQuery)
	if err != nil {
		writeS3Error(w, "InvalidArgument", err.Error(), "/"+bucket+"/"+key)
		return
	}
	page, err := srv.store.ListPartsPage(bucket, key, uploadID, partNumberMarker, maxParts)
	if err != nil {
		writeMultipartError(w, err, "/"+bucket+"/"+key)
		return
	}
	result := listPartsResult{
		Bucket: bucket, Key: key, UploadId: uploadID,
		PartNumberMarker:     partNumberMarker,
		NextPartNumberMarker: page.nextPartNumberMarker,
		MaxParts:             maxParts,
		IsTruncated:          page.truncated,
	}
	for _, p := range page.parts {
		result.Part = append(result.Part, partXML{
			PartNumber: p.partNumber, LastModified: iso8601(p.uploadedAt),
			ETag: `"` + p.etag + `"`, Size: p.size,
		})
	}
	writeXML(w, http.StatusOK, result)
}

func (srv *Server) legacy489handleListMultipartUploads(w http.ResponseWriter, bucket, rawQuery string) {
	prefix, delimiter, keyMarker, uploadIDMarker, maxUploads, err := parseListMultipartUploadsQuery(rawQuery)
	if err != nil {
		writeS3Error(w, "InvalidArgument", err.Error(), "/"+bucket)
		return
	}
	page, err := srv.store.ListMultipartUploads(bucket, prefix, delimiter, keyMarker, uploadIDMarker, maxUploads)
	if err != nil {
		writeBucketOrInternalError(w, err, "/"+bucket)
		return
	}
	result := listMultipartUploadsResult{
		Bucket: bucket, KeyMarker: keyMarker, UploadIdMarker: uploadIDMarker,
		NextKeyMarker: page.nextKeyMarker, NextUploadIdMarker: page.nextUploadIDMarker,
		Prefix: prefix, Delimiter: delimiter,
		MaxUploads: maxUploads, IsTruncated: page.truncated,
	}
	for _, up := range page.uploads {
		result.Upload = append(result.Upload, uploadXML{Key: up.key, UploadId: up.uploadID, Initiated: iso8601(up.createdAt)})
	}
	for _, cp := range page.commonPrefixes {
		result.CommonPrefixes = append(result.CommonPrefixes, xmlCommonPrefix{Prefix: cp})
	}
	writeXML(w, http.StatusOK, result)
}
func TestBacklogMultipartXML489(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	key := "release/édition & build"
	id, e := s.CreateMultipartUpload("b", key, "application/octet-stream", nil)
	if e != nil {
		t.Fatal(e)
	}
	for i := 1; i <= 1024; i++ {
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
	for i := 0; i < 1075; i++ {
		k := fmt.Sprintf("builds/%02d/runtime-%04d.tar", i%10, i)
		if i%13 == 0 {
			k = fmt.Sprintf("builds/%02d/café & notes-%04d.txt", i%10, i)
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
		{"parts", "max-parts=1", 300}, {"parts", "max-parts=128", 150}, {"parts", "max-parts=1000", 80}, {"parts", "part-number-marker=960&max-parts=100", 100}, {"uploads", "max-uploads=1", 300}, {"uploads", "max-uploads=128", 150}, {"uploads", "max-uploads=1000", 80}, {"uploads", "prefix=builds%2F&delimiter=%2F", 100}, {"parts", "part-number-marker=1024&max-parts=100", 100}, {"uploads", "prefix=no-matching-prefix%2F&max-uploads=128", 100}, {"parts", "max-parts=0", 100}, {"uploads", "max-uploads=0", 100},
	} {
		t.Run(lane.kind+"/"+lane.query, func(t *testing.T) {
			run := func(candidate bool) *httptest.ResponseRecorder {
				w := httptest.NewRecorder()
				if lane.kind == "parts" {
					if candidate {
						srv.handleListParts(w, "b", key, id, lane.query)
					} else {
						srv.legacy489handleListParts(w, "b", key, id, lane.query)
					}
				} else {
					if candidate {
						srv.handleListMultipartUploads(w, "b", lane.query)
					} else {
						srv.legacy489handleListMultipartUploads(w, "b", lane.query)
					}
				}
				return w
			}
			a, b := run(false), run(true)
			if a.Code != 200 || a.Code != b.Code || a.Header().Get("Content-Type") != b.Header().Get("Content-Type") || !bytes.Equal(a.Body.Bytes(), b.Body.Bytes()) {
				t.Fatal("exact ordinary response", a.Code, b.Code)
			}
			want := sha256.Sum256(a.Body.Bytes())
			var wg sync.WaitGroup
			for j := 0; j < 4; j++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for i := 0; i < 8; i++ {
						z := run(true)
						if z.Code != 200 || sha256.Sum256(z.Body.Bytes()) != want {
							t.Error("concurrent exact local response")
							return
						}
					}
				}()
			}
			wg.Wait()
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
