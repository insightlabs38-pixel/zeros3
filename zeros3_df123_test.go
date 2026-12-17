package main

import (
	"bytes"
	"net/http"
	"testing"
)

// TestDF123HeldDescriptorDropsEvicted: a serving handle that still holds a
// descriptor whose path the cache evicted (its file removed or replaced) gives
// it back and reads through a fresh one, as a fresh get would; nothing stays
// referenced after close.
func TestDF123HeldDescriptorDropsEvicted(t *testing.T) {
	g1CDCSpecific(t, "layout")
	s, sums, locs, _ := df64Store(t, 8, 16<<10, 64<<10, 0)
	st := s.packSnap()
	h := &packHandles{fds: &s.fds}
	want, err := s.casReadH(sums[0], nil, h)
	mustOK(t, err)
	if len(h.held) != 1 {
		t.Fatalf("holds %d descriptors", len(h.held))
	}
	old := h.held[0]
	path := st.packs[locs[0].pack].path
	if old.path != path {
		t.Fatalf("held %s, read %s", old.path, path)
	}
	opens := s.fds.opens.Load()
	got, err := s.casReadH(sums[0], nil, h) // a live held descriptor is reused
	mustOK(t, err)
	if n := s.fds.opens.Load() - opens; n != 0 || !bytes.Equal(got, want) {
		t.Fatalf("reuse opened %d", n)
	}
	s.fds.evict(path)
	if !old.dead.Load() || old.refs != 1 {
		t.Fatalf("evicted descriptor: dead=%v refs=%d", old.dead.Load(), old.refs)
	}
	got, err = s.casReadH(sums[0], nil, h)
	mustOK(t, err)
	if !bytes.Equal(got, want) {
		t.Fatal("bytes differ after eviction")
	}
	if s.fds.opens.Load()-opens != 1 || len(h.held) != 1 || h.held[0] == old || old.refs != 0 {
		t.Fatalf("after eviction: opens=%d held=%d same=%v oldrefs=%d", s.fds.opens.Load()-opens, len(h.held), h.held[0] == old, old.refs)
	}
	h.close()
	if r := df64Refs(&s.fds); r != 0 {
		t.Fatalf("%d descriptor references held after close", r)
	}
}

// TestDF123ListReleasesDescriptors: a LIST page reads its manifests through
// one handle, opens each pack at most once, and leaves no descriptor referenced
// on success or on a manifest failure.
func TestDF123ListReleasesDescriptors(t *testing.T) {
	srv, keys := df68Store(t, 300, 123)
	for range 2 {
		srv.store.purgeReadCaches()
		opens := srv.store.fds.opens.Load()
		got := df68Compare(t, srv, "bkt", "list-type=2")
		if got.code != http.StatusOK {
			t.Fatal(got.code)
		}
		if n, p := srv.store.fds.opens.Load()-opens, int64(len(srv.store.packSnap().packs)); n > p {
			t.Fatalf("one page opened %d descriptors for %d packs", n, p)
		}
		if r := df64Refs(&srv.store.fds); r != 0 {
			t.Fatalf("%d descriptor references held after LIST", r)
		}
	}
	page, err := srv.store.ListObjectsV2("bkt", "", "", "", 1000)
	if err != nil || len(page.contents) != len(keys) {
		t.Fatal(err, len(page.contents))
	}
	e := page.contents[len(page.contents)/2].entry
	saved := e.manifestSHA256
	e.manifestSHA256[0] ^= 0xff
	srv.store.purgeReadCaches()
	got := df68Compare(t, srv, "bkt", "list-type=2")
	e.manifestSHA256 = saved
	if got.code != http.StatusInternalServerError {
		t.Fatal(got.code)
	}
	if r := df64Refs(&srv.store.fds); r != 0 {
		t.Fatalf("%d descriptor references held after a failed LIST", r)
	}
}
