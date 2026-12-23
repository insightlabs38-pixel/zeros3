// Explicit frozen Q24 approximation of a symmetric inverse normal CDF.
// This is not NumPy/Go's standard normal RNG. No native ZeroS3 format is changed.
package quantile

import (
	_ "embed"
	"encoding/binary"
	"math/bits"
)

//go:embed q24.bin
var table []byte

const Mask53 = (uint64(1) << 53) - 1

func offset(k int) int {
	if k < 6 {
		return (1 << k) - 1 + k
	}
	return 69 + (k-6)*65
}
func qAt(i int) int32 { return int32(binary.LittleEndian.Uint32(table[4*i : 4*i+4])) }
func NormalQ24(u uint64) int32 {
	if u > Mask53 {
		panic("53-bit input required")
	}
	t := 2*min(u, Mask53-u) + 1
	k := bits.Len64(t) - 1
	shift := max(k-6, 0)
	base := uint64(1) << k
	j := int((t - base) >> shift)
	rem := (t - base) & ((uint64(1) << shift) - 1)
	a, b := qAt(offset(k)+j), qAt(offset(k)+j+1)
	var q int32 = a
	if shift > 0 {
		hi, lo := bits.Mul64(uint64(a-b), rem)
		lo, c := bits.Add64(lo, uint64(1)<<(shift-1), 0)
		hi += c
		q -= int32(hi<<(64-shift) | lo>>shift)
	}
	if u < uint64(1)<<52 {
		return -q
	}
	return q
}
func CounterQ24(i, seed uint64) int32 {
	z := seed + (i+1)*0x9e3779b97f4a7c15
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return NormalQ24((z ^ (z >> 31)) >> 11)
}
