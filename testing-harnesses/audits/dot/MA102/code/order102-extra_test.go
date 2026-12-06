package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestMA102CheckedOrder(t *testing.T) {
	count := 0
	for _, n := range []int{0, 1, 2, 31, 511, 512, 4096} {
		for _, common := range []int{0, 1, 7, 24} {
			for _, duplicate := range []bool{false, true} {
				ids := ma100IDs(n, common)
				if duplicate && n > 1 {
					ids[n-1] = ids[0]
				}
				for s := repDXSpString; s <= repDXSpMethod; s++ {
					order, e := repDXcheckedOrder(s, ids)
					old := repDXcheckUnique(s, ids)
					if fmt.Sprint(e) != fmt.Sprint(old) {
						t.Fatal(n, s, e, old)
					}
					if e != nil {
						continue
					}
					for k := 1; k <= 4; k++ {
						ref := repIXNewPrefixIndex(ids, k)
						got := repIXPrefixFromOrder(ids, k, append([]uint32(nil), order...))
						for i := range ids {
							a, ae := got.Put(nil, uint32(i))
							b, be := ref.Put(nil, uint32(i))
							if !bytes.Equal(a, b) || fmt.Sprint(ae) != fmt.Sprint(be) {
								t.Fatal("wrong prefix", n, s, k, i)
							}
							if v, rest, e := got.Get(a); e != nil || len(rest) != 0 || v != uint32(i) {
								t.Fatal("read changed", i, e)
							}
							count++
						}
					}
				}
			}
		}
	}
	t.Logf("unique order and encoded token matches: %d", count)
}
