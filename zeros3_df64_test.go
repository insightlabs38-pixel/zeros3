package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"testing"
)

// df64Store puts n text objects of size bytes, repacks them into packs of about
// target bytes (blockLog > 0: restartable records) and resolves every chunk.
func df64Store(t *testing.T, n, size int, target int64, blockLog uint8) (*Store, [][32]byte, []packLoc, map[string][]byte) {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	for i := range n {
		k := fmt.Sprintf("o/%04d", i)
		want[k] = df64Text(uint64(i), size)
		_, err := s.PutObject("b", k, want[k], "application/octet-stream", nil)
		mustOK(t, err)
	}
	mustOK(t, s.Close())
	_, err = repackStore(dir, repackOptions{TargetBytes: target, MaxLivePercent: 100, Compress: true, Recompress: true, BlockLog: blockLog})
	mustOK(t, err)
	s, err = OpenStore(dir)
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	st := s.packSnap()
	var sums [][32]byte
	var locs []packLoc
	for k := range want {
		_, man, err := s.HeadObject("b", k)
		mustOK(t, err)
		for _, c := range man.Chunks {
			var sum [32]byte
			hex.Decode(sum[:], []byte(c.SHA256))
			loc, ok := packPrimary(s, st, nil, sum, c.Length)
			if !ok {
				t.Fatalf("%s: chunk not packed", k)
			}
			sums, locs = append(sums, sum), append(locs, loc)
		}
	}
	return s, sums, locs, want
}

func df64Refs(c *packFDCache) (refs int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, d := range c.m {
		refs += d.refs
	}
	return refs
}

// TestDF64SpanDescriptor: an uncached partial read of a restartable record borrows one
// descriptor from the store cache for its table and block reads, returns it, answers the
// exact bytes, and refuses a damaged block.
func TestDF64SpanDescriptor(t *testing.T) {
	g1CDCSpecific(t, "layout") // reads CDC chunks from their packs
	s, sums, locs, _ := df64Store(t, 24, 64<<10, 64<<20, 14)
	st := s.packSnap()
	var spans []int
	for k, l := range locs {
		if st.spanReadable(l) && l.logical >= 3<<14 {
			spans = append(spans, k)
		}
	}
	if len(spans) == 0 {
		t.Fatal("no restartable record")
	}
	whole := func(k int) []byte {
		d, err := st.readPackedT(sums[k], locs[k], nil, nil)
		mustOK(t, err)
		return d
	}
	// The first whole read loads the pack's dictionary into the process-wide cache; the
	// repack gate used to warm it as a side effect, which DF122's sealed carry skips.
	whole(spans[0])
	opens0, files0 := s.fds.opens.Load(), packOpens.Load()
	for _, k := range spans {
		data := whole(k)
		for _, off := range []int64{0, 1<<14 - 7, int64(locs[k].logical) - 4096} {
			got, at, isWhole, err := s.casReadSpan(sums[k], int64(locs[k].logical), off, 4096, nil)
			if err != nil || isWhole {
				t.Fatalf("span %d+4096 of %x: whole=%v err=%v", off, sums[k][:4], isWhole, err)
			}
			if !bytes.Equal(got[off-at:off-at+4096], data[off:off+4096]) {
				t.Fatalf("span %d+4096 of %x differs", off, sums[k][:4])
			}
		}
	}
	if n := s.fds.opens.Load() - opens0; n > int64(len(st.packs)) {
		t.Fatalf("spans opened %d descriptors for %d packs", n, len(st.packs))
	}
	if n := packOpens.Load() - files0; n != int64(len(spans)) { // only the reference whole reads open files
		t.Fatalf("spans opened %d pack files outside the cache", n-int64(len(spans)))
	}
	if r := df64Refs(&s.fds); r != 0 {
		t.Fatalf("%d descriptor references held after the spans", r)
	}
	// Damage one byte of the first block's payload: that span is refused, never served.
	k := spans[0]
	e := st.locEntry(sums[k], locs[k])
	path := st.packs[locs[k].pack].path
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	mustOK(t, err)
	head := make([]byte, e.recHdr()+int64(locs[k].stored))
	_, err = f.ReadAt(head, int64(locs[k].off)-e.recHdr())
	mustOK(t, err)
	blk, err := parsePackBlocksCodec(locs[k].codec, head[e.recHdr():], int(locs[k].stored), locs[k].logical)
	mustOK(t, err)
	pos := int64(locs[k].off) + int64(blk.offs[0]) + 1
	var one [1]byte
	_, err = f.ReadAt(one[:], pos)
	mustOK(t, err)
	one[0] ^= 0x5a
	_, err = f.WriteAt(one[:], pos)
	mustOK(t, err)
	mustOK(t, f.Close())
	s.purgeReadCaches()
	if _, _, _, err := s.casReadSpan(sums[k], int64(locs[k].logical), 0, 4096, nil); !errors.Is(err, errChunkCorrupt) {
		t.Fatalf("a damaged block: %v", err)
	}
	if r := df64Refs(&s.fds); r != 0 {
		t.Fatalf("%d descriptor references held after a failed span", r)
	}
}

// TestDF64HandlesBounded: a serving handle reading records of many packs holds at most
// packHandleSlots cached descriptors and releases all of them on close.
func TestDF64HandlesBounded(t *testing.T) {
	g1CDCSpecific(t, "layout")
	s, sums, locs, _ := df64Store(t, 64, 16<<10, 32<<10, 0)
	st := s.packSnap()
	if len(st.packs) <= packHandleSlots {
		t.Fatalf("only %d packs", len(st.packs))
	}
	h := &packHandles{fds: &s.fds}
	seen := map[int32]bool{}
	for k := range sums {
		got, err := s.casReadH(sums[k], nil, h)
		if err != nil || len(got) != int(locs[k].logical) {
			t.Fatalf("record %d: %v", k, err)
		}
		seen[locs[k].pack] = true
		if len(h.held) > packHandleSlots {
			t.Fatalf("handle holds %d descriptors", len(h.held))
		}
	}
	if len(seen) <= packHandleSlots {
		t.Fatalf("records covered only %d packs", len(seen))
	}
	h.close()
	if r := df64Refs(&s.fds); r != 0 {
		t.Fatalf("%d descriptor references held after close", r)
	}
}
