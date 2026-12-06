package main

import (
	"crypto/sha256"
	"encoding/binary"
	"testing"
)

func TestMA103TableDispatchLayout(t *testing.T) {
	h := sha256.New()
	cases := 0
	for op, info := range repDXops {
		if info.width == 0 {
			continue
		}
		for _, arg := range []byte{0, 7, 129, 255} {
			// NOP's high bytes are reserved for pseudo-payloads, covered below.
			if op == 0 && arg != 0 {
				continue
			}
			insn := make([]byte, 2*int(info.width))
			insn[0], insn[1] = byte(op), arg
			var buf [16]byte
			h.Write(insn)
			if e := repDXwalkInsns(insn, int(info.width), func(unit int, space repDXSpace, wide bool) error {
				binary.LittleEndian.PutUint64(buf[:8], uint64(unit))
				buf[8] = byte(space)
				if wide {
					buf[9] = 1
				} else {
					buf[9] = 0
				}
				h.Write(buf[:10])
				return nil
			}); e != nil {
				t.Fatal(op, info, e)
			}
			cases++
		}
	}
	for _, words := range [][]uint16{
		{repDXpayloadPacked, 1, 0, 0, 0, 0, 0},
		{repDXpayloadSparse, 1, 0, 0, 0, 0, 0},
		{repDXpayloadArray, 1, 1, 0, 0, 0},
	} {
		var raw []byte
		for _, w := range words {
			raw = binary.LittleEndian.AppendUint16(raw, w)
		}
		calls := 0
		if e := repDXwalkInsns(raw, len(words), func(int, repDXSpace, bool) error { calls++; return nil }); e != nil || calls != 0 {
			t.Fatal("payload", words, e, calls)
		}
		cases++
		h.Write(raw)
	}
	t.Logf("valid instruction layout controls: %d sha256 %x", cases, h.Sum(nil))
}
