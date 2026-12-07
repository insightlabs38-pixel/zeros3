package main

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestMA354ErrorPrecedence(t *testing.T) {
	st, loc, raw, sum := ma353Fixture(t, 12, maxPackedChunkBytes-11)
	if _, _, err := st.readPackedSpan(sum, loc, int64(len(raw)+1), 5, nil, nil); err == nil || !strings.Contains(err.Error(), "outside chunk") {
		t.Fatalf("unmodified table: %v", err)
	}
	f, err := os.OpenFile(st.packs[0].path, os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	// The caller requests the first block; the last table record is still required.
	off := int64(loc.off) + packBlockHeader + int64(((len(raw)+4095)/4096-1)*packBlockEntry)
	if _, err = f.WriteAt([]byte{0, 0, 0, 0}, off); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	for _, span := range [][2]int64{{0, 1}, {-1, 1}, {0, 0}, {int64(len(raw) + 1), 5}} {
		for _, w := range []*packWindows{nil, {}} {
			got, at, err := st.readPackedSpan(sum, loc, span[0], span[1], nil, w)
			if got != nil || at != 0 || !errors.Is(err, errChunkCorrupt) || !strings.Contains(err.Error(), "length is invalid") {
				t.Fatalf("%v: %d %d %v", span, len(got), at, err)
			}
		}
	}
}
