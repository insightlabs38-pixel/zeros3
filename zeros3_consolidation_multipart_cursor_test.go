package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestConsolidationMultipartCursorFlatWide(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("audit"))
	want := make([]string, 0, 4608)
	for i := 0; i < 4608; i++ {
		key := fmt.Sprintf("prefix/%05d", i/8)
		id, err := s.CreateMultipartUpload("audit", key, "", nil)
		mustOK(t, err)
		want = append(want, key+"\x00"+id)
	}
	slices.Sort(want)
	// The marker lies inside eight uploads with the same key and leaves
	// more than 4,096 candidates, exercising bounded selection for cursors.
	for _, i := range []int{3, 107, 403, 4500} {
		k, id, ok := strings.Cut(want[i], "\x00")
		if !ok {
			t.Fatal("bad test tuple")
		}
		for _, n := range []int{1, 64, 128, 512} {
			page, err := s.ListMultipartUploads("audit", "prefix/", "", k, id, n)
			mustOK(t, err)
			end := min(i+1+n, len(want))
			if len(page.uploads) != end-i-1 || page.truncated != (end < len(want)) {
				t.Fatalf("marker %d, limit %d: wrong shape", i, n)
			}
			for j, p := range page.uploads {
				if p.key+"\x00"+p.uploadID != want[i+1+j] {
					t.Fatalf("marker %d, limit %d: wrong row %d", i, n, j)
				}
			}
			if page.truncated && page.nextKeyMarker+"\x00"+page.nextUploadIDMarker != want[end-1] {
				t.Fatalf("marker %d, limit %d: wrong next tuple", i, n)
			}
		}
	}
}
