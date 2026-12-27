package main

type crcMatrix2410 [32]uint32

func crcApply2410(m *crcMatrix2410, x uint32) (r uint32) {
	for j := 0; x != 0; j++ {
		if x&1 != 0 {
			r ^= m[j]
		}
		x >>= 1
	}
	return
}
func crcSquare2410(m *crcMatrix2410) (s crcMatrix2410) {
	for i := range s {
		s[i] = crcApply2410(m, m[i])
	}
	return
}

type crcShifter2410 [64]crcMatrix2410

func newShift2410(poly uint32) (s crcShifter2410) {
	var bit crcMatrix2410
	bit[0] = poly
	for i := 1; i < 32; i++ {
		bit[i] = 1 << uint(i-1)
	}
	two := crcSquare2410(&bit)
	four := crcSquare2410(&two)
	s[0] = crcSquare2410(&four)
	for i := 1; i < len(s); i++ {
		s[i] = crcSquare2410(&s[i-1])
	}
	return
}
func (s *crcShifter2410) shift(x uint32, n int64) uint32 {
	if n < 0 {
		panic("negative length")
	}
	for j := 0; n != 0; j++ {
		if n&1 != 0 {
			x = crcApply2410(&s[j], x)
		}
		n >>= 1
	}
	return x
}
func (s *crcShifter2410) join(a, b uint32, n int64) uint32 { return s.shift(a, n) ^ b }
