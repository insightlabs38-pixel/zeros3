package main

import "encoding/binary"

func woven679Box(x woven677Tensor, c0, c1 int) []byte {
	b := make([]byte, 0, x.rows*(c1-c0)*x.elem)
	for r := 0; r < x.rows; r++ {
		b = append(b, x.data[(r*x.cols+c0)*x.elem:(r*x.cols+c1)*x.elem]...)
	}
	return b
}
func woven679Residual(base, body []byte, arm int) []byte {
	out := make([]byte, len(body))
	if arm == 0 {
		for i := range out {
			out[i] = base[i] ^ body[i]
		}
		return out
	}
	n := len(body) / 2
	for i := 0; i < n; i++ {
		x := binary.LittleEndian.Uint16(body[2*i:]) - binary.LittleEndian.Uint16(base[2*i:])
		out[i] = byte(x)
		out[n+i] = byte(x >> 8)
	}
	return out
}
func woven679Restore(base, res []byte, arm int) []byte {
	out := make([]byte, len(res))
	if arm == 0 {
		for i := range out {
			out[i] = base[i] ^ res[i]
		}
		return out
	}
	n := len(res) / 2
	for i := 0; i < n; i++ {
		v := uint16(res[i]) | uint16(res[n+i])<<8
		binary.LittleEndian.PutUint16(out[2*i:], binary.LittleEndian.Uint16(base[2*i:])+v)
	}
	return out
}
