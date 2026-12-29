package main

func stockUnplane3637(dst, src []byte, w int) {
	e := len(src) / w
	if w == 1 {
		copy(dst, src)
		return
	}
	for p := 0; p < w; p++ {
		col := src[p*e : (p+1)*e]
		for i, v := range col {
			dst[i*w+p] = v
		}
	}
}

// Port source: zeros3-z3/repz3/kinds/model.go
// PlaneChunks is the encoder side of the residual layout: it separates b (a multiple of w long)
// chunk by chunk, e elements per chunk.
func stockPlaneChunks3637(b []byte, w, e int) []byte {
	out := make([]byte, len(b))
	if w == 1 {
		copy(out, b)
		return out
	}
	step := w * e
	for off := 0; off < len(b); off += step {
		n := min(step, len(b)-off)
		ne := n / w
		src := b[off : off+n]
		dst := out[off : off+n]
		for p := 0; p < w; p++ {
			col := dst[p*ne : (p+1)*ne]
			for i := range col {
				col[i] = src[i*w+p]
			}
		}
	}
	return out
}
