package main

import (
	"slices"
	"strings"
	"testing"
)

func TestMA728IteratorExact(t *testing.T) {
	long := "b\x00" + strings.Repeat("c", 96)
	blocks := [][]nsKV[int]{{{k: "a", v: 1}, {k: "b", v: 0}}, {{k: long, v: 2}, {k: "z", v: 3}, {k: "\xff", v: 0}}}
	defer func() { ma728Singleton = false }()
	for _, input := range [][][]nsKV[int]{nil, blocks} {
		for _, seek := range []string{"", "a", "b", long, "w", "zz", "\xff\x00"} {
			var want []nsKV[int]
			for _, alt := range []bool{false, true} {
				ma728Singleton = alt
				v := newNSView[int](nil, "", func(i int) bool { return i == 0 }, nil, input)
				v.seek(seek)
				var got []nsKV[int]
				for v.next() {
					x, e := v.value()
					if e != nil || v.from != 0 {
						t.Fatalf("value %v %v", x, e)
					}
					got = append(got, nsKV[int]{k: string(v.key), v: x})
				}
				if v.err != nil || v.next() {
					t.Fatalf("past end %v", v.err)
				}
				if !alt {
					want = got
				} else if !slices.Equal(got, want) {
					t.Fatalf("%q %+v != %+v", seek, got, want)
				}
			}
		}
	}
	ma728Singleton = true
	v := newNSView[int](nil, "", func(i int) bool { return i == 0 }, nil, blocks)
	if !v.next() {
		t.Fatal("missing row")
	}
	v.key[0] = '!'
	if blocks[0][0].k != "a" || !v.next() || string(v.key) != long {
		t.Fatal("key scratch or tombstone semantics")
	}
}
