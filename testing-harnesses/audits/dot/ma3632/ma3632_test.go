package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMA3632WideSignedSnapshot(t *testing.T) {
	useProductionLayout(t)
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	const region = "us-east-1"
	creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	ts := httptest.NewServer(NewServer(s, creds, region))
	defer ts.Close()
	id := doCreateMultipartUpload(t, ts.Client(), ts.URL, signer, "b", "large")
	const width = 512
	var direct []completedPart
	var posted []completedPartXML
	s.mu.Lock()
	for i := 1; i <= width; i++ {
		etag := fmt.Sprintf("%032x", i)
		s.uploads[id].parts[i] = &multipartPart{partNumber: i, etag: etag, size: minMultipartPartSize}
		direct = append(direct, completedPart{PartNumber: i, ETag: etag})
		posted = append(posted, completedPartXML{PartNumber: i, ETag: etag})
	}
	s.mu.Unlock()
	original, _, _, e := s.wideMultipartCompletionSnapshot("b", "large", id, direct)
	mustOK(t, e)
	if len(original) != width || original[0].partNumber != 1 || original[width-1].partNumber != width {
		t.Fatal("wide capture mismatch")
	}
	for _, i := range []int{0, 31, 32, width - 1} {
		req := append([]completedPartXML(nil), posted...)
		req[i].ETag = "not-the-matching-part"
		_, status, detail := doCompleteMultipartUpload(t, ts.Client(), ts.URL, signer, "b", "large", id, req)
		if status != http.StatusBadRequest || !strings.Contains(string(detail), "<Code>InvalidPart</Code>") || !strings.Contains(string(detail), fmt.Sprintf("part %d etag", i+1)) {
			t.Fatalf("signed invalid-part behavior changed at index %d (%d): %s", i, status, detail)
		}
	}
	p, e := s.ListParts("b", "large", id)
	mustOK(t, e)
	if len(p) != width || p[0] != original[0] || p[width-1] != original[width-1] {
		t.Fatal("failed completion altered the captured entries")
	}
	t.Log("MA3632 exact: wide immutable snapshot and signed first/guard-edge/last validation")
}
