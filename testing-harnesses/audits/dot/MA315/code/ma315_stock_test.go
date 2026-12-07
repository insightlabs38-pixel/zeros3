package main

var ma315All, ma315Used int

func (e *lzrcEncoder) ma315ParseStock(pos, end int) int {
	opts := e.opts
	horizon := min(lzrcSegment, end-pos)
	for k := 1; k <= horizon; k++ {
		opts[k].price = lzrcInf
	}
	opts[0] = lzrcOpt{state: e.state, reps: e.reps}
	last := horizon
	for k := 0; k < last; k++ {
		o := &opts[k]
		if k > 0 {
			// Settle the node: its coder state after the operation that reached it.
			pv := &opts[o.prev]
			o.state, o.reps = pv.state, pv.reps
			switch {
			case o.op == lzrcOpLit:
				o.state = lzrcLitState(o.state)
			case o.op == lzrcOpShort:
				o.state = lzrcShortState(o.state)
			case o.op == lzrcOpMatch:
				o.state = lzrcMatchState(o.state)
				o.reps = [4]uint32{o.dist, pv.reps[0], pv.reps[1], pv.reps[2]}
			default:
				o.state = lzrcRepState(o.state)
				r := o.op - lzrcOpRep
				v := o.reps[r]
				copy(o.reps[1:r+1], pv.reps[:r])
				o.reps[0] = v
			}
		}
		i := pos + k
		limit := min(lzrcMaxMatch, end-i)
		ps := uint32(i) & (lzrcPosStates - 1)
		st := o.state
		var ms []lzrcMatch
		if limit >= 4 {
			ms = e.find(i, limit)
		} else if i+4 <= len(e.win) {
			e.insert(i)
		}
		mPrice := rcPrice1(e.p.isMatch[st<<lzrcPosBits+ps])
		// literal
		var prev byte
		if i > 0 {
			prev = e.win[i-1]
		}
		var mb byte
		if int(o.reps[0]) <= i {
			mb = e.win[i-int(o.reps[0])]
		}
		lp := o.price + rcPrice0(e.p.isMatch[st<<lzrcPosBits+ps]) + e.litPrice(st, prev, e.win[i], mb)
		if lp < opts[k+1].price {
			opts[k+1] = lzrcOpt{price: lp, prev: int32(k), op: lzrcOpLit}
		}
		repBase := o.price + mPrice + rcPrice1(e.p.isRep[st])
		if int(o.reps[0]) <= i && mb == e.win[i] {
			sp := repBase + rcPrice0(e.p.isRepG0[st]) + rcPrice0(e.p.isRep0Long[st<<lzrcPosBits+ps])
			if sp < opts[k+1].price {
				opts[k+1] = lzrcOpt{price: sp, prev: int32(k), op: lzrcOpShort}
			}
		}
		if limit < lzrcMinMatch {
			continue
		}
		longest := 0
		for r := range uint32(4) {
			n := e.repLen(i, o.reps[r], limit)
			if n < lzrcMinMatch {
				continue
			}
			base := repBase + e.repSelPrice(r, st, ps)
			for l := n; l >= lzrcMinMatch; l-- {
				if k+l > horizon {
					continue
				}
				p := base + e.repLenPrices[ps][l]
				if t := &opts[k+l]; p < t.price {
					t.price, t.prev, t.op, t.len = p, int32(k), lzrcOpRep+r, uint32(l)
				}
			}
			longest = max(longest, n)
		}
		matchBase := o.price + mPrice + rcPrice0(e.p.isRep[st])
		lo := lzrcMinMatch
		lens := &e.lenPrices[ps]
		for _, m := range ms {
			var dp [lzrcLenStates]uint32 // the distance's price under each length state
			for ls := range uint32(lzrcLenStates) {
				dp[ls] = matchBase + e.distPrice(ls, m.dist-1)
			}
			hi := min(int(m.len), horizon-k)
			for l := lo; l <= hi; l++ {
				p := dp[min(l-lzrcMinMatch, lzrcLenStates-1)] + lens[l]
				if t := &opts[k+l]; p < t.price {
					t.price, t.prev, t.op, t.len, t.dist = p, int32(k), lzrcOpMatch, uint32(l), m.dist
				}
			}
			lo = int(m.len) + 1
			longest = max(longest, int(m.len))
		}
		if longest >= e.Nice && k+longest <= horizon {
			// A long match closes the segment: the path ends where it ends, and
			// the positions it covers are only indexed.
			last = k + longest
			for j := i + 1; j < pos+last && j+4 <= len(e.win); j++ {
				e.insert(j)
			}
			break
		}
	}
	return last
}

