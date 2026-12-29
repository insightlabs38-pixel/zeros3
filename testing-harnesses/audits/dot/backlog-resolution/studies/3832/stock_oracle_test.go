package main

import "io"

func (w *VolumeWriter) readAtStock3764(p []byte, off int64) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.usable(); err != nil {
		return 0, err
	}
	if off < 0 {
		return 0, errVolumeRange
	}
	if off >= w.size {
		return 0, io.EOF
	}
	want := len(p)
	p = p[:min(int64(want), w.size-off)]
	if err := w.readStored(p, off); err != nil {
		return 0, err
	}
	bl := w.view.geo.blockLog
	for b := uint64(off >> bl); b < w.view.geo.blocks(off+int64(len(p))); b++ {
		if d := w.dirty[b]; d != nil {
			at := int64(b)<<bl - off
			copy(p[max(at, 0):], d[max(-at, 0):])
		}
	}
	if len(p) < want {
		return len(p), io.EOF
	}
	return len(p), nil
}
