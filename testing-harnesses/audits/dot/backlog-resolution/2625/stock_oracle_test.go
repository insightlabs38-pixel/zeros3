package main

import (
	"encoding/binary"
)

func isolateLiteralFrames2625(bases []xdSrc, ops []xdOp, target []byte, sum [32]byte, frameSpan, program int64, o xdEncOpts) ([]byte, []xdBaseRef, [][]xdOp, error) {
	if len(ops) > xdMaxOps {
		ops = []xdOp{{base: -1, lit: target, n: int64(len(target))}}
	}
	used := make([]int, len(bases))
	for i := range used {
		used[i] = -1
	}
	var refs []xdBaseRef
	var srcs [][]byte
	for _, op := range ops {
		if op.base >= 0 && used[op.base] < 0 {
			used[op.base] = len(refs)
			refs = append(refs, xdBaseRef{bases[op.base].sha, int64(len(bases[op.base].data))})
			srcs = append(srcs, bases[op.base].data)
		}
	}
	// The frames' programs and operations are cut from two buffers sized for the whole (DF128: growing each frame's
	// from nothing copied everything about twice). A frame that outgrows what is left gets its own by append.
	var np, no int
	for _, op := range ops {
		if op.base < 0 {
			np, no = np+len(op.lit)+4, no+len(op.lit)/xdLitSplit+1
			if program > 0 {
				no += len(op.lit) / int(program)
			}
		} else {
			np, no = np+12, no+1
		}
	}
	progBuf, opsBuf := make([]byte, 0, np+64), make([]xdOp, 0, no+no/8+8)
	var frames []xdEncFrame
	var rawFrame []bool
	var isolating bool
	var at int64
	cur := xdEncFrame{prog: progBuf, ops: opsBuf}
	closeFrame := func() {
		if cur.span == 0 {
			return
		}
		n, m := len(cur.prog), len(cur.ops)
		if n <= cap(progBuf) {
			progBuf, cur.prog = progBuf[n:n], cur.prog[:n:n]
		}
		if m <= cap(opsBuf) {
			opsBuf, cur.ops = opsBuf[m:m], cur.ops[:m:m]
		}
		frames = append(frames, cur)
		rawFrame = append(rawFrame, isolating)
		cur = xdEncFrame{tpos: at, prog: progBuf, ops: opsBuf}
	}
	for _, op := range ops {
		if op.base < 0 {
			isolate := false
			if len(op.lit) >= 16<<10 {
				z := xdDeflate(op.lit, 6)
				isolate = len(z) >= len(op.lit)-len(op.lit)/64
			}
			if isolate {
				closeFrame()
				isolating = true
			}
			for lit := op.lit; len(lit) > 0; {
				n := min(len(lit), xdLitSplit)
				if program > 0 {
					n = min(n, max(1, int(program)-len(cur.prog)))
				}
				cur.prog = binary.AppendUvarint(append(cur.prog, 0), uint64(n))
				cur.lits = append(cur.lits, [2]int{len(cur.prog), len(cur.prog) + n})
				cur.prog = append(cur.prog, lit[:n]...)
				cur.ops = append(cur.ops, xdOp{tpos: at, n: int64(n), base: -1, lit: lit[:n]})
				cur.span += int64(n)
				at += int64(n)
				lit = lit[n:]
				if cur.span >= frameSpan || len(cur.prog) >= xdLitSplit || program > 0 && int64(len(cur.prog)) >= program {
					closeFrame()
				}
			}
			if isolate {
				closeFrame()
				isolating = false
			}
			continue
		}
		b := used[op.base]
		cur.prog = binary.AppendUvarint(append(cur.prog, 1), uint64(b))
		cur.prog = binary.AppendUvarint(cur.prog, uint64(op.off))
		cur.prog = binary.AppendUvarint(cur.prog, uint64(op.n))
		cur.ops = append(cur.ops, xdOp{tpos: at, n: op.n, base: b, off: op.off})
		cur.span += op.n
		at += op.n
		if cur.span >= frameSpan || program > 0 && int64(len(cur.prog)) >= program {
			closeFrame()
		}
	}
	closeFrame()
	if len(frames) > xdMaxFrames {
		return nil, nil, nil, errDelta
	}
	var idx *xdDictIndex
	if o.dict && len(srcs) > 0 {
		idx = xdBuildDictIndex(frames, srcs)
		idx.windowOnly = o.dictWindow
	}
	modes := make([]byte, len(frames))
	payloads := make([][]byte, len(frames))
	copies := make([][]xdOp, len(frames))
	ver := byte(xdVersion)
	for i := range frames {
		var fops []xdOp
		if rawFrame[i] {
			modes[i], payloads[i], fops = 0, frames[i].prog, frames[i].ops
		} else {
			modes[i], payloads[i], fops = xdFramePayload(&frames[i], target[frames[i].tpos:frames[i].tpos+frames[i].span], srcs, xdSrcsAt(srcs), func(b int) int64 { return int64(len(srcs[b])) }, idx, o.coding, o.resid, o.demote, !o.full)
		}
		for _, op := range fops {
			if op.base >= 0 {
				copies[i] = append(copies[i], xdOp{tpos: op.tpos, n: op.n, base: op.base, off: op.off})
			}
		}
		if modes[i]&xdModeResid != 0 {
			ver = xdVersionResid
		} else if modes[i] > 1 && ver == xdVersion {
			ver = xdVersionExt
		}
	}
	h := append([]byte(xdMagic), ver)
	h = binary.AppendUvarint(h, uint64(len(target)))
	h = append(h, sum[:]...)
	h = append(h, byte(len(refs)))
	for _, r := range refs {
		h = append(h, r.SHA[:]...)
		h = binary.AppendUvarint(h, uint64(r.Size))
	}
	h = binary.AppendUvarint(h, uint64(len(frames)))
	for i, f := range frames {
		h = binary.AppendUvarint(h, uint64(f.span))
		h = append(h, modes[i])
		h = binary.AppendUvarint(h, uint64(len(payloads[i])))
	}
	for _, p := range payloads {
		h = append(h, p...)
	}
	return h, refs, copies, nil
}
