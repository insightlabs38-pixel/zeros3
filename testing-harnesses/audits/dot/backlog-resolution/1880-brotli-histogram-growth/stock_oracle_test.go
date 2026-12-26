package main

type histGeometry1880 struct{ bytes, nctx, litAlloc, litUsed, cmdAlloc, cmdUsed, distAlloc, distUsed int }

func (s *hcBrotliz3Stream) profileRun1880(op hcBrotliz3Op, in []byte, stats *[]histGeometry1880, stock bool) error {
	e := s.e
	if s.err != nil {
		return s.err
	}
	if s.done {
		if len(in) != 0 || op != hcBrotliz3OpFinish {
			return hcBrotliz3ErrUnsupported
		}
		return nil
	}
	if int64(e.inputPos)+int64(len(in)) >= hcBrotliz3_maxStream {
		return hcBrotliz3ErrUnsupported
	}
	for {
		rem := e.remainingBlock()
		if rem != 0 && len(in) != 0 {
			n := min(rem, len(in))
			e.copyInput(in[:n])
			in = in[n:]
			continue
		}
		if rem == 0 || op != hcBrotliz3OpProcess {
			isLast := len(in) == 0 && op == hcBrotliz3OpFinish
			force := len(in) == 0 && op == hcBrotliz3OpFlush
			e.updateSizeHint(len(in))
			e.profileEncode1880(isLast, force, stats, stock)
			if e.failed {
				s.err = hcBrotliz3_errMismatch
				return s.err
			}
			s.emit()
			if force && e.w.nacc != 0 { // InjectBytePaddingBlock: an empty metadata block pads to a byte boundary
				e.w.write(6, 6)
				e.w.align()
				s.emit()
			}
			if isLast {
				s.done = true
				return s.err
			}
			if force {
				return s.err
			}
			continue
		}
		return s.err
	}
}
func (e *hcBrotliz3_encoder) profileEncode1880(isLast, forceFlush bool, stats *[]histGeometry1880, stock bool) {
	bytes := e.unprocessed()
	pos := e.lastProcessed
	if bytes == 0 { // no new input; still might want to flush or finish
		if e.rb.data == nil {
			if isLast { // complete finalized stream
				e.w.write(2, 3)
				e.w.align()
			}
			return
		}
		if !isLast && !forceFlush {
			return
		}
	}
	if e.h == nil {
		e.h = hcBrotliz3_newHasher(e.quality, e.lgwin, int(e.hint), int(e.rb.mask), e.legacy, hcBrotliz3_theDict.Load())
	}
	// InitOrStitchToPreviousBlock
	if bytes >= e.h.typeLen()-1 && pos >= 3 {
		e.h.store(e.rb.buf, pos-3)
		e.h.store(e.rb.buf, pos-2)
		e.h.store(e.rb.buf, pos-1)
	}
	if len(e.cmds) > 0 && e.lastInsertLen == 0 {
		e.extendLastCommand(&bytes, &pos)
	}
	e.createBackwardReferences(bytes, pos)
	if e.probe != nil && !e.probe.check(e.cmds, e.lastFlush) {
		e.failed = true
		return
	}
	maxLength := 1 << uint(min(1+max(e.lgwin, e.lgblock), 24))
	processed := e.inputPos - e.lastFlush
	if !isLast && !forceFlush && processed+e.block() <= maxLength && e.numLiterals < maxLength/8 && len(e.cmds) < maxLength/8 {
		e.lastProcessed = e.inputPos // merge with the next input block
		return
	}
	if e.lastInsertLen > 0 {
		e.cmds = append(e.cmds, hcBrotliz3_command{})
		e.cmds[len(e.cmds)-1].initInsert(uint32(e.lastInsertLen))
		e.numLiterals += e.lastInsertLen
		e.lastInsertLen = 0
	}
	if !isLast && e.inputPos == e.lastFlush {
		return // nothing new and the stream continues
	}
	e.profileMeta1880(e.inputPos-e.lastFlush, isLast, stats, stock)
	if e.probe != nil {
		if e.stored {
			e.probe.advance(0)
		} else {
			e.probe.advance(len(e.cmds))
		}
	}
	e.lastFlush, e.lastProcessed = e.inputPos, e.inputPos
	if e.lastFlush > 0 {
		e.prev1 = e.rb.buf[(e.lastFlush-1)&int(e.rb.mask)]
	}
	if e.lastFlush > 1 {
		e.prev2 = e.rb.buf[(e.lastFlush-2)&int(e.rb.mask)]
	}
	e.cmds = e.cmds[:0]
	e.numLiterals = 0
	copy(e.savedDist[:], e.distCache[:4])
}
func (e *hcBrotliz3_encoder) profileMeta1880(bytes int, isLast bool, stats *[]histGeometry1880, stock bool) {
	w := &e.w
	e.stored = true
	if bytes == 0 {
		w.write(2, 3)
		w.align()
		return
	}
	lin := e.linearize(bytes)
	data := lin[2 : 2+bytes]
	if !e.shouldCompress(bytes, data) {
		copy(e.distCache[:4], e.savedDist[:])
		w.uncompressedMetaBlock(isLast, data)
		return
	}
	m := w.mark()
	nctx, ctxMap := hcBrotliz3_decideLiteralContexts(lin, 2, bytes, e.quality, int(e.hint))
	var mb *hcBrotliz3_metaBlock
	if stock {
		mb = stockBuildMeta1880(lin, 2, e.prev1, e.prev2, nctx, ctxMap, e.cmds)
	} else {
		mb = hcBrotliz3_buildMetaBlockGreedy(lin, 2, e.prev1, e.prev2, nctx, ctxMap, e.cmds)
	}
	*stats = append(*stats, histGeometry1880{bytes: bytes, nctx: nctx, litAlloc: len(mb.litH), litUsed: mb.nLitH * 256, cmdAlloc: len(mb.cmdH), cmdUsed: mb.nCmdH * hcBrotliz3_numCommandSymbols, distAlloc: len(mb.distH), distUsed: mb.nDistH * hcBrotliz3_numDistSymbols})

	w.storeMetaBlock(lin, 2, bytes, e.prev1, e.prev2, isLast, e.cmds, mb)
	e.stored = false
	if bytes+4 < w.bitsSince(m)>>3 {
		e.stored = true
		copy(e.distCache[:4], e.savedDist[:])
		w.reset(m)
		w.uncompressedMetaBlock(isLast, data)
	}
}

