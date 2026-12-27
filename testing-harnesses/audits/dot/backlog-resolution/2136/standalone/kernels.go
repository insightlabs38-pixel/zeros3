package main
import("sync";"encoding/binary";"crypto/subtle")
var protGF = sync.OnceValue(func() (t struct {
	exp [510]byte
	log [256]int
}) {
	x := 1
	for i := range 255 {
		t.exp[i], t.exp[i+255] = byte(x), byte(x)
		t.log[x] = i
		if x <<= 1; x&0x100 != 0 {
			x ^= 0x11d
		}
	}
	return t
})

func protMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	t := protGF()
	return t.exp[t.log[a]+t.log[b]]
}

func protInv(a byte) byte {
	t := protGF()
	return t.exp[255-t.log[a]]
}

// protCoef is the generator's row r (0..k-1 identity, k+i parity i) at data column j.
func protCoef(k, r, j int) byte {
	if r < k {
		if r == j {
			return 1
		}
		return 0
	}
	return protGF().exp[(r-k)*(k-1-j)%255]
}

// protMulAdd sets dst ^= c*src over the length of src.
func protMulAdd(dst, src []byte, c byte) {
	switch c {
	case 0:
	case 1:
		subtle.XORBytes(dst[:len(src)], dst[:len(src)], src)
	default:
		g := protGF()
		var t [256]byte
		for x := 1; x < 256; x++ {
			t[x] = g.exp[g.log[c]+g.log[x]]
		}
		dst = dst[:len(src)]
		for i, v := range src {
			dst[i] ^= t[v]
		}
	}
}

// protDouble multiplies acc by 2 in place, eight bytes at a time.
func protDouble(acc []byte) {
	n := len(acc) &^ 7
	for i := 0; i < n; i += 8 {
		v := binary.LittleEndian.Uint64(acc[i:])
		binary.LittleEndian.PutUint64(acc[i:], v<<1&0xfefefefefefefefe^v>>7&0x0101010101010101*0x1d)
	}
	for i := n; i < len(acc); i++ {
		acc[i] = acc[i]<<1 ^ acc[i]>>7*0x1d
	}
}

