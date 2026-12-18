package main

import (
	"errors"
	"testing"
)

func TestConsolidationMultipartEmptyPageKeepsBucketCheck(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("audit"))
	_, err = s.CreateMultipartUpload("audit", "path/live", "", nil)
	mustOK(t, err)
	for _, n := range []int{0, -1} {
		p, err := s.ListMultipartUploads("audit", "path/", "/", "path/a", "a", n)
		mustOK(t, err)
		if p.uploads != nil || p.commonPrefixes != nil || p.truncated || p.nextKeyMarker != "" || p.nextUploadIDMarker != "" {
			t.Fatalf("limit %d: non-empty page: %+v", n, p)
		}
		_, err = s.ListMultipartUploads("missing", "", "", "", "", n)
		if !errors.Is(err, errNoSuchBucket) {
			t.Fatalf("limit %d: want missing bucket, got %v", n, err)
		}
	}
}
