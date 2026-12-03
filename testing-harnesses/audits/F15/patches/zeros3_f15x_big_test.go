package main

import (
	"fmt"
	"testing"
)

// f15xObjects: n objects, each three of 96 shared 2 KiB templates plus 1.5 KiB of
// its own text: 192 KiB of shared material, more than a 32 KiB dictionary holds.
func f15xObjects(n int) map[string][]byte {
	tmpl := make([][]byte, 96)
	for i := range tmpl {
		tmpl[i] = b5Text(uint64(500+i), 2048)
	}
	objs := map[string][]byte{}
	for i := range n {
		var b []byte
		for j := range 3 {
			b = append(b, tmpl[(i*7+j*31)%96]...)
		}
		objs[fmt.Sprintf("o%04d", i)] = append(b, b5Text(uint64(5000+i), 1536)...)
	}
	return objs
}

// f15xDicts lists the logical lengths of the cold dictionary records and the pack count.
func f15xDicts(s *Store) (lens []int, bigPacks map[string]bool) {
	bigPacks = map[string]bool{}
	for _, p := range s.packSnap().packs {
		_, entries, err := loadPackFile(p.path)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.codec == packCodecNativeDict {
				lens = append(lens, int(e.logical))
				if int(e.logical) > packDictMaxBytes+len(nativeDictCopyMagic) {
					bigPacks[p.path] = true
				}
			}
		}
	}
	return
}

// TestF15XBigDictLifecycle (F15-X prototype, format change): a cold pack of small
// objects sharing more than 32 KiB of material gets a larger dictionary; reads and
// verify -deep are exact; after deleting half the objects, a history prune, gc and a cold repack, the
// survivors read exactly and verify -deep passes. The dictionary is pack-local, so
// retiring the old pack retires its dictionary: there is no shared-base closure.
func TestF15XBigDictLifecycle(t *testing.T) {
	objs := f15xObjects(600)
	dir := df23Native(t, objs)
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	lens, before := f15xDicts(s)
	t.Logf("before: dictionary records %v", lens)
	if len(before) == 0 {
		t.Fatalf("no cold dictionary above 32 KiB: %v", lens)
	}
	b5CheckAll(t, s, objs)
	if vr, err := s.Verify(true); err != nil || len(vr.Issues) != 0 {
		t.Fatalf("verify -deep: %v %v", err, vr.Issues)
	}
	deleted := map[string]bool{}
	for k := range objs {
		if k[len(k)-1]%2 == 0 {
			if err := s.DeleteObject("b", k); err != nil {
				t.Fatal(err)
			}
			deleted[k] = true
		}
	}
	for k := range deleted {
		delete(objs, k)
	}
	s.maintPruneHistory(0) // drop the deleted objects' history so their chunks die
	s.Close()
	gr, err := gcCollect(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	rr := b5Repack(t, dir, repackOptions{Tier: "cold"})
	t.Logf("gc: %d chunks unreachable; repack: %d packs rewritten, %d deleted, %d bytes reclaimed", gr.ChunksUnreachable, rr.PacksRewritten, rr.PacksDeleted, rr.BytesReclaimed)
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	lens, after := f15xDicts(s)
	t.Logf("after deleting %d, gc and repack: dictionary records %v", len(deleted), lens)
	for p := range after {
		if before[p] {
			t.Fatalf("pack %s with a large dictionary survived the repack unchanged", p)
		}
	}
	b5CheckAll(t, s, objs)
	for k := range deleted {
		if _, _, err := s.GetObject("b", k); err == nil {
			t.Fatalf("%s still readable after delete", k)
		}
	}
	if vr, err := s.Verify(true); err != nil || len(vr.Issues) != 0 {
		t.Fatalf("verify -deep after prune, gc and repack: %v %v", err, vr.Issues)
	}
}
