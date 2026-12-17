package main

import (
	"bytes"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestCheckpointCaptureCanonicalFrozenBytes(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	s.mu.Lock()
	s.ns.auto = false
	s.mu.Unlock()
	for _, bucket := range []string{"zz", "aa", "mm"} {
		mustOK(t, s.CreateBucket(bucket))
	}
	keep, err := s.CreateMultipartUpload("aa", "stable", "", map[string]string{"a": "first"})
	mustOK(t, err)
	for _, n := range []int{3, 1, 2} {
		_, err = s.UploadPart("aa", "stable", keep, n, []byte{byte(n)})
		mustOK(t, err)
	}
	abort, err := s.CreateMultipartUpload("mm", "pending", "", nil)
	mustOK(t, err)
	s.commitMu.Lock()
	frozen, err := s.nsFreeze(true)
	s.commitMu.Unlock()
	mustOK(t, err)
	defer func() {
		mark := errors.New("discard capture-only test")
		if got := s.nsSwap(frozen, nil, mark); got != mark {
			t.Error(got)
		}
	}()
	base, err := journalBlockHashes(s.journal.log, frozen.bind.Offset, nil, 0)
	mustOK(t, err)
	frozen.bind.Blocks = base

	// Independent explicit canonical input matches the incumbent freeze order.
	want := *frozen
	want.buckets, want.uploads = slices.Clone(frozen.buckets), slices.Clone(frozen.uploads)
	slices.SortFunc(want.buckets, func(a, b nsBucketRec) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(want.uploads, func(a, b nsUploadRec) int { return strings.Compare(a.ID, b.ID) })
	for i := range want.uploads {
		want.uploads[i].Parts = slices.Clone(want.uploads[i].Parts)
		slices.SortFunc(want.uploads[i].Parts, func(a, b nsPartRec) int { return a.Number - b.Number })
	}
	g, p, err := s.nsWriteGeneration(&want)
	mustOK(t, err)
	wantBytes, err := os.ReadFile(p)
	mustOK(t, err)
	g.release()
	mustOK(t, os.Remove(p))

	// Mutate the live upload tables after freezing. Immutable frozen
	// part and upload descriptors must still serialize the old state.
	_, err = s.UploadPart("aa", "stable", keep, 2, []byte("later"))
	mustOK(t, err)
	mustOK(t, s.AbortMultipartUpload("mm", "pending", abort))
	mustOK(t, s.CreateBucket("new"))
	frozen.buckets = slices.Clone(want.buckets)
	frozen.uploads = slices.Clone(want.uploads)
	for i := range frozen.uploads {
		frozen.uploads[i].Parts = slices.Clone(want.uploads[i].Parts)
		slices.Reverse(frozen.uploads[i].Parts)
	}
	slices.Reverse(frozen.buckets)
	slices.Reverse(frozen.uploads)
	g, p, err = s.nsWriteGeneration(frozen)
	mustOK(t, err)
	got, err := os.ReadFile(p)
	mustOK(t, err)
	if !bytes.Equal(wantBytes, got) {
		t.Fatal("frozen metadata ordering or old content changed")
	}
	g.release()
	mustOK(t, os.Remove(p))
}
