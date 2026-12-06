package main

import (
	"bytes"
	"testing"
)

func FuzzPD126Pricing(f *testing.F) {
	f.Add([]byte("objects/pack/abc-012345"), []byte("objects/pack/abc-012345"), uint16(13))
	f.Add([]byte{}, []byte{}, uint16(0))
	f.Add([]byte{0, 255, 1, 7, 0, 255, 1, 7}, []byte{1, 7, 0, 255}, uint16(5))
	f.Fuzz(func(t *testing.T, raw, dict []byte, k uint16) {
		if len(raw) > 4096 || len(dict) > 32768 {
			return
		}
		a, b := new(stockPDEncoder), new(pdEncoder)
		var x *stockPDContext
		var y *pdContext
		if len(dict) > 0 {
			x = newStockPDContext(dict)
			y = newPDContext(dict)
		}
		limit := int(k) % 4352
		original, oa := a.Encode(nil, x, raw, limit)
		got, ob := b.Encode(nil, y, raw, limit)
		n, ok := b.Size(y, raw, limit)
		if oa != ob || ok != oa || !bytes.Equal(original, got) || ok && n != len(original) {
			t.Fatal("stock, candidate, or size path disagree")
		}
	})
}
