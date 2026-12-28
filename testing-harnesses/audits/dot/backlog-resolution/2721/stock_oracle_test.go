package main

import (
	"encoding/binary"
	"slices"
)

func xdEncodeFramedStock2721(bases []xdSrc, ops []xdOp, target []byte, sum [32]byte, frameSpan, program int64, o xdEncOpts) ([]byte, []xdBaseRef, [][]xdOp, error) {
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
		cur = xdEncFrame{tpos: at, prog: progBuf, ops: opsBuf}
	}
	for _, op := range ops {
		if op.base < 0 {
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
		modes[i], payloads[i], fops = xdFramePayloadStock2721(&frames[i], target[frames[i].tpos:frames[i].tpos+frames[i].span], srcs, xdSrcsAt(srcs), func(b int) int64 { return int64(len(srcs[b])) }, idx, o.coding, o.resid, o.demote, !o.full)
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

func xdFramePayloadStock2721(f *xdEncFrame, tgt []byte, srcs [][]byte, at xdBaseAt, size func(int) int64, idx *xdDictIndex, coding, resid, demote, lean bool) (byte, []byte, []xdOp) {
	mode, best, bestOps := byte(0), f.prog, f.ops
	var rp []byte
	var rops []xdOp
	if resid && len(f.lits) > 0 {
		rp, rops = xdResidProgram(f.ops, at, size)
	}
	if rp == nil || !lean {
		if z := xdDeflate(f.prog, 6); len(z) < len(best) {
			mode, best = xdModeDeflate, z
		}
	}
	progs := []struct {
		flags byte
		prog  []byte
	}{{0, f.prog}}
	bestProg := 0
	if coding {
		progs = append(progs, struct {
			flags byte
			prog  []byte
		}{xdModeShift, xdRecode(f, false)}, struct {
			flags byte
			prog  []byte
		}{xdModeShift | xdModeSplit, xdRecode(f, true)})
		for k, p := range progs[1:] {
			if len(p.prog) < len(best) {
				mode, best, bestProg = p.flags, p.prog, k+1
			}
			if z := xdDeflate(p.prog, 6); len(z) < len(best) {
				mode, best, bestProg = p.flags|xdModeDeflate, z, k+1
			}
		}
	}
	if resid && len(f.lits) > 0 {
		if rp != nil {
			if z := xdDeflate(rp, 6); len(z) < len(best) {
				mode, best, bestOps = xdModeResid|xdModeSplit|xdModeShift|xdModeDeflate, z, rops
			}
		}
		if ops := xdDemote(f.ops, tgt, f.tpos); demote && ops != nil {
			if p, pops := xdResidProgram(ops, at, size); p != nil {
				if z := xdDeflate(p, 6); len(z) < len(best) {
					mode, best, bestOps = xdModeResid|xdModeSplit|xdModeShift|xdModeDeflate, z, pops
				}
			}
		}
	}
	if idx == nil || len(f.lits) == 0 {
		return mode, best, bestOps
	}
	try := []int{bestProg}
	if coding && bestProg != 2 {
		try = append(try, 2)
	}
	for _, segs := range idx.candidates(f) {
		desc := xdDictDesc(segs)
		var dict []byte
		for _, s := range segs {
			dict = append(dict, srcs[s.base][s.off:s.off+s.n]...)
		}
		for _, k := range try {
			z := xdDeflateDict(progs[k].prog, dict)
			if len(desc)+len(z) < len(best) {
				mode, best, bestOps = progs[k].flags|xdModeDeflate|xdModeDict, append(slices.Clone(desc), z...), f.ops
			}
		}
	}
	return mode, best, bestOps
}
