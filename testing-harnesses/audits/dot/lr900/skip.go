package cdc

import "encoding/binary"

type scanner func([]byte, uint64, uint64) (int, uint64)

func prefixGate(p []byte, h, mask uint64) (int, uint64) {
	if len(p) < 80 || mask>>16 != 0 {
		return cdcScan(p, h, mask)
	}
	w := uint64(p[0]) * 0x0101010101010101
	if binary.LittleEndian.Uint64(p[:8]) != w || binary.LittleEndian.Uint64(p[8:16]) != w ||
		binary.LittleEndian.Uint64(p[16:24]) != w || binary.LittleEndian.Uint64(p[24:32]) != w {
		return cdcScan(p, h, mask)
	}
	k, q := cdcScan(p[:16], h, mask)
	if k >= 0 {
		return k, q
	}
	n := 32
	for ; len(p)-n >= 32; n += 32 {
		b := p[n : n+32]
		if binary.LittleEndian.Uint64(b[:8]) != w || binary.LittleEndian.Uint64(b[8:16]) != w ||
			binary.LittleEndian.Uint64(b[16:24]) != w || binary.LittleEndian.Uint64(b[24:32]) != w {
			break
		}
	}
	for ; len(p)-n >= 8; n += 8 {
		if binary.LittleEndian.Uint64(p[n:n+8]) != w {
			break
		}
	}
	z := -gearTable[p[0]]
	q = z + ((q - z) << uint(n-16))
	j, q := cdcScan(p[n:], q, mask)
	if j >= 0 {
		j += n
	}
	return j, q
}

func eachKiB(p []byte, h, mask uint64) (int, uint64) {
	for at := 0; at < len(p); {
		end := min(at+1024, len(p))
		j, next := prefixGate(p[at:end], h, mask)
		if j >= 0 {
			return at + j, next
		}
		at, h = end, next
	}
	return -1, h
}
