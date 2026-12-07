package main

import (
	"bytes"
	"math/rand"
	"os"
	"testing"
)

func TestMA313SelectedBlockExact(t *testing.T) {
	r := rand.New(rand.NewSource(316))
	src, e := os.ReadFile("zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 12; i++ {
		dict := make([]byte, 32768)
		_, _ = r.Read(dict)
		n := 17 + i*4009
		off := 8192 + i*65408
		data := append([]byte(nil), src[off:off+n]...)
		if i%3 == 0 {
			for j := 0; j+241 < len(data); j += 713 {
				take := r.Intn(len(dict) - 241)
				copy(data[j:j+241], dict[take:take+241])
			}
		}
		if i%2 == 0 {
			dict = nil
		}
		e := newLZRCEncoder()
		e.setDict(dict, nil)
		enc, ok := e.encodeBlock(nil, data, len(data)*2+128)
		if !ok {
			t.Fatal(i, "encode")
		}
		for _, length := range []int{len(enc), max(1, len(enc)/2), len(enc) - 1} {
			b := make([]byte, len(dict)+len(data))
			copy(b, dict)
			a := bytes.Clone(b)
			var m0, m1 lzrcModel
			m0.reset()
			m1.reset()
			e0, e1 := ma313DecodeStock(a, len(dict), enc[:length], &m0), lzrcDecode(b, len(dict), enc[:length], &m1)
			if e0 != e1 || m0 != m1 || !bytes.Equal(a, b) {
				t.Fatal(i, length, e0, e1)
			}
			if length == len(enc) && (e1 != nil || !bytes.Equal(b[len(dict):], data)) {
				t.Fatal(i, e1)
			}
		}
	}
}