func stockNewSplitter1880(alpha, nctx, minBlock int, thr float64, numSymbols int, split *hcBrotliz3_blockSplit) *hcBrotliz3_splitter {
	maxBlocks := numSymbols/minBlock + 1
	s := &hcBrotliz3_splitter{alpha: alpha, nctx: nctx, minBlock: minBlock, thr: thr, split: split, target: minBlock}
	s.maxTypes = hcBrotliz3_maxBlockTypes / nctx
	if nctx == 1 {
		s.maxTypes = hcBrotliz3_maxBlockTypes
	}
	types := min(maxBlocks, s.maxTypes+1)
	s.nHist = types * nctx
	s.hist = make([]uint32, (s.nHist+nctx)*alpha)
	s.combined = make([]uint32, 2*nctx*alpha)
	split.types = make([]uint8, 0, maxBlocks)
	split.lengths = make([]uint32, 0, maxBlocks)
	return s
}
func stockBuildMeta1880(data []byte, pos int, prev1, prev2 byte, nctx int, ctxMap *[64]uint32, cmds []hcBrotliz3_command) *hcBrotliz3_metaBlock {
	mb := &hcBrotliz3_metaBlock{}
	numLit := 0
	for i := range cmds {
		numLit += int(cmds[i].insertLen)
	}
	lit := stockNewSplitter1880(256, nctx, 512, 400.0, numLit, &mb.lit)
	cmd := stockNewSplitter1880(hcBrotliz3_numCommandSymbols, 1, 1024, 500.0, len(cmds), &mb.cmd)
	dist := stockNewSplitter1880(hcBrotliz3_numDistSymbols, 1, 512, 100.0, len(cmds), &mb.dist)
	for i := range cmds {
		c := &cmds[i]
		cmd.add(int(c.cmdPrefix), 0)
		for j := c.insertLen; j != 0; j-- {
			l := data[pos]
			if nctx == 1 {
				lit.add(int(l), 0)
			} else {
				lit.add(int(l), int(ctxMap[hcBrotliz3_utf8Context(prev1, prev2)]))
			}
			prev2, prev1 = prev1, l
			pos++
		}
		pos += int(c.copyLength())
		if c.copyLength() != 0 {
			prev2, prev1 = data[pos-2], data[pos-1]
			if c.cmdPrefix >= 128 {
				dist.add(int(c.distPrefix&0x3FF), 0)
			}
		}
	}
	lit.finish(true)
	cmd.finish(true)
	dist.finish(true)
	mb.litH, mb.nLitH = lit.hist, lit.nHist
	mb.cmdH, mb.nCmdH = cmd.hist, cmd.nHist
	mb.distH, mb.nDistH = dist.hist, dist.nHist
	if nctx > 1 {
		mb.litCtxMap = make([]uint32, mb.lit.numTypes<<6)
		for i := 0; i < mb.lit.numTypes; i++ {
			for j := 0; j < 64; j++ {
				mb.litCtxMap[i<<6+j] = uint32(i*nctx) + ctxMap[j]
			}
		}
	}
	// BrotliOptimizeHistograms
	var good [hcBrotliz3_numCommandSymbols]uint8
	for i := 0; i < mb.nLitH; i++ {
		hcBrotliz3_optimizeHuffmanCountsForRle(mb.litH[i*256:(i+1)*256], good[:])
	}
	for i := 0; i < mb.nCmdH; i++ {
		hcBrotliz3_optimizeHuffmanCountsForRle(mb.cmdH[i*hcBrotliz3_numCommandSymbols:(i+1)*hcBrotliz3_numCommandSymbols], good[:])
	}
	for i := 0; i < mb.nDistH; i++ {
		hcBrotliz3_optimizeHuffmanCountsForRle(mb.distH[i*hcBrotliz3_numDistSymbols:(i+1)*hcBrotliz3_numDistSymbols], good[:])
	}
	return mb
}
