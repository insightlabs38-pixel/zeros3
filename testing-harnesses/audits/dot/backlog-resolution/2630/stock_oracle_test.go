package main

import (
	"encoding/binary"
	"fmt"
	"slices"
)

type splitFrame2630 struct {
	span    int64
	mode    byte
	payload []byte
}

func selectedCodedIsolation2630(blob []byte, bases []xdSrc, target []byte) ([]byte, int, error) {
	h, more, e := xdParseHeader(blob)
	if e != nil || more || h.total != int64(len(blob)) {
		return nil, 0, errDelta
	}
	var srcs [][]byte
	for _, r := range h.bases {
		i := slices.IndexFunc(bases, func(s xdSrc) bool { return s.sha == r.SHA })
		if i < 0 {
			return nil, 0, errDelta
		}
		srcs = append(srcs, bases[i].data)
	}
	var frames []splitFrame2630
	changed := 0
	ver := h.ver
	for i, f := range h.frames {
		payload := blob[f.poff : f.poff+f.plen]
		original := splitFrame2630{f.span, f.mode, payload}
		if f.mode == 0 || f.mode&xdModeDict != 0 {
			frames = append(frames, original)
			continue
		}
		ops, e := xdDecodeFrame(&h, i, payload)
		if e != nil {
			return nil, 0, e
		}
		eligible := make([]bool, len(ops))
		count := 0
		residual := false
		for j, o := range ops {
			if o.res != nil {
				residual = true
				break
			}
			if o.base < 0 && len(o.lit) >= 16<<10 {
				z := xdDeflate(o.lit, 6)
				if len(z) >= len(o.lit)-len(o.lit)/64 {
					eligible[j] = true
					count++
				}
			}
		}
		if count == 0 || residual {
			frames = append(frames, original)
			continue
		}
		var candidate []splitFrame2630
		emit := func(part []xdOp, raw bool) error {
			if len(part) == 0 {
				return nil
			}
			frame := xdEncFrame{tpos: part[0].tpos, ops: part}
			for _, o := range part {
				if o.tpos != frame.tpos+frame.span {
					return errDelta
				}
				frame.span += o.n
				if o.base < 0 {
					frame.prog = binary.AppendUvarint(append(frame.prog, 0), uint64(o.n))
					at := len(frame.prog)
					frame.prog = append(frame.prog, o.lit...)
					frame.lits = append(frame.lits, [2]int{at, len(frame.prog)})
				} else {
					frame.prog = binary.AppendUvarint(append(frame.prog, 1), uint64(o.base))
					frame.prog = binary.AppendUvarint(frame.prog, uint64(o.off))
					frame.prog = binary.AppendUvarint(frame.prog, uint64(o.n))
				}
			}
			var mode byte
			pay := frame.prog
			if !raw {
				var used []xdOp
				mode, pay, used = xdFramePayload(&frame, target[frame.tpos:frame.tpos+frame.span], srcs, xdSrcsAt(srcs), func(b int) int64 { return int64(len(srcs[b])) }, nil, true, true, true, true)
				x := xdFrame{tpos: frame.tpos, span: frame.span, mode: mode, plen: int64(len(pay))}
				prog := xdCompile(x, used)
				if prog != nil {
					tmp := xdHeader{bases: h.bases, frames: []xdFrame{x}}
					if z := xdStaticPayload(&tmp, 0, prog, len(pay)); z != nil {
						mode, pay = xdModeStatic, z
					}
				}
			}
			candidate = append(candidate, splitFrame2630{frame.span, mode, pay})
			return nil
		}
		start := 0
		for j, want := range eligible {
			if !want {
				continue
			}
			if e = emit(ops[start:j], false); e != nil {
				return nil, 0, e
			}
			if e = emit(ops[j:j+1], true); e != nil {
				return nil, 0, e
			}
			start = j + 1
		}
		if e = emit(ops[start:], false); e != nil {
			return nil, 0, e
		}
		var size, span int64
		for _, p := range candidate {
			size += int64(len(p.payload) + 1 + len(binary.AppendUvarint(nil, uint64(p.span))) + len(binary.AppendUvarint(nil, uint64(len(p.payload)))))
			span += p.span
		}
		if span != f.span {
			return nil, 0, fmt.Errorf("split frame extent")
		}
		if len(candidate) < 2 || size > f.plen+max(int64(64), f.plen/50) {
			frames = append(frames, original)
			continue
		}
		changed++
		for _, p := range candidate {
			if !xdModeValid(ver, p.mode) {
				ver = xdVersionStat
			}
			frames = append(frames, p)
		}
	}
	if changed == 0 {
		return blob, 0, nil
	}
	out := append([]byte(xdMagic), ver)
	out = binary.AppendUvarint(out, uint64(h.size))
	out = append(out, h.sha[:]...)
	out = append(out, byte(len(h.bases)))
	for _, r := range h.bases {
		out = append(out, r.SHA[:]...)
		out = binary.AppendUvarint(out, uint64(r.Size))
	}
	out = binary.AppendUvarint(out, uint64(len(frames)))
	for _, f := range frames {
		out = binary.AppendUvarint(out, uint64(f.span))
		out = append(out, f.mode)
		out = binary.AppendUvarint(out, uint64(len(f.payload)))
	}
	for _, f := range frames {
		out = append(out, f.payload...)
	}
	oldCharge := len(blob) + 35*len(authPieceEnds(blob))
	newCharge := len(out) + 35*len(authPieceEnds(out))
	if newCharge > oldCharge+oldCharge/100 {
		return blob, 0, nil
	}
	return out, changed, nil
}
