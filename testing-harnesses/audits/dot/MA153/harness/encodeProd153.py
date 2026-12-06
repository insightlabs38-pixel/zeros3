#!/usr/bin/env python3
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
a='''func (tt *tierTargets) of(sum [32]byte) (chunkWant, bool) {
	var hx [64]byte
	hex.Encode(hx[:], sum[:])
	w, ok := tt.want[string(hx[:])]
	return w, ok
}'''
b='''// tierDigestHexPairs153 writes four bytes' lowercase hex digits at once.
// The target map remains string-keyed; root ingestion and reporting
// do not build or retain another digest index.
var tierDigestHexPairs153 = func() (pairs [256]uint16) {
	const alphabet = "0123456789abcdef"
	for i := range pairs {
		pairs[i] = uint16(alphabet[i>>4]) | uint16(alphabet[i&15])<<8
	}
	return
}()

func (tt *tierTargets) of(sum [32]byte) (chunkWant, bool) {
	var hx [64]byte
	for i := 0; i < len(sum); i += 4 {
		w := uint64(tierDigestHexPairs153[sum[i]]) |
			uint64(tierDigestHexPairs153[sum[i+1]])<<16 |
			uint64(tierDigestHexPairs153[sum[i+2]])<<32 |
			uint64(tierDigestHexPairs153[sum[i+3]])<<48
		binary.LittleEndian.PutUint64(hx[i*2:], w)
	}
	w, ok := tt.want[string(hx[:])]
	return w, ok
}'''
assert s.count(a)==1
dst.write_text(s.replace(a,b))
