package main

import (
	"bytes"
	"slices"
	"testing"
)

func TestLR37OrderControl(t *testing.T) {
	for _, n := range []int{640, 8192, lr37RowCap} {
		x := lr37Synthetic(n, "decimal")
		y := x
		y.rows = slices.Clone(x.rows)
		slices.SortFunc(y.rows, func(a, b lr37Row) int { return bytes.Compare(a.key[:], b.key[:]) })
		y.old = lr37Old(y.rows)
		before := make(map[[16]byte]lr37Cost, len(x.rows))
		for _, v := range x.rows {
			before[v.key] = lr37CostOf(v)
		}
		for _, v := range y.rows {
			if q, ok := before[v.key]; !ok || q != lr37CostOf(v) {
				t.Fatal("ordering changed the data")
			}
		}
		for _, m := range lr37Modes {
			switch m.name {
			case "stock", "column", "xor", "scale", "key-xor", "key-scale", "scale-gate":
			default:
				continue
			}
			natural, a := lr37PackMode(t, x, m)
			sha, b := lr37PackMode(t, y, m)
			aa, ok := lr37Decode(a)
			bb, ok2 := lr37Decode(b)
			if !ok || !ok2 || !slices.Equal(aa, x.rows) || !slices.Equal(bb, y.rows) {
				t.Fatal("loss of bit/order exactness")
			}
			t.Logf("LR37ORDER rows=%d coder=%s ordered=%d sha_ordered=%d ordered_payload=%d sha_payload=%d", n, m.name, len(natural), len(sha), len(a), len(b))
		}
	}
}
