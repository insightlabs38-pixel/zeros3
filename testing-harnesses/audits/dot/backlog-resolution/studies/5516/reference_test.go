package simdref

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"os"
	"simd"
	"strconv"
	"strings"
	"testing"
	"time"
)

func scalarDistance(a, b []byte) uint64 {
	var n uint64
	for i, x := range a {
		d := int(x) - int(b[i])
		n += uint64(d * d)
	}
	return n
}

// Differences in uint16 wrap, but their square modulo 2^16 is exact
// because |difference|<=255. Widen every lane before summing.
func sum16(x simd.Uint16s) uint64 {
	return uint64(x.ExtendToUint32().ReduceSum()) + uint64(x.HiToLo().ExtendToUint32().ReduceSum())
}
func vectorDistance(a, b []byte) uint64 {
	w := simd.VectorBits() / 8
	var n uint64
	for len(a) >= w {
		x, y := simd.LoadUint8s(a), simd.LoadUint8s(b)
		d0 := x.ExtendToUint16().Sub(y.ExtendToUint16())
		d1 := x.HiToLo().ExtendToUint16().Sub(y.HiToLo().ExtendToUint16())
		n += sum16(d0.Mul(d0)) + sum16(d1.Mul(d1))
		a, b = a[w:], b[w:]
	}
	return n + scalarDistance(a, b)
}
func scalarDegree(ops []byte, first, last uint32) (n int64) {
	for first < last && first&3 != 0 {
		op := ops[first/4] >> (2 * (first & 3)) & 3
		if op == 1 {
			n++
		} else if op == 0 {
			n--
		}
		first++
	}
	const low uint64 = 0x5555555555555555
	for last-first >= 32 {
		w := binary.LittleEndian.Uint64(ops[first/4:])
		n += int64(bits.OnesCount64(w&low) - bits.OnesCount64(^(w|w>>1)&low))
		first += 32
	}
	for first < last {
		op := ops[first/4] >> (2 * (first & 3)) & 3
		if op == 1 {
			n++
		} else if op == 0 {
			n--
		}
		first++
	}
	return
}
func sum8(x simd.Uint8s) int64 {
	return int64(x.ExtendToUint16().ReduceSum()) + int64(x.HiToLo().ExtendToUint16().ReduceSum())
}
func vectorDegree(ops []byte, first, last uint32) (n int64) {
	for first < last && first&3 != 0 {
		op := ops[first/4] >> (2 * (first & 3)) & 3
		if op == 1 {
			n++
		} else if op == 0 {
			n--
		}
		first++
	}
	w := uint32(simd.VectorBits() / 8)
	mask := simd.BroadcastUint64s(0x5555555555555555)
	for last-first >= 4*w {
		x := simd.LoadUint8s(ops[first/4:]).ReshapeToUint64s()
		add := x.And(mask).ReshapeToUint8s().OnesCount()
		gone := x.Or(x.ShiftAllRight(1)).Not().And(mask).ReshapeToUint8s().OnesCount()
		n += sum8(add) - sum8(gone)
		first += 4 * w
	}
	return n + scalarDegree(ops, first, last)
}
func delayedDistance5516(a, b []byte) uint64 {
	w := simd.VectorBits() / 8
	var n uint64
	acc := simd.BroadcastUint32s(0)
	round := 0
	for len(a) >= w {
		x, y := simd.LoadUint8s(a), simd.LoadUint8s(b)
		d0 := x.ExtendToUint16().Sub(y.ExtendToUint16())
		d1 := x.HiToLo().ExtendToUint16().Sub(y.HiToLo().ExtendToUint16())
		sq0, sq1 := d0.Mul(d0), d1.Mul(d1)
		acc = acc.Add(sq0.ExtendToUint32()).Add(sq0.HiToLo().ExtendToUint32()).Add(sq1.ExtendToUint32()).Add(sq1.HiToLo().ExtendToUint32())
		round++
		if round == 64 {
			n += uint64(acc.ReduceSum())
			acc = simd.BroadcastUint32s(0)
			round = 0
		}
		a, b = a[w:], b[w:]
	}
	if round > 0 {
		n += uint64(acc.ReduceSum())
	}
	return n + scalarDistance(a, b)
}
func delayedDegree5516(ops []byte, first, last uint32) (n int64) {
	for first < last && first&3 != 0 {
		op := ops[first/4] >> (2 * (first & 3)) & 3
		if op == 1 {
			n++
		} else if op == 0 {
			n--
		}
		first++
	}
	w := uint32(simd.VectorBits() / 8)
	mask := simd.BroadcastUint64s(0x5555555555555555)
	added, gone := simd.BroadcastUint8s(0), simd.BroadcastUint8s(0)
	round := 0
	for last-first >= 4*w {
		x := simd.LoadUint8s(ops[first/4:]).ReshapeToUint64s()
		added = added.Add(x.And(mask).ReshapeToUint8s().OnesCount())
		gone = gone.Add(x.Or(x.ShiftAllRight(1)).Not().And(mask).ReshapeToUint8s().OnesCount())
		round++
		if round == 32 {
			n += sum8(added) - sum8(gone)
			added, gone = simd.BroadcastUint8s(0), simd.BroadcastUint8s(0)
			round = 0
		}
		first += 4 * w
	}
	if round > 0 {
		n += sum8(added) - sum8(gone)
	}
	return n + scalarDegree(ops, first, last)
}
func TestDelayedSIMDKernels5516(t *testing.T) {
	p := os.Getenv("ZS_SIMD5501")
	read := func(n string) []byte {
		b, e := os.ReadFile(p + "/" + n)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	x, q := read("base.bin"), read("query.bin")
	if len(x) != 4096*128 || len(q) != 100*128 {
		t.Fatal("fixture")
	}
	ops := read("ops.bin")
	n, e := strconv.Atoi(strings.TrimSpace(string(read("ops.count"))))
	if e != nil || len(ops) != (n+3)/4 {
		t.Fatal(e)
	}
	t.Logf("vectorBits%d emulated%v", simd.VectorBits(), simd.Emulated())
	r := rand.New(rand.NewPCG(5501, 1))
	for _, length := range []int{0, 1, 7, 15, 16, 31, 32, 63, 64, 65, 127, 128, 129, 255, 257, 4096, 65537, 262147} {
		a, b := make([]byte, length), make([]byte, length)
		for i := range a {
			a[i] = byte(r.Uint64())
			b[i] = byte(r.Uint64())
		}
		if scalarDistance(a, b) != vectorDistance(a, b) || scalarDistance(a, b) != delayedDistance5516(a, b) {
			t.Fatal("tail distance", length)
		}
		for i := range a {
			a[i] = 0
			b[i] = 255
		}
		if scalarDistance(a, b) != vectorDistance(a, b) || scalarDistance(a, b) != delayedDistance5516(a, b) || vectorDistance(a, b) != uint64(length)*65025 {
			t.Fatal("extreme")
		}
	}
	for i := 0; i < len(q); i += 128 {
		for j := 0; j < len(x); j += 128 {
			a, b := q[i:i+128], x[j:j+128]
			if scalarDistance(a, b) != vectorDistance(a, b) || scalarDistance(a, b) != delayedDistance5516(a, b) {
				t.Fatal("actual vector exact", i, j)
			}
		}
	}
	for i := 0; i < 10000; i++ {
		a := r.IntN(n + 1)
		b := a + r.IntN(n-a+1)
		if scalarDegree(ops, uint32(a), uint32(b)) != vectorDegree(ops, uint32(a), uint32(b)) || scalarDegree(ops, uint32(a), uint32(b)) != delayedDegree5516(ops, uint32(a), uint32(b)) {
			t.Fatal("actual edit exact", a, b)
		}
	}
	// All valid opcode patterns and residue/tail controls independent of source.
	for length := 1; length < 129; length++ {
		b := make([]byte, (length+3)/4)
		v := make([]int, length)
		for i := range v {
			v[i] = r.IntN(3)
			b[i/4] |= byte(v[i]) << (2 * (i % 4))
		}
		for a := 0; a < length; a++ {
			var want int64
			for z := a; z <= length; z++ {
				if vectorDegree(b, uint32(a), uint32(z)) != want || delayedDegree5516(b, uint32(a), uint32(z)) != want {
					t.Fatal("opcode exact")
				}
				if z < length {
					if v[z] == 1 {
						want++
					} else if v[z] == 0 {
						want--
					}
				}
			}
		}
	}
	for _, v := range []byte{0, 0x55, 0xaa} {
		b := make([]byte, 65539)
		for i := range b {
			b[i] = v
		}
		for _, a := range []uint32{0, 1, 2, 3} {
			last := uint32(4*len(b) - 3)
			if scalarDegree(b, a, last) != delayedDegree5516(b, a, last) {
				t.Fatal("long saturation", v, a)
			}
		}
	}
	// Paired actual full-vector and edit-lane runs; checksum prevents dead work.
	var identity uint64
	var dIdentity int64
	for round := 0; round < 6; round++ {
		for off := 0; off < 3; off++ {
			v := (round + off) % 3
			at := time.Now()
			var sum uint64
			for i := 0; i < len(q); i += 128 {
				for j := 0; j < len(x); j += 128 {
					switch v {
					case 0:
						sum += scalarDistance(q[i:i+128], x[j:j+128])
					case 1:
						sum += vectorDistance(q[i:i+128], x[j:j+128])
					case 2:
						sum += delayedDistance5516(q[i:i+128], x[j:j+128])
					}
				}
			}
			if identity == 0 {
				identity = sum
			} else if identity != sum {
				t.Fatal("sum identity")
			}
			fmt.Printf("distance variant%d round%d pairs%d checksum%d ns%d\n", v, round, 100*4096, sum, time.Since(at).Nanoseconds())
			at = time.Now()
			var degree int64
			for i := 0; i < 128; i++ {
				a, b := uint32(i%4), uint32(n-i%7)
				switch v {
				case 0:
					degree += scalarDegree(ops, a, b)
				case 1:
					degree += vectorDegree(ops, a, b)
				case 2:
					degree += delayedDegree5516(ops, a, b)
				}
			}
			if dIdentity == 0 {
				dIdentity = degree
			} else if dIdentity != degree {
				t.Fatal("degree identity")
			}
			fmt.Printf("degree variant%d round%d validOps%d checksum%d ns%d\n", v, round, n, degree, time.Since(at).Nanoseconds())
		}
	}
}
