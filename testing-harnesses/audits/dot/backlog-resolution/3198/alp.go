package main

import (
	"encoding/binary"
	"fmt"
	"math"
)

// Normative correctly rounded decimal literal tables, never runtime pow.
var alpPos32 = [11]float32{1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10}
var alpNeg32 = [11]float32{1e0, 1e-1, 1e-2, 1e-3, 1e-4, 1e-5, 1e-6, 1e-7, 1e-8, 1e-9, 1e-10}
var alpPos64 = [19]float64{1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18}
var alpNeg64 = [19]float64{1e0, 1e-1, 1e-2, 1e-3, 1e-4, 1e-5, 1e-6, 1e-7, 1e-8, 1e-9, 1e-10, 1e-11, 1e-12, 1e-13, 1e-14, 1e-15, 1e-16, 1e-17, 1e-18}

type alpPage struct {
	data              []byte
	width, log, n, vs int
	offs              []int
}

func openALP(data []byte, width, expected, maxValues int) (alpPage, error) {
	var p alpPage
	if width != 4 && width != 8 || expected < 0 || maxValues < 0 || expected > maxValues || len(data) < 7 || data[0] != 0 || data[1] != 0 || data[2] < 3 || data[2] > 15 {
		return p, fmt.Errorf("ALP header/profile/budget")
	}
	n := int32(binary.LittleEndian.Uint32(data[3:]))
	if n < 0 || int64(n) != int64(expected) {
		return p, fmt.Errorf("ALP value count")
	}
	vs := 1 << data[2]
	count := 0
	if n > 0 {
		count = (int(n)-1)/vs + 1
	}
	if count > (len(data)-7)/4 {
		return p, fmt.Errorf("ALP offset extent")
	}
	p = alpPage{data: data, width: width, log: int(data[2]), n: int(n), vs: vs, offs: make([]int, count)}
	if count == 0 {
		if len(data) != 7 {
			return alpPage{}, fmt.Errorf("ALP empty extent")
		}
		return p, nil
	}
	for i := range p.offs {
		u := uint64(binary.LittleEndian.Uint32(data[7+i*4:]))
		if u > uint64(len(data)-7) || i == 0 && u != uint64(count)*4 || i > 0 && int(u)+7 <= p.offs[i-1] {
			return alpPage{}, fmt.Errorf("ALP offsets")
		}
		p.offs[i] = 7 + int(u)
	}
	return p, nil
}
func alpPackedAt(p []byte, i, bw int) uint64 {
	if bw == 0 {
		return 0
	}
	bit := i * bw
	left := bw
	var out uint64
	shift := 0
	for left > 0 {
		off := bit % 8
		take := min(left, 8-off)
		x := uint64(p[bit/8]>>uint(off)) & ((uint64(1) << uint(take)) - 1)
		out |= x << uint(shift)
		shift += take
		bit += take
		left -= take
	}
	return out
}
func (p alpPage) vector(i, maxDecoded int) ([]byte, error) {
	if i < 0 || i >= len(p.offs) || maxDecoded < 0 {
		return nil, fmt.Errorf("ALP vector index/budget")
	}
	n := min(p.vs, p.n-i*p.vs)
	if n > maxDecoded/p.width {
		return nil, fmt.Errorf("ALP decoded vector budget")
	}
	end := len(p.data)
	if i+1 < len(p.offs) {
		end = p.offs[i+1]
	}
	q := p.data[p.offs[i]:end]
	header := 5 + p.width
	if len(q) < header {
		return nil, fmt.Errorf("ALP vector header")
	}
	e, f, exceptions := int(q[0]), int(q[1]), int(binary.LittleEndian.Uint16(q[2:]))
	maxe := 18
	if p.width == 4 {
		maxe = 10
	}
	bw := int(q[4+p.width])
	if f > e || e > maxe || exceptions > n || bw > p.width*8 {
		return nil, fmt.Errorf("ALP vector parameters")
	}
	packed := (n*bw + 7) / 8
	need := header + packed + exceptions*(2+p.width)
	if need != len(q) {
		return nil, fmt.Errorf("ALP vector extent")
	}
	bits := q[header : header+packed]
	if n*bw%8 != 0 && bits[len(bits)-1]>>uint(n*bw%8) != 0 {
		return nil, fmt.Errorf("ALP packed padding")
	}
	out := make([]byte, n*p.width)
	if p.width == 4 {
		frame := int64(int32(binary.LittleEndian.Uint32(q[4:])))
		maxDelta := uint64(int64(math.MaxInt32) - frame)
		for j := 0; j < n; j++ {
			d := alpPackedAt(bits, j, bw)
			if d > maxDelta {
				return nil, fmt.Errorf("ALP int32 FOR range")
			}
			x := int32(frame + int64(d))
			scaled := float32(float32(x) * alpPos32[f])
			v := float32(scaled * alpNeg32[e])
			binary.LittleEndian.PutUint32(out[j*4:], math.Float32bits(v))
		}
	} else {
		frame := int64(binary.LittleEndian.Uint64(q[4:]))
		maxDelta := uint64(math.MaxInt64) - uint64(frame)
		for j := 0; j < n; j++ {
			d := alpPackedAt(bits, j, bw)
			if d > maxDelta {
				return nil, fmt.Errorf("ALP int64 FOR range")
			}
			x := int64(uint64(frame) + d)
			scaled := float64(float64(x) * alpPos64[f])
			v := float64(scaled * alpNeg64[e])
			binary.LittleEndian.PutUint64(out[j*8:], math.Float64bits(v))
		}
	}
	at := header + packed
	if exceptions > 0 {
		seen := make([]bool, n)
		values := q[at+exceptions*2:]
		for j := 0; j < exceptions; j++ {
			ix := int(binary.LittleEndian.Uint16(q[at+j*2:]))
			if ix >= n || seen[ix] {
				return nil, fmt.Errorf("ALP exception position")
			}
			seen[ix] = true
			copy(out[ix*p.width:], values[j*p.width:(j+1)*p.width])
		}
	}
	return out, nil
}
func (p alpPage) all(maxDecoded int) ([]byte, error) {
	if maxDecoded < 0 || p.n > maxDecoded/p.width {
		return nil, fmt.Errorf("ALP complete decoded budget")
	}
	out := make([]byte, 0, p.n*p.width)
	for i := range p.offs {
		v, e := p.vector(i, maxDecoded-len(out))
		if e != nil {
			return nil, e
		}
		out = append(out, v...)
	}
	if len(out) != p.n*p.width {
		return nil, fmt.Errorf("ALP decoded extent")
	}
	return out, nil
}

