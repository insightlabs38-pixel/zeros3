package main

import (
	"errors"
	"testing"
)

func TestMA4238Boundary(t *testing.T) {
	id := ncNumcoreID{15}
	o := &ncNumcoreObject{FileLen: 48, FileSHA: id, T: []ncNumcoreTDir{
		{Off: 8, Len: 12, DT: ncNumcoreDF32, Win: 2, W: make([]ncNumcoreWDir, 2)},
		{Off: 24, Len: 16, DT: ncNumcoreDRaw, Win: 16, W: make([]ncNumcoreWDir, 1)},
	}}
	for _, tc := range []struct {
		at     int64
		tensor int
		win    int64
		ok     bool
	}{
		{-1, 0, 0, false}, {0, 0, 0, false}, {8, 0, 0, false}, {9, 0, 0, true}, {15, 0, 0, true},
		{16, 0, 0, false}, {17, 0, 1, true}, {19, 0, 1, true}, {20, 0, 0, false}, {21, 0, 0, false},
		{24, 0, 0, false}, {25, 1, 0, true}, {39, 1, 0, true}, {40, 0, 0, false}, {48, 0, 0, false},
	} {
		k, ok := o.ma4238Boundary(tc.at)
		if ok != tc.ok || ok && (k.id != id || k.ti != tc.tensor || k.k != tc.win) {
			t.Fatal("boundary", tc, k, ok)
		}
	}
	// Do not allow the prior authenticated slice to survive either a failed
	// adjacent request or a failed request at a different offset.
	for _, off := range []int64{9, 10} {
		b := &authZN7Body{obj: o, ma4238Carry: ncNumcore_winEnt{ncNumcore_winKey{id, 0, 0}, []byte{3}}, ma4238Until: 9}
		data, _, e := b.ma4238Range(off, 99)
		if !errors.Is(e, ncNumcoreErrRange7) || data != nil || b.ma4238Carry.data != nil || b.ma4238Until != 0 {
			t.Fatal("failed read retained verified state", off, e)
		}
	}
}
