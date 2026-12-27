package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"testing"
	"time"
)

const lanes2138 uint64 = 0x0101010101010101

func times8Word2138(v uint64) uint64 {
	// Every multiplication distributes a 0/1 indicator in each byte lane.
	return (v<<3)&0xf8f8f8f8f8f8f8f8 ^ ((v>>5)&lanes2138)*0x1d ^ ((v>>6)&lanes2138)*0x3a ^ ((v>>7)&lanes2138)*0x74
}
func times8Repeat2138(v uint64) uint64 {
	for range 3 {
		v = v<<1&0xfefefefefefefefe ^ v>>7&lanes2138*0x1d
	}
	return v
}
func recurrencePair2138(m *mrPair2138, d [][]byte, mode int) [][]byte {
	n := len(d[0])
	if n%8 != 0 {
		panic("reference full pages only")
	}
	p := make([][]byte, 4)
	for i := range p {
		p[i] = make([]byte, n)
	}
	u, v := make([]byte, n), make([]byte, n)
	rhs0, rhs1 := make([]byte, n), make([]byte, n)
	g := protGF()
	for j := range 2 {
		local := p[j+2]
		if mode == 0 {
			// Existing owner whole-buffer xtime and XOR kernels, with opposite traversal.
			clear(u)
			clear(v)
			for i := range 16 {
				for range 3 {
					protDouble(u)
					protDouble(v)
				}
				protMulAdd(u, d[j*16+i], 1)
				protMulAdd(v, d[j*16+15-i], 1)
				protMulAdd(local, d[j*16+i], 1)
			}
		} else {
			for off := 0; off < n; off += 8 {
				var a, b, l uint64
				for i := range 16 {
					x := binary.LittleEndian.Uint64(d[j*16+i][off:])
					y := binary.LittleEndian.Uint64(d[j*16+15-i][off:])
					if mode == 1 {
						a = times8Word2138(a)
						b = times8Word2138(b)
					} else {
						a = times8Repeat2138(a)
						b = times8Repeat2138(b)
					}
					a ^= x
					b ^= y
					l ^= x
				}
				binary.LittleEndian.PutUint64(u[off:], a)
				binary.LittleEndian.PutUint64(v[off:], b)
				binary.LittleEndian.PutUint64(local[off:], l)
			}
		}
		// u = sum(t^(15-i)*data_i), v = sum(t^i*data_i), t=2^3.
		protMulAdd(rhs0, u, g.exp[(255+j-15*3)%255])
		protMulAdd(rhs0, local, m.h[2][34+j])
		protMulAdd(rhs1, v, 1)
		protMulAdd(rhs1, local, m.h[3][34+j])
	}
	a := [][]byte{{m.h[2][32] ^ m.h[2][34], m.h[2][33] ^ m.h[2][35]}, {m.h[3][32] ^ m.h[3][34], m.h[3][33] ^ m.h[3][35]}}
	z, ok := inverse2138(a)
	if !ok {
		panic("proven coefficients")
	}
	for j := range 2 {
		protMulAdd(p[j], rhs0, z[j][0])
		protMulAdd(p[j], rhs1, z[j][1])
		protMulAdd(p[2+j], p[j], 1)
	}
	return p
}
func recurrenceImage2138(m *mrPair2138, d [][]byte, mode int) [][]byte {
	p := make([][]byte, 32)
	for j := range 8 {
		idx := mapping2138(j)
		part := make([][]byte, 32)
		for k, c := range idx[:32] {
			part[k] = d[c]
		}
		q := recurrencePair2138(m, part, mode)
		for k, c := range idx[32:] {
			p[c-256] = q[k]
		}
	}
	return p
}
func TestBacklogMRCoefficientRecurrence2138(t *testing.T) {
	for i := range 256 {
		// Every lane, also test mixed lane interactions rather than only repeated bytes.
		for j := range 8 {
			var v, w uint64
			for k := range 8 {
				b := byte(i + k*31 + j*13)
				v |= uint64(b) << (k * 8)
				w |= uint64(protMul(8, b)) << (k * 8)
			}
			if times8Word2138(v) != w || times8Repeat2138(v) != w {
				t.Fatalf("exact GF256 lanes input=%x got=%x expected=%x", v, times8Word2138(v), w)
			}
		}
	}
	m := makePair2138(t)
	for _, source := range []struct{ path, sha string }{{"/tmp/zs-base219/zeros3.go", "f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890"}, {"/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar", "9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4"}} {
		b, e := os.ReadFile(source.path)
		if e != nil {
			t.Fatal(e)
		}
		sh := sha256.Sum256(b)
		if hex.EncodeToString(sh[:]) != source.sha {
			t.Fatal("source exact")
		}
		d := make([][]byte, 256)
		for i := range d {
			d[i] = b[i*mrPage2138 : (i+1)*mrPage2138]
		}
		want := pairedImage2138(&m, d, false)
		stock := nativeStripe2138(d)
		for pair := 0; pair < 7; pair++ {
			for step := 0; step < 5; step++ {
				arm := (pair + step) % 5
				start := time.Now()
				var p [][]byte
				switch arm {
				case 0:
					p = nativeStripe2138(d)
				case 1:
					p = pairedImage2138(&m, d, true)
				default:
					p = recurrenceImage2138(&m, d, arm-2)
				}
				elapsed := time.Since(start)
				oracle := want
				if arm == 0 {
					oracle = stock
				}
				if !eqRows2138(p, oracle) {
					t.Fatalf("exact actual recurrence source %s arm=%d", source.path, arm)
				}
				t.Logf("actual %s pair=%d arm=%d encode-ns=%d parity=%s", source.path, pair, arm, elapsed.Nanoseconds(), flattenHash2138(p))
			}
		}
	}
}
