package cdc

import "encoding/binary"

func phaseGate(p []byte, h, mask uint64, minHits int) (int, uint64) {
	if len(p) < 8192 || mask>>16 != 0 {
		return prefixGate(p, h, mask)
	}
	quarter := len(p) / 4
	matches := 0
	for n := range 4 {
		a := n * quarter
		q := p[a : a+16]
		w := uint64(q[0]) * 0x0101010101010101
		if binary.LittleEndian.Uint64(q[:8]) == w && binary.LittleEndian.Uint64(q[8:]) == w {
			matches++
			if matches >= minHits {
				return eachKiB(p, h, mask)
			}
		}
	}
	return prefixGate(p, h, mask)
}
func phaseAny(p []byte, h, mask uint64) (int, uint64)   { return phaseGate(p, h, mask, 1) }
func phaseDense(p []byte, h, mask uint64) (int, uint64) { return phaseGate(p, h, mask, 2) }
