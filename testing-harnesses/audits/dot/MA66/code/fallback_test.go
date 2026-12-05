package main

import (
	"slices"
	"testing"
)

func TestMA66DisorderedLargeBucket(t *testing.T) {
	f := make([][]rsFeat, 601)
	lev := make([]uint8, len(f))
	hashes := [4]uint64{0x7011223300000000, 0x701122330000000f, 0x7011223300000010, 0x701122330000ffff}
	var want [4][]int32
	for i := range f {
		for k, h := range hashes {
			if (i+k)%9 == 0 {
				continue
			}
			f[i] = append(f[i], rsFeat{h, uint32(61*k + i%19), 7})
			want[k] = append(want[k], int32(i))
		}
	}
	x := newRSIndex(rsDefaultParams(), f, lev)
	for k, h := range hashes {
		if q := x.postings(h); !slices.Equal(q, want[k]) {
			t.Fatalf("large bucket did not preserve per-fingerprint content order at %d", k)
		}
	}
	if len(x.postings(hashes[2]+55)) != 0 {
		t.Fatal("nonmatching hash acquired postings inside disordered large bucket")
	}
}
