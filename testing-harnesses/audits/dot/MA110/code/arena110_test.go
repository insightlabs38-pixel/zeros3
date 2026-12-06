package main

import (
	"encoding/binary"
	"reflect"
	"testing"
)

func TestMA110Arena(t *testing.T) {
	var arena repCLTokenArena
	var refs, alts []repCLBody
	for i := range 2400 {
		count := i % 19
		if i%23 == 0 {
			count = 1025 + i%61
		}
		b := make([]byte, 12+5*count)
		b[0] = 3
		b[1] = 0x30
		binary.LittleEndian.PutUint32(b[4:], uint32(5*count))
		for j := range count {
			off := 12 + j*5
			b[off] = 0x28
			binary.LittleEndian.PutUint32(b[off+1:], 0x06000000+uint32(1+i+j))
		}
		if i%3 == 0 && count > 0 {
			b[len(b)-1] = 0x03
		}
		strict := i%2 == 0
		x, xok := repCLParseBody(b, 0, strict)
		y, yok := repCLParseBodyArena(b, 0, strict, &arena)
		y.Toks = arena.finish(y.Toks)
		if xok != yok || !reflect.DeepEqual(x, y) {
			t.Fatal(i, "geometry")
		}
		if cap(y.Toks) != len(y.Toks) {
			t.Fatal(i, "view crosses slab")
		}
		refs, alts = append(refs, x), append(alts, y)
	}
	if !reflect.DeepEqual(refs, alts) {
		t.Fatal("retained snapshots changed")
	}
}
