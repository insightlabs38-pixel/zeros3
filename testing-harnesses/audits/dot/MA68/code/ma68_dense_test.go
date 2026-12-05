package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func ma68GroupFootprint(t testing.TB, s *Store) (logical, allocated int64) {
	t.Helper()
	files, e := filepath.Glob(filepath.Join(s.agDir(), "*"+agSuffix))
	ma68OK(t, e)
	for _, f := range files {
		fi, e := os.Stat(f)
		ma68OK(t, e)
		logical += fi.Size()
		if st, ok := fi.Sys().(*syscall.Stat_t); ok {
			allocated += st.Blocks * 512
		}
	}
	return
}
func TestMA68DenseCompaction(t *testing.T) {
	for _, parts := range []int{1, 2, 6} {
		t.Run(fmt.Sprint(parts), func(t *testing.T) {
			s := ma68Store(t, 32<<10)
			fr := make([][]byte, 0, 3600)
			for i := range 3600 {
				fr = append(fr, ma68Record(t, i, parts, 1))
			}
			ma68OK(t, s.agAppend(fr, nil))
			for i := range 3 {
				before, phys := ma68GroupFootprint(t, s)
				rep, e := s.agCompact(false)
				ma68OK(t, e)
				after, now := ma68GroupFootprint(t, s)
				t.Logf("dense keyparts=%d cycle=%d group_count=%d before_B=%d after_B=%d allocated_before=%d allocated_after=%d rewritten_groups=%d copied_B=%d", parts, i, rep.Groups, before, after, phys, now, rep.Compacted, rep.BytesCopied)
				if os.Getenv("MA68_EXPECT_DENSE") == "1" && rep.Compacted != 0 {
					t.Fatal("all-live groups should not be churned in this fixture")
				}
			}
			first := ma68Verify(t, s, fr)
			other, e := OpenStoreShared(s.root)
			ma68OK(t, e)
			defer other.Close()
			if ma68Verify(t, other, fr) != first {
				t.Fatal("all-live fingerprint changed across reopen")
			}
			t.Logf("dense fingerprint=%x", first)
		})
	}
}

func TestMA68DenseTombsStillReclaim(t *testing.T) {
	s := ma68Store(t, 24<<10)
	frames := ma68Frames(t, 3600, 1, 1)
	ma68OK(t, s.agAppend(frames, nil))
	tombs := make([][]byte, len(frames))
	for i := range tombs {
		tombs[i] = agTomb(ma68SHA(i), 1)
	}
	ma68OK(t, s.agAppend(tombs, nil))
	rep, e := s.agCompact(false)
	ma68OK(t, e)
	if rep.TombsDropped == 0 || rep.Compacted == 0 {
		t.Fatalf("compaction stopped reclaiming obsolete tombs: %+v", rep)
	}
	other, e := OpenStoreShared(s.root)
	ma68OK(t, e)
	defer other.Close()
	for i := range tombs {
		c, _, e := other.agLoadRecord(ma68SHA(i))
		ma68OK(t, e)
		if c != nil {
			t.Fatal("retired record reappeared")
		}
	}
	t.Logf("tombs reclaimed=%d copied=%d groups=%d", rep.TombsDropped, rep.BytesCopied, rep.Compacted)
}
