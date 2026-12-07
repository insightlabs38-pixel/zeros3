package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"
)

func ma425Program(n, shift int, relative bool) []byte {
	code := byte(1)
	if relative {
		code = 2
	}
	p := binary.AppendUvarint([]byte{code}, uint64(n)<<1|1)
	if relative {
		return binary.AppendVarint(p, int64(shift))
	}
	return binary.AppendUvarint(p, uint64(shift))
}
func TestMA425ShiftedCopies(t *testing.T) {
	b := b7Rand(425, 32<<10+8)
	read := func(i, n int) ([]byte, error) { return b[i : i+n], nil }
	for shift := range 8 {
		for _, rel := range []bool{false, true} {
			for _, n := range []int{1, 2, 7, 8, 9, 15, 16, 17, 31, 64, 255, 256, 257, 4096, 32767, 32768} {
				p := ma425Program(n, shift, rel)
				a, e := ma425Old(p, n, len(b), read)
				c, f := bitPatchApplyFrame(p, n, len(b), read)
				if e != nil || f != nil || !bytes.Equal(a, c) {
					t.Fatal("byte mismatch", n, shift, rel, e, f)
				}
			}
		}
	}
}

var ma425Keep []byte

func BenchmarkMA425ShiftedCopies(b *testing.B) {
	source := b7Rand(425, 32<<10+8)
	load := func(at, n int) ([]byte, error) { return source[at : at+n], nil }
	for _, n := range []int{16, 128, 4096, 32768} {
		for _, v := range []bool{false, true} {
			b.Run(fmt.Sprintf("bytes%d/word%t", n, v), func(b *testing.B) {
				run := ma425Old
				if v {
					run = bitPatchApplyFrame
				}
				p := ma425Program(n, 5, true)
				b.SetBytes(int64(n))
				b.ReportAllocs()
				for b.Loop() {
					a, e := run(p, n, len(source), load)
					if e != nil {
						b.Fatal(e)
					}
					ma425Keep = a
				}
			})
		}
	}
	ma425Keep = nil
}
