package main

import "io"

func ma2249StockSketchAt(r io.ReaderAt, size int64, k int) ([]uint64, error) {
	sk := authSketch{k: k}
	var ring [xdWindow]byte
	var h uint64
	n := 0
	pb := authSketchBufs.Get().(*[]byte)
	defer authSketchBufs.Put(pb)
	buf := *pb
	for off := int64(0); off < size; {
		m, err := r.ReadAt(buf[:min(int64(len(buf)), size-off)], off)
		if m == 0 && err != nil {
			return nil, err
		}
		for _, c := range buf[:m] {
			if n >= xdWindow {
				h = (h-(uint64(ring[n%xdWindow])+1)*xdPow)*xdP + uint64(c) + 1
			} else {
				h = h*xdP + uint64(c) + 1
			}
			ring[n%xdWindow] = c
			n++
			if n >= xdWindow {
				sk.add(xdMix(h))
			}
		}
		off += int64(m)
	}
	return sk.out, nil
}
func ma2249StockCombined(p rsParams, r io.ReaderAt, size int64, k int) ([]uint64, []rsFeat, uint8, error) {
	sk := authSketch{k: k}
	var ring [xdWindow]byte
	var h uint64
	n := 0
	lvl := p.level(size)
	var fs []rsFeat
	buf := make([]byte, rsWindow-1+1<<20)
	tail := 0
	for off := int64(0); off < size; {
		m, err := r.ReadAt(buf[tail:tail+int(min(1<<20, size-off))], off)
		if m == 0 && err != nil {
			return nil, nil, 0, err
		}
		for _, c := range buf[tail : tail+m] {
			if n >= xdWindow {
				h = (h-(uint64(ring[n%xdWindow])+1)*xdPow)*xdP + uint64(c) + 1
			} else {
				h = h*xdP + uint64(c) + 1
			}
			ring[n%xdWindow] = c
			n++
			if n >= xdWindow {
				sk.add(xdMix(h))
			}
		}
		w := buf[:tail+m]
		fs = rsScan(fs, w, 0, len(w)-rsWindow+1, off-int64(tail), &lvl, 2*p.MaxFeat)
		off += int64(m)
		tail = min(rsWindow-1, len(w))
		copy(buf, w[len(w)-tail:])
	}
	return sk.out, rsNorm(fs, lvl), lvl, nil
}
