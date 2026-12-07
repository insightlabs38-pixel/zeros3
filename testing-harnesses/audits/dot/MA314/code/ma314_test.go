package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"testing"
	"time"
)

func TestMA314TreeExact(t *testing.T) {
	r := rand.New(rand.NewSource(314))
	in := make([]byte, 80)
	_, _ = r.Read(in)
	for i := 0; i < 28000; i++ {
		bits := uint32(i % 9)
		p := make([]uint16, 1<<bits)
		for k := range p {
			p[k] = uint16(1 + r.Intn(2047))
		}
		a, b := bytes.Clone(in[:i%81]), bytes.Clone(in[:i%81])
		d0 := rcDec{rng: r.Uint32(), code: r.Uint32(), in: a, pos: i % 86}
		d1 := d0
		d1.in = b
		p0, p1 := append([]uint16(nil), p...), append([]uint16(nil), p...)
		var v0, v1 uint32
		if i%2 == 0 {
			v0, v1 = d0.ma314TreeStock(p0, bits), d1.tree(p1, bits)
		} else {
			v0, v1 = d0.ma314ReverseStock(p0, bits), d1.reverse(p1, bits)
		}
		if v0 != v1 || d0.rng != d1.rng || d0.code != d1.code || d0.pos != d1.pos {
			t.Fatal(i, "arithmetic")
		}
		for k := range p0 {
			if p0[k] != p1[k] {
				t.Fatal(i, k, "model")
			}
		}
	}
}

func TestMA314CodecPairs(t *testing.T) {
	src, e := os.ReadFile("zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	r := rand.New(rand.NewSource(316))
	random := make([]byte, 128<<10)
	_, _ = r.Read(random)
	near := append([]byte(nil), random[:32<<10]...)
	for i := 0; i < 240; i++ {
		at := r.Intn((32 << 10) - 153)
		near = append(near, random[at:at+153]...)
	}
	fn := []func([]byte, int, []byte, *lzrcModel) error{ma314DecodeStock, lzrcDecode, ma314DecodeStock, ma314DecodeTreeOnly}
	for mode, data := range [][]byte{random, src[12<<10 : 124<<10], bytes.Repeat([]byte("content addressed blocks with checksum and metadata\n"), 2400), near, near[32<<10:], src[288<<10 : 410<<10], src[704<<10 : 825<<10], src[1100<<10 : 1252<<10]} {
		var dict []byte
		e := newLZRCEncoder()
		if mode == 4 {
			dict = random[:32<<10]
			e.setDict(dict, nil)
		}
		enc, ok := e.encodeBlock(nil, data, len(data)*2+128)
		if !ok {
			t.Fatal(mode, "encode")
		}
		w := make([]byte, len(dict)+len(data))
		copy(w, dict)
		var stock, model lzrcModel
		stock.reset()
		if err := ma314DecodeStock(w, len(dict), enc, &stock); err != nil || !bytes.Equal(w[len(dict):], data) {
			t.Fatal(mode, err)
		}
		for _, n := range []int{4, len(enc) / 2, len(enc) - 1} {
			a, b := w[:len(w)], bytes.Clone(w)
			m0, m1 := stock, stock
			m0.reset()
			m1.reset()
			e0, e1 := ma314DecodeStock(a, len(dict), enc[:n], &m0), lzrcDecode(b, len(dict), enc[:n], &m1)
			if e0 != e1 || m0 != m1 || !bytes.Equal(a, b) {
				t.Fatal("truncated verdict differs", mode, n)
			}
		}
		for round := 0; round < 7; round++ {
			for i := 0; i < 4; i++ {
				arm := (round + i) % 4
				at := time.Now()
				for k := 0; k < 24; k++ {
					model.reset()
					if e := fn[arm](w, len(dict), enc, &model); e != nil {
						t.Fatal(e)
					}
				}
				ns := time.Since(at).Nanoseconds()
				if model != stock || !bytes.Equal(w[len(dict):], data) {
					t.Fatal(mode, round, arm, "exact output or model differs")
				}
				fmt.Printf("MA314 %d %d %d %d %d\n", mode, round, arm, ns, len(enc))
			}
		}
	}
}
