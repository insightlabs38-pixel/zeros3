package main

import (
	"bytes"
	"testing"
)

// Two warmed middle pages split the second read into independent owned runs.
// Return data and length are compared for all seven pages, including the tail.
func TestMA130SparseOwnership(t *testing.T) {
	page := int(remotePageBytes)
	r, m := ma130Fixture(6*page + 731)
	middle := make([]byte, 2*page)
	if err := r.readAt("k", int64(len(m.data)), middle, int64(2*page), true); err != nil || !bytes.Equal(middle, m.data[2*page:4*page]) {
		t.Fatal("warm middle", err)
	}
	all := make([]byte, len(m.data))
	if err := r.readAt("k", int64(len(m.data)), all, 0, true); err != nil || !bytes.Equal(all, m.data) {
		t.Fatal("sparse fill", err)
	}
	got := r.snapshot()
	if m.requests.Load() != 3 || got.PageHits != 2 || got.PageMisses != 7 || got.GetBytes != int64(len(m.data)) {
		t.Fatalf("ownership or byte coverage changed: %+v, requests=%d", got, m.requests.Load())
	}
}