func alpPackedFast(p []byte, i, bw int) uint64 {
	if bw == 0 {
		return 0
	}
	bit := i * bw
	at, off := bit>>3, uint(bit&7)
	var x uint64
	if len(p)-at >= 8 {
		x = binary.LittleEndian.Uint64(p[at:])
		if bw+int(off) > 64 {
			x = (x >> off) | uint64(p[at+8])<<(64-off)
		} else {
			x >>= off
		}
	} else {
		var tmp [8]byte
		copy(tmp[:], p[at:])
		x = binary.LittleEndian.Uint64(tmp[:]) >> off
	}
	if bw < 64 {
		x &= (uint64(1) << uint(bw)) - 1
	}
	return x
}

func (p alpPage) vectorFast(i, maxDecoded int) ([]byte, error) {
	if i < 0 || i >= len(p.offs) || maxDecoded < 0 {
		return nil, fmt.Errorf("ALP vector index/budget")
	}
	n := min(p.vs, p.n-i*p.vs)
	if n > maxDecoded/p.width {
		return nil, fmt.Errorf("ALP decoded vector budget")
	}
	end := len(p.data)
	if i+1 < len(p.offs) {
		end = p.offs[i+1]
	}
	q := p.data[p.offs[i]:end]
	header := 5 + p.width
	if len(q) < header {
		return nil, fmt.Errorf("ALP vector header")
	}
	e, f, exceptions := int(q[0]), int(q[1]), int(binary.LittleEndian.Uint16(q[2:]))
	maxe := 18
	if p.width == 4 {
		maxe = 10
	}
	bw := int(q[4+p.width])
	if f > e || e > maxe || exceptions > n || bw > p.width*8 {
		return nil, fmt.Errorf("ALP vector parameters")
	}
	packed := (n*bw + 7) / 8
	need := header + packed + exceptions*(2+p.width)
	if need != len(q) {
		return nil, fmt.Errorf("ALP vector extent")
	}
	bits := q[header : header+packed]
	if n*bw%8 != 0 && bits[len(bits)-1]>>uint(n*bw%8) != 0 {
		return nil, fmt.Errorf("ALP packed padding")
	}
	out := make([]byte, n*p.width)
	if p.width == 4 {
		frame := int64(int32(binary.LittleEndian.Uint32(q[4:])))
		maxDelta := uint64(int64(math.MaxInt32) - frame)
		for j := 0; j < n; j++ {
			d := alpPackedFast(bits, j, bw)
			if d > maxDelta {
				return nil, fmt.Errorf("ALP int32 FOR range")
			}
			x := int32(frame + int64(d))
			scaled := float32(float32(x) * alpPos32[f])
			v := float32(scaled * alpNeg32[e])
			binary.LittleEndian.PutUint32(out[j*4:], math.Float32bits(v))
		}
	} else {
		frame := int64(binary.LittleEndian.Uint64(q[4:]))
		maxDelta := uint64(math.MaxInt64) - uint64(frame)
		for j := 0; j < n; j++ {
			d := alpPackedFast(bits, j, bw)
			if d > maxDelta {
				return nil, fmt.Errorf("ALP int64 FOR range")
			}
			x := int64(uint64(frame) + d)
			scaled := float64(float64(x) * alpPos64[f])
			v := float64(scaled * alpNeg64[e])
			binary.LittleEndian.PutUint64(out[j*8:], math.Float64bits(v))
		}
	}
	at := header + packed
	if exceptions > 0 {
		seen := make([]bool, n)
		values := q[at+exceptions*2:]
		for j := 0; j < exceptions; j++ {
			ix := int(binary.LittleEndian.Uint16(q[at+j*2:]))
			if ix >= n || seen[ix] {
				return nil, fmt.Errorf("ALP exception position")
			}
			seen[ix] = true
			copy(out[ix*p.width:], values[j*p.width:(j+1)*p.width])
		}
	}
	return out, nil
}
