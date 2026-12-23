package main

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestAstraFrameInflation(t *testing.T) {
	// A literal, a highly compressed input that grows several times and
	// a program much larger than its output. The estimate is never a limit.
	for _, n := range []int{127, 128, 16383, 16384, 511 << 10} {
		for _, many := range []bool{false, true} {
			b := genRandomBytes(int64(n), n)
			var plain []byte
			if many {
				for _, v := range b {
					plain = append(plain, 0, 1, v)
				}
			} else {
				plain = binary.AppendUvarint([]byte{0}, uint64(n))
				plain = append(plain, b...)
			}
			payload := xdDeflate(plain, 6)
			h := xdHeader{ver: xdVersion, frames: []xdFrame{{span: int64(n), mode: xdModeDeflate, plen: int64(len(payload))}}}
			p, err := xdLowerFrame(&h, 0, payload, nil)
			if err != nil || !bytes.Equal(p.data, plain) || !many && cap(p.data) != len(plain) {
				t.Fatalf("span %d many=%v err=%v", n, many, err)
			}
			h.frames[0].plen--
			if _, err = xdLowerFrame(&h, 0, payload[:len(payload)-1], nil); err != errDelta {
				t.Fatal("truncation", err)
			}
		}
	}
	plain := binary.AppendUvarint([]byte{0}, 2<<20)
	plain = append(plain, make([]byte, 2<<20)...)
	payload := xdDeflate(plain, 6)
	h := xdHeader{ver: xdVersion, frames: []xdFrame{{span: 2 << 20, mode: xdModeDeflate, plen: int64(len(payload))}}}
	p, err := xdLowerFrame(&h, 0, payload, nil)
	if err != nil || !bytes.Equal(p.data, plain) {
		t.Fatal("growth", err)
	}
	h.frames[0].span = 1
	if _, err = xdLowerFrame(&h, 0, payload, nil); err != errDelta {
		t.Fatal("limit", err)
	}
}
