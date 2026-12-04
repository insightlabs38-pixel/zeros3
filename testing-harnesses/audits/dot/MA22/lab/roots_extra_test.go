package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMA22MultipartRootParity(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	const bucket = "ma22-multipart"
	if e := s.CreateBucket(bucket); e != nil {
		t.Fatal(e)
	}
	body := bytes.Repeat([]byte("authenticated ordinary multipart root"), 1024)
	ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{})
	if e != nil {
		t.Fatal(e)
	}
	if _, e := s.commitIngested(bucket, "visible", ing, "", nil, putCondition{}); e != nil {
		t.Fatal(e)
	}
	upload, e := s.CreateMultipartUpload(bucket, "part-root", "", nil)
	if e != nil {
		t.Fatal(e)
	}
	part, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{})
	if e != nil {
		t.Fatal(e)
	}
	if _, e := s.commitPart(bucket, "part-root", upload, 1, part); e != nil {
		t.Fatal(e)
	}
	srv := NewServer(s, Credentials{}, "us-east-1")
	r := httptest.NewRequest(http.MethodGet, "/_zeros3/v1/reachability?bucket="+bucket+"&key=visible", nil)
	a, b := httptest.NewRecorder(), httptest.NewRecorder()
	srv.ma22StockReach(a, r)
	srv.handleReachabilityQuery(b, r)
	if a.Code != 200 || b.Code != 200 || !bytes.Equal(a.Body.Bytes(), b.Body.Bytes()) {
		t.Fatal(a.Code, b.Code, a.Body.String(), b.Body.String())
	}
	var got reachabilityQueryResponse
	if e := json.Unmarshal(b.Body.Bytes(), &got); e != nil || len(got.Chunks) == 0 {
		t.Fatal(e)
	}
	for _, row := range got.Chunks {
		if row.RootCount != 2 || !row.ReachableElsewhere {
			t.Fatal(row)
		}
	}
}
