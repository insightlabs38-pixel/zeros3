package main

import (
	"bytes"
	"math/rand"
	"testing"
)

func sample57(b []byte) ([]cmd, []byte, []byte) {
	first := cmd{0, 4, 0}
	cs := []cmd{first}
	body := []byte("aC?4")
	for i, x := range b {
		var c cmd
		switch x % 8 {
		case 0, 4, 5, 6, 7:
			n := 1 + int(x%34)
			k := uint8(x % 8)
			if k > 0 && k-3 <= minForm(uint32(n)) {
				k = 0
			}
			c = cmd{k, uint32(n), 0}
			for j := 0; j < n; j++ {
				body = append(body, byte(i+j*int(x)))
			}
		default:
			k := uint8(1 + x%3)
			n := 1 + uint32(x%64)
			c = cmd{k, n, 1 + uint32(int(x)%len(body))}
			if k == 1 {
				c.l = 4 + n%8
			}
			for j := uint32(0); j < c.l; j++ {
				body = append(body, body[len(body)-int(c.o)])
			}
		}
		cs = append(cs, c)
	}
	out := uv(nil, uint64(len(body)))
	at := 0
	for _, c := range cs {
		var e error
		out, at, e = appendNative(out, body, c, at)
		if e != nil {
			panic(e)
		}
	}
	return cs, body, out
}

func TestLR57Archive(t *testing.T) {
	for _, n := range []int{0, 4, 7, 8, 12, 64, 160, 1024} {
		in := make([]byte, n)
		rng := rand.New(rand.NewSource(57005 + int64(n)))
		rng.Read(in)
		cs, body, out := sample57(in)
		for _, m := range modes {
			for _, c := range codecs {
				for _, target := range []int{0, 33, 128, 4096} {
					b, _ := build(cs, partition(cs, target, len(body)), len(body), len(out), m, c)
					r := &counter{rd: bytes.NewReader(b)}
					a, e := openArc(r, len(b))
					if e != nil {
						t.Fatal(n, m, c, target, e)
					}
					for _, i := range []int{0, len(out) / 2, len(out) - 1, len(out)} {
						k := min(77, len(out)-i)
						x, e := a.readRange(r, body, i, k)
						if e != nil || !bytes.Equal(x, out[i:i+k]) {
							t.Fatal(n, m, c, target, i, e)
						}
					}
					probe := bytes.Clone(b)
					probe[len(probe)-1] ^= 1
					rn := &counter{rd: bytes.NewReader(probe)}
					can, e := openArc(rn, len(probe))
					if e == nil {
						_, e = can.readRange(rn, body, len(out)-1, 1)
						if e == nil {
							t.Fatal("changed payload accepted", n, m, c, target)
						}
					}
				}
			}
		}
	}
}

func FuzzLR57Exact(f *testing.F) {
	f.Add([]byte{0, 63, 67, 8, 10, 96, 11, 0, 1, 5})
	f.Add([]byte{255, 13, 90, 101, 108, 93, 22})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, in []byte) {
		if len(in) > 160 {
			return
		}
		cs, body, out := sample57(in)
		for _, m := range modes {
			w := enc(cs, m)
			x, e := dec(w, m, len(cs))
			if e != nil || len(x) != len(cs) {
				t.Fatal(m, e)
			}
			for j, v := range x {
				if v != cs[j] {
					t.Fatal(m, j, v, cs[j])
				}
			}
			k := 0
			if len(in) > 0 {
				k = int(in[0])
			}
			p, _ := build(cs, partition(cs, k, len(body)), len(body), len(out), m, "raw")
			r := &counter{rd: bytes.NewReader(p)}
			a, e := openArc(r, len(p))
			if e != nil {
				t.Fatal(m, e)
			}
			offset := k % len(out)
			k = min(max(1, k), len(out)-offset)
			b, e := a.readRange(r, body, offset, k)
			if e != nil || !bytes.Equal(b, out[offset:offset+k]) {
				t.Fatal(m, offset, k, e)
			}
		}
	})
}
func BenchmarkLR57Cold(b *testing.B) {
	cs, body, out := sample57(bytes.Repeat([]byte{65, 99, 81, 21, 18, 8, 9, 27}, 256))
	for _, m := range modes {
		for _, target := range []int{0, 4096} {
			p, _ := build(cs, partition(cs, target, len(body)), len(body), len(out), m, "z9")
			b.Run(m+"/"+string(rune('a'+target/4096)), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					r := &counter{rd: bytes.NewReader(p)}
					a, e := openArc(r, len(p))
					if e != nil {
						b.Fatal(e)
					}
					got, e := a.readRange(r, body, len(out)/2, min(512, len(out)/2))
					if e != nil || len(got) == 0 {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
