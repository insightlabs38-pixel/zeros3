// Package protect holds the portable algorithms of the F37 audit: GF(2^8)
// linear erasure codes (replication, XOR, Reed-Solomon, locally repairable
// codes), layouts that place variable-size storage units into stripes
// (padded, size-grouped, column-interleaved stream), selection policies, a
// failure evaluator that maps lost byte ranges to lost chunks and roots, and
// cost models. It imports nothing outside the Go standard library and knows
// nothing about the ZeroS3 engine; lab adapters translate engine state into
// the Inventory type defined here.
package protect

// GF(2^8) with the polynomial x^8+x^4+x^3+x^2+1 (0x11d), generator 2.
var (
	gfExp [512]byte
	gfLog [256]byte
	// gfMulTab[c] is the 256-entry product table of constant c.
	gfMulTab [256][256]byte
)

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		gfExp[i] = byte(x)
		gfLog[x] = byte(i)
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11d
		}
	}
	for i := 255; i < 512; i++ {
		gfExp[i] = gfExp[i-255]
	}
	for a := 0; a < 256; a++ {
		for b := 0; b < 256; b++ {
			gfMulTab[a][b] = gfMul(byte(a), byte(b))
		}
	}
}

func gfMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return gfExp[int(gfLog[a])+int(gfLog[b])]
}

func gfInv(a byte) byte {
	if a == 0 {
		panic("gf: inverse of 0")
	}
	return gfExp[255-int(gfLog[a])]
}

// mulAdd computes dst ^= c*src over len(src) bytes (dst at least as long).
func mulAdd(dst, src []byte, c byte) {
	switch c {
	case 0:
		return
	case 1:
		xorBytes(dst, src)
		return
	}
	t := &gfMulTab[c]
	dst = dst[:len(src)]
	for i, v := range src {
		dst[i] ^= t[v]
	}
}

// xorBytes computes dst ^= src, eight bytes at a time.
func xorBytes(dst, src []byte) {
	n := len(src)
	dst = dst[:n]
	i := 0
	for ; i+8 <= n; i += 8 {
		d := uint64(dst[i]) | uint64(dst[i+1])<<8 | uint64(dst[i+2])<<16 | uint64(dst[i+3])<<24 |
			uint64(dst[i+4])<<32 | uint64(dst[i+5])<<40 | uint64(dst[i+6])<<48 | uint64(dst[i+7])<<56
		s := uint64(src[i]) | uint64(src[i+1])<<8 | uint64(src[i+2])<<16 | uint64(src[i+3])<<24 |
			uint64(src[i+4])<<32 | uint64(src[i+5])<<40 | uint64(src[i+6])<<48 | uint64(src[i+7])<<56
		d ^= s
		dst[i], dst[i+1], dst[i+2], dst[i+3] = byte(d), byte(d>>8), byte(d>>16), byte(d>>24)
		dst[i+4], dst[i+5], dst[i+6], dst[i+7] = byte(d>>32), byte(d>>40), byte(d>>48), byte(d>>56)
	}
	for ; i < n; i++ {
		dst[i] ^= src[i]
	}
}

// matrix is a dense GF(2^8) matrix, row-major.
type matrix [][]byte

func newMatrix(r, c int) matrix {
	m := make(matrix, r)
	for i := range m {
		m[i] = make([]byte, c)
	}
	return m
}

// invert returns the inverse of the square matrix a, or false if singular.
func (a matrix) invert() (matrix, bool) {
	n := len(a)
	w := newMatrix(n, 2*n)
	for i := 0; i < n; i++ {
		copy(w[i], a[i])
		w[i][n+i] = 1
	}
	for col := 0; col < n; col++ {
		p := -1
		for r := col; r < n; r++ {
			if w[r][col] != 0 {
				p = r
				break
			}
		}
		if p < 0 {
			return nil, false
		}
		w[col], w[p] = w[p], w[col]
		inv := gfInv(w[col][col])
		for j := range w[col] {
			w[col][j] = gfMul(w[col][j], inv)
		}
		for r := 0; r < n; r++ {
			if r != col && w[r][col] != 0 {
				f := w[r][col]
				for j := range w[r] {
					w[r][j] ^= gfMul(f, w[col][j])
				}
			}
		}
	}
	out := newMatrix(n, n)
	for i := 0; i < n; i++ {
		copy(out[i], w[i][n:])
	}
	return out, true
}