// account adds the price operation o at window position i is about to cost.
func (e *lzrcEncoder) ma315EncodeStock(dst, src []byte, limit int) ([]byte, bool) {
	e.restore(len(src))
	e.win = append(e.win[:e.dict], src...)
	e.win = append(e.win, 0, 0, 0, 0, 0, 0, 0, 0) // find reads up to 8 bytes past a short tail
	if cap(e.chain) < len(e.win) {
		c := make([]int32, len(e.win), 2*len(e.win))
		copy(c, e.chain[:e.dict])
		e.chain = c
	}
	e.chain = e.chain[:len(e.win)]
	e.reset()
	e.rc.reset(dst[len(dst):])
	start := len(dst)
	end := e.dict + len(src)
	if need := lzrcSegment + lzrcMaxMatch + 1; len(e.opts) < need {
		e.opts = make([]lzrcOpt, need)
	}
	stale := lzrcPriceEvery
	for pos := e.dict; pos < end; {
		if stale >= lzrcPriceEvery {
			e.updatePrices()
			stale = 0
		}
		n := e.ma315ParseStock(pos, end)
		stale += n
		pos = e.emit(pos, n)
		if len(e.rc.out)+int(e.rc.cacheSize) > limit+1 {
			return dst, false
		}
	}
	out := e.rc.finish()
	if len(out) > limit {
		return dst, false
	}
	return append(dst[:start], out...), true
}

func (e *lzrcEncoder) ma315ParseNarrow(pos, end int) int {
	opts := e.opts
	horizon := min(lzrcSegment, end-pos)
	for k := 1; k <= horizon; k++ {
		opts[k].price = lzrcInf
	}
	opts[0] = lzrcOpt{state: e.state, reps: e.reps}
	last := horizon
	for k := 0; k < last; k++ {
		o := &opts[k]
		if k > 0 {
			// Settle the node: its coder state after the operation that reached it.
			pv := &opts[o.prev]
			o.state, o.reps = pv.state, pv.reps
			switch {
			case o.op == lzrcOpLit:
				o.state = lzrcLitState(o.state)
			case o.op == lzrcOpShort:
				o.state = lzrcShortState(o.state)
			case o.op == lzrcOpMatch:
				o.state = lzrcMatchState(o.state)
				o.reps = [4]uint32{o.dist, pv.reps[0], pv.reps[1], pv.reps[2]}
			default:
				o.state = lzrcRepState(o.state)
				r := o.op - lzrcOpRep
				v := o.reps[r]
				copy(o.reps[1:r+1], pv.reps[:r])
				o.reps[0] = v
			}
		}
		i := pos + k
		limit := min(lzrcMaxMatch, end-i)
		ps := uint32(i) & (lzrcPosStates - 1)
		st := o.state
		var ms []lzrcMatch
		if limit >= 4 {
			ms = e.find(i, limit)
		} else if i+4 <= len(e.win) {
			e.insert(i)
		}
		mPrice := rcPrice1(e.p.isMatch[st<<lzrcPosBits+ps])
		// literal
		var prev byte
		if i > 0 {
			prev = e.win[i-1]
		}
		var mb byte
		if int(o.reps[0]) <= i {
			mb = e.win[i-int(o.reps[0])]
		}
		lp := o.price + rcPrice0(e.p.isMatch[st<<lzrcPosBits+ps]) + e.litPrice(st, prev, e.win[i], mb)
		if lp < opts[k+1].price {
			opts[k+1] = lzrcOpt{price: lp, prev: int32(k), op: lzrcOpLit}
		}
		repBase := o.price + mPrice + rcPrice1(e.p.isRep[st])
		if int(o.reps[0]) <= i && mb == e.win[i] {
			sp := repBase + rcPrice0(e.p.isRepG0[st]) + rcPrice0(e.p.isRep0Long[st<<lzrcPosBits+ps])
			if sp < opts[k+1].price {
				opts[k+1] = lzrcOpt{price: sp, prev: int32(k), op: lzrcOpShort}
			}
		}
		if limit < lzrcMinMatch {
			continue
		}
		longest := 0
		for r := range uint32(4) {
			n := e.repLen(i, o.reps[r], limit)
			if n < lzrcMinMatch {
				continue
			}
			base := repBase + e.repSelPrice(r, st, ps)
			for l := n; l >= lzrcMinMatch; l-- {
				if k+l > horizon {
					continue
				}
				p := base + e.repLenPrices[ps][l]
				if t := &opts[k+l]; p < t.price {
					t.price, t.prev, t.op, t.len = p, int32(k), lzrcOpRep+r, uint32(l)
				}
			}
			longest = max(longest, n)
		}
		matchBase := o.price + mPrice + rcPrice0(e.p.isRep[st])
		lo := lzrcMinMatch
		lens := &e.lenPrices[ps]
		for _, m := range ms {
			hi := min(int(m.len), horizon-k)
			var dp [lzrcLenStates]uint32
			if lo <= hi {
				firstLS := min(lo-lzrcMinMatch, lzrcLenStates-1)
				lastLS := min(hi-lzrcMinMatch, lzrcLenStates-1)
				for ls := firstLS; ls <= lastLS; ls++ {
					dp[ls] = matchBase + e.distPrice(uint32(ls), m.dist-1)
				}
			}
			for l := lo; l <= hi; l++ {
				p := dp[min(l-lzrcMinMatch, lzrcLenStates-1)] + lens[l]
				if t := &opts[k+l]; p < t.price {
					t.price, t.prev, t.op, t.len, t.dist = p, int32(k), lzrcOpMatch, uint32(l), m.dist
				}
			}
			lo = int(m.len) + 1
			longest = max(longest, int(m.len))
		}
		if longest >= e.Nice && k+longest <= horizon {
			// A long match closes the segment: the path ends where it ends, and
			// the positions it covers are only indexed.
			last = k + longest
			for j := i + 1; j < pos+last && j+4 <= len(e.win); j++ {
				e.insert(j)
			}
			break
		}
	}
	return last
}

