package main

import (
	"encoding/binary"
)

func (w *patchMade) stockAppend1854(out []byte, plain bool, begun *[3]bool) []byte {
	ind, packed := byte(0), byte(0)
	if w.srcN > 0 {
		ind |= vcdSource
	}
	var sum []byte
	if w.fresh && !plain {
		ind |= vcdAdler
		sum = binary.BigEndian.AppendUint32(nil, w.adler)
	}
	var sec [3][]byte
	for i := range sec {
		if sec[i] = w.raw[i]; w.xz[i] != nil {
			packed |= 1 << i
			sec[i] = vcdAppend(nil, int64(len(w.raw[i])))
			if !begun[i] {
				begun[i] = true
				sec[i] = append(sec[i], patchXZHead...)
			}
			sec[i] = append(sec[i], w.xz[i]...)
		}
	}
	head := append(vcdAppend(nil, w.n), packed)
	for i := range sec {
		head = vcdAppend(head, int64(len(sec[i])))
	}
	head = append(head, sum...)
	if out = append(out, ind); w.srcN > 0 {
		out = vcdAppend(vcdAppend(out, w.srcN), w.src)
	}
	out = vcdAppend(out, int64(len(head)+len(sec[0])+len(sec[1])+len(sec[2])))
	return append(append(append(append(out, head...), sec[0]...), sec[1]...), sec[2]...)
}
