package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"sort"
	"testing"
)

func TestConsolidationMultipartFlatTopMatchesReference(t *testing.T) {
	n := 12288
	stable := make([]*multipartUpload, 0, n)
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("nested/%05d", i/12)
		if i%91 == 0 {
			key = ""
		}
		stable = append(stable, &multipartUpload{key: key, uploadID: fmt.Sprintf("%05d", i)})
	}
	less := func(a, b *multipartUpload) bool {
		return a.key < b.key || a.key == b.key && a.uploadID < b.uploadID
	}
	want := slices.DeleteFunc(slices.Clone(stable), func(p *multipartUpload) bool { return p.key == "" })
	sort.Slice(want, func(i, j int) bool { return less(want[i], want[j]) })
	for _, k := range []int{1, 2, 64, 65, 512, 1001, n} {
		for j := uint64(1); j <= 16; j++ {
			a := slices.Clone(stable)
			r := rand.New(rand.NewPCG(j, 0x4321))
			r.Shuffle(len(a), func(i, k int) { a[i], a[k] = a[k], a[i] })
			got := multipartFlatTop(a, k)
			sort.Slice(got, func(i, j int) bool { return less(got[i], got[j]) })
			if !slices.Equal(got, want[:min(k, len(want))]) {
				t.Fatalf("top-%d differs from full scan (shuffle=%d)", k, j)
			}
		}
	}
}

func TestConsolidationMultipartFlatTopCursor(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	want := make([]string, 0, 4608)
	for i := 0; i < 4608; i++ {
		key := fmt.Sprintf("keys/%05d", i/4)
		id, err := s.CreateMultipartUpload("b", key, "", nil)
		mustOK(t, err)
		want = append(want, key+"\x00"+id)
	}
	slices.Sort(want)
	for _, k := range []int{1, 64, 128, 512} {
		head, err := s.ListMultipartUploads("b", "", "", "", "ignored", k)
		mustOK(t, err)
		if len(head.uploads) != k || !head.truncated ||
			head.nextKeyMarker+"\x00"+head.nextUploadIDMarker != want[k-1] {
			t.Fatalf("page size %d: cursor mismatch", k)
		}
		for i, a := range head.uploads {
			if a.key+"\x00"+a.uploadID != want[i] {
				t.Fatalf("page size %d: first-page row %d mismatch", k, i)
			}
		}
		tail, err := s.ListMultipartUploads("b", "", "", head.nextKeyMarker, head.nextUploadIDMarker, k)
		mustOK(t, err)
		if len(tail.uploads) != k {
			t.Fatalf("second page size=%d", len(tail.uploads))
		}
		for i, a := range tail.uploads {
			if a.key+"\x00"+a.uploadID != want[i+k] {
				t.Fatalf("page size %d: second-page row %d mismatch", k, i)
			}
		}
	}
}