// account adds the price operation o at window position i is about to cost.
func (e *lzrcEncoder) ma315EncodeNarrow(dst, src []byte, limit int) ([]byte, bool) {
	e.restore(len(src))
	e.win = append(e.win[:e.dict], src...)
	e.win = append(e.win, 0, 0, 0, 0, 0, 0, 0, 0) // find reads up to 8 bytes past a short tail
	if cap(e.chain) < len(e.win) {
		c := make([]int32, len(e.win), 2*len(e.win))
		copy(c, e.chain[:e.dict])
		e.chain = c
	}
	e.chain = e.chain[:len(e.win)]
	e.reset()
	e.rc.reset(dst[len(dst):])
	start := len(dst)
	end := e.dict + len(src)
	if need := lzrcSegment + lzrcMaxMatch + 1; len(e.opts) < need {
		e.opts = make([]lzrcOpt, need)
	}
	stale := lzrcPriceEvery
	for pos := e.dict; pos < end; {
		if stale >= lzrcPriceEvery {
			e.updatePrices()
			stale = 0
		}
		n := e.ma315ParseNarrow(pos, end)
		stale += n
		pos = e.emit(pos, n)
		if len(e.rc.out)+int(e.rc.cacheSize) > limit+1 {
			return dst, false
		}
	}
	out := e.rc.finish()
	if len(out) > limit {
		return dst, false
	}
	return append(dst[:start], out...), true
}

