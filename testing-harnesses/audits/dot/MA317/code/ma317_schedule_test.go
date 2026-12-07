package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"testing"
	"time"
)

func TestMA317ExactArithmetic(t *testing.T) {
	r := rand.New(rand.NewSource(313))
	in := make([]byte, 96)
	_, _ = r.Read(in)
	for i := 0; i < 100000; i++ {
		rng, code := r.Uint32(), r.Uint32()
		if i%7 == 0 {
			code = rng >> 1
		}
		n := uint32(i % 30)
		d := rcDec{rng: rng, code: code, in: in[:i%97], pos: i % 104}
		a, b, c := d, d, d
		v0, v1, v2 := a.ma317DirectStock(n), b.direct(n), c.ma317DirectLocal(n)
		if v0 != v1 || v0 != v2 || a.rng != b.rng || a.rng != c.rng || a.code != b.code || a.code != c.code || a.pos != b.pos || a.pos != c.pos {
			t.Fatal(i, v0, v1, v2, a, b, c)
		}
	}
}

func TestMA317DirectPairs(t *testing.T) {
	r := rand.New(rand.NewSource(314))
	fn := []func(*rcDec, uint32) uint32{(*rcDec).ma317DirectStock, (*rcDec).direct, (*rcDec).ma317DirectStock, (*rcDec).ma317DirectLocal}
	for _, n := range []uint32{2, 6, 12, 20} {
		input := make([]byte, 128)
		_, _ = r.Read(input)
		var states []rcDec
		for i := 0; i < 8192; i++ {
			states = append(states, rcDec{rng: 0x10000000 | r.Uint32(), code: r.Uint32(), in: input, pos: i % 83})
		}
		m := uint32(0)
		for round := 0; round < 7; round++ {
			for ix := 0; ix < 4; ix++ {
				arm := (ix + round) % 4
				at := time.Now()
				for i := 0; i < 32; i++ {
					for _, state := range states {
						m ^= fn[arm](&state, n)
					}
				}
				fmt.Printf("MA317P %d %d %d %d %d\n", n, round, arm, time.Since(at).Nanoseconds(), m)
			}
		}
	}
}

func TestMA317NativePairs(t *testing.T) {
	src, e := os.ReadFile("zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	r := rand.New(rand.NewSource(315))
	random := make([]byte, 128<<10)
	_, _ = r.Read(random)
	local := append([]byte(nil), random[:32<<10]...)
	for i := 0; i < 161; i++ {
		at := r.Intn((32 << 10) - 277)
		local = append(local, random[at:at+277]...)
	}
	for mode, data := range [][]byte{random, src[12<<10 : 124<<10], bytes.Repeat([]byte("content addressed blocks with checksum and metadata\n"), 2400), local, local[32<<10:], src[288<<10 : 410<<10], src[704<<10 : 825<<10], src[1100<<10 : 1252<<10]} {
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
		var model lzrcModel
		model.reset()
		ma317Calls, ma317Bits = 0, 0
		if err := ma317DecodeCount(w, len(dict), enc, &model); err != nil || !bytes.Equal(w[len(dict):], data) {
			t.Fatal(mode, err)
		}
		fmt.Printf("MA317C %d %d %d %d %d\n", mode, len(data), len(enc), ma317Calls, ma317Bits)
		var stock lzrcModel
		stock.reset()
		if err := lzrcDecode(w, len(dict), enc, &stock); err != nil || !bytes.Equal(w[len(dict):], data) || stock != model {
			t.Fatal(mode, err)
		}
		for _, n := range []int{4, len(enc) / 2, len(enc) - 1} {
			a, b := w[:len(w)], bytes.Clone(w)
			m0, m1 := stock, stock
			m0.reset()
			m1.reset()
			e0, e1 := ma317DecodeStock(a, len(dict), enc[:n], &m0), lzrcDecode(b, len(dict), enc[:n], &m1)
			if e0 != e1 || m0 != m1 || !bytes.Equal(a, b) {
				t.Fatal("truncated verdict differs", mode, n)
			}
		}
		fn := []func([]byte, int, []byte, *lzrcModel) error{ma317DecodeStock, lzrcDecode, ma317DecodeStock, ma317DecodeLocal}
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
				fmt.Printf("MA317N %d %d %d %d\n", mode, round, arm, time.Since(at).Nanoseconds())
			}
		}
	}
}
