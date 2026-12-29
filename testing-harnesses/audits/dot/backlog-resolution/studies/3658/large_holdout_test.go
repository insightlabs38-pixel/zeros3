package main

import (
	"math/rand"
	"reflect"
	"testing"
)

func TestBacklogNativeMixedStateOverlay3658(t *testing.T) {
	r := rand.New(rand.NewSource(3658))
	makeRows := func() []volRow {
		var rows []volRow
		var pos uint64
		for j := 0; j < r.Intn(48); j++ {
			pos += uint64(r.Intn(8))
			n := uint64(1 + r.Intn(16))
			kind := uint8(r.Intn(3))
			x := volRow{start: pos, n: n, kind: kind}
			if kind == volData {
				x.clen = uint32(n << 12)
				x.log = 12
				x.sum[0] = byte(j + 1)
			}
			rows = append(rows, x)
			pos += n
		}
		return rows
	}
	state := func(rows []volRow) []volStateExtent {
		var out []volStateExtent
		for _, x := range rows {
			if x.kind != volHole {
				var e error
				out, e = volAppendState(out, volStateExtent{x.start, x.end(), x.kind}, 1<<14)
				if e != nil {
					t.Fatal(e)
				}
			}
		}
		return out
	}
	for i := 0; i < 20000; i++ {
		base, top := makeRows(), makeRows()
		want := state(volMerge(base, top))
		got, e := volMergeState(state(base), top, 1<<14)
		if e != nil || len(want) != len(got) {
			t.Fatalf("overlay case %d shape %v %v %v", i, want, got, e)
		}
		for j := range want {
			if !reflect.DeepEqual(want[j], got[j]) {
				t.Fatal("exact state overlay", i, j, want[j], got[j])
			}
		}
	}
	_, e := volMergeState(nil, []volRow{{start: 0, n: 1, kind: volData}, {start: 2, n: 1, kind: volZero}}, 1)
	if e == nil {
		t.Fatal("summary range budget accepted")
	}
}