func (e *lzrcEncoder) ma315ParseCount(pos, end int) int {
	opts := e.opts
	horizon := min(lzrcSegment, end-pos)
	for k := 1; k <= horizon; k++ {
		opts[k].price = lzrcInf
	}
	opts[0] = lzrcOpt{state: e.state, reps: e.reps}
	last := horizon
	for k := 0; k < last; k++ {
		o := &opts[k]
		if k > 0 {
			// Settle the node: its coder state after the operation that reached it.
			pv := &opts[o.prev]
			o.state, o.reps = pv.state, pv.reps
			switch {
			case o.op == lzrcOpLit:
				o.state = lzrcLitState(o.state)
			case o.op == lzrcOpShort:
				o.state = lzrcShortState(o.state)
			case o.op == lzrcOpMatch:
				o.state = lzrcMatchState(o.state)
				o.reps = [4]uint32{o.dist, pv.reps[0], pv.reps[1], pv.reps[2]}
			default:
				o.state = lzrcRepState(o.state)
				r := o.op - lzrcOpRep
				v := o.reps[r]
				copy(o.reps[1:r+1], pv.reps[:r])
				o.reps[0] = v
			}
		}
		i := pos + k
		limit := min(lzrcMaxMatch, end-i)
		ps := uint32(i) & (lzrcPosStates - 1)
		st := o.state
		var ms []lzrcMatch
		if limit >= 4 {
			ms = e.find(i, limit)
		} else if i+4 <= len(e.win) {
			e.insert(i)
		}
		mPrice := rcPrice1(e.p.isMatch[st<<lzrcPosBits+ps])
		// literal
		var prev byte
		if i > 0 {
			prev = e.win[i-1]
		}
		var mb byte
		if int(o.reps[0]) <= i {
			mb = e.win[i-int(o.reps[0])]
		}
		lp := o.price + rcPrice0(e.p.isMatch[st<<lzrcPosBits+ps]) + e.litPrice(st, prev, e.win[i], mb)
		if lp < opts[k+1].price {
			opts[k+1] = lzrcOpt{price: lp, prev: int32(k), op: lzrcOpLit}
		}
		repBase := o.price + mPrice + rcPrice1(e.p.isRep[st])
		if int(o.reps[0]) <= i && mb == e.win[i] {
			sp := repBase + rcPrice0(e.p.isRepG0[st]) + rcPrice0(e.p.isRep0Long[st<<lzrcPosBits+ps])
			if sp < opts[k+1].price {
				opts[k+1] = lzrcOpt{price: sp, prev: int32(k), op: lzrcOpShort}
			}
		}
		if limit < lzrcMinMatch {
			continue
		}
		longest := 0
		for r := range uint32(4) {
			n := e.repLen(i, o.reps[r], limit)
			if n < lzrcMinMatch {
				continue
			}
			base := repBase + e.repSelPrice(r, st, ps)
			for l := n; l >= lzrcMinMatch; l-- {
				if k+l > horizon {
					continue
				}
				p := base + e.repLenPrices[ps][l]
				if t := &opts[k+l]; p < t.price {
					t.price, t.prev, t.op, t.len = p, int32(k), lzrcOpRep+r, uint32(l)
				}
			}
			longest = max(longest, n)
		}
		matchBase := o.price + mPrice + rcPrice0(e.p.isRep[st])
		lo := lzrcMinMatch
		lens := &e.lenPrices[ps]
		for _, m := range ms {
			var dp [lzrcLenStates]uint32 // the distance's price under each length state
			for ls := range uint32(lzrcLenStates) {
				ma315All++
				dp[ls] = matchBase + e.distPrice(ls, m.dist-1)
			}
			hi := min(int(m.len), horizon-k)
			if lo <= hi {
				ma315Used += min(hi-lzrcMinMatch, lzrcLenStates-1) - min(lo-lzrcMinMatch, lzrcLenStates-1) + 1
			}
			for l := lo; l <= hi; l++ {
				p := dp[min(l-lzrcMinMatch, lzrcLenStates-1)] + lens[l]
				if t := &opts[k+l]; p < t.price {
					t.price, t.prev, t.op, t.len, t.dist = p, int32(k), lzrcOpMatch, uint32(l), m.dist
				}
			}
			lo = int(m.len) + 1
			longest = max(longest, int(m.len))
		}
		if longest >= e.Nice && k+longest <= horizon {
			// A long match closes the segment: the path ends where it ends, and
			// the positions it covers are only indexed.
			last = k + longest
			for j := i + 1; j < pos+last && j+4 <= len(e.win); j++ {
				e.insert(j)
			}
			break
		}
	}
	return last
}

// account adds the price operation o at window position i is about to cost.
func (e *lzrcEncoder) ma315EncodeCount(dst, src []byte, limit int) ([]byte, bool) {
	e.restore(len(src))
	e.win = append(e.win[:e.dict], src...)
	e.win = append(e.win, 0, 0, 0, 0, 0, 0, 0, 0) // find reads up to 8 bytes past a short tail
	if cap(e.chain) < len(e.win) {
		c := make([]int32, len(e.win), 2*len(e.win))
		copy(c, e.chain[:e.dict])
		e.chain = c
	}
	e.chain = e.chain[:len(e.win)]
	e.reset()
	e.rc.reset(dst[len(dst):])
	start := len(dst)
	end := e.dict + len(src)
	if need := lzrcSegment + lzrcMaxMatch + 1; len(e.opts) < need {
		e.opts = make([]lzrcOpt, need)
	}
	stale := lzrcPriceEvery
	for pos := e.dict; pos < end; {
		if stale >= lzrcPriceEvery {
			e.updatePrices()
			stale = 0
		}
		n := e.ma315ParseCount(pos, end)
		stale += n
		pos = e.emit(pos, n)
		if len(e.rc.out)+int(e.rc.cacheSize) > limit+1 {
			return dst, false
		}
	}
	out := e.rc.finish()
	if len(out) > limit {
		return dst, false
	}
	return append(dst[:start], out...), true
}
