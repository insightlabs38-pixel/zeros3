package main

import (
	"encoding/binary"
	"math"
)

func niScaleComplex(b []byte, m niInfo, lim int64) ([]byte, error) {
	w := niWidth(m.DataType)
	if m.DataType != 32 && m.DataType != 1792 || w == 0 || len(b)%w != 0 || int64(len(b)/w) > lim/16 || len(b)/w > math.MaxInt/16 {
		return nil, niErr("complex scaled output or datatype")
	}
	out := make([]byte, len(b)/w*16)
	for i := 0; i < len(b)/w; i++ {
		p := b[i*w:]
		var re, im float64
		if m.DataType == 32 {
			re = float64(math.Float32frombits(binary.LittleEndian.Uint32(p)))
			im = float64(math.Float32frombits(binary.LittleEndian.Uint32(p[4:])))
		} else {
			re = math.Float64frombits(binary.LittleEndian.Uint64(p))
			im = math.Float64frombits(binary.LittleEndian.Uint64(p[8:]))
		}
		if m.Slope != 1 {
			re = float64(re * m.Slope)
			im = float64(im * m.Slope)
		}
		if m.Inter != 0 {
			re += m.Inter
		}
		binary.LittleEndian.PutUint64(out[i*16:], math.Float64bits(re))
		binary.LittleEndian.PutUint64(out[i*16+8:], math.Float64bits(im))
	}
	return out, nil
}
