package main

import (
	"fmt"
	"io"
	"runtime"
	"slices"
)

// Exact native whole replay clone with conditional two-unit idle grouping only.
func ib394Replay(w io.Writer, skel []byte, unit func(i int) ([]byte, error), plain io.Reader, opt repIRStreamDecodeOptions) error {
	if opt.MaxUnitPlain == 0 {
		opt.MaxUnitPlain = 1 << 20
	}
	sk, err := repIRParseSkeleton(skel, 1<<40)
	if err != nil {
		return err
	}
	if sk.Codec != repIRPred {
		return repIRcorrupt("streaming reconstruction supports the predictive codec only")
	}
	workers := opt.Workers
	if workers == 0 {
		workers = min(runtime.GOMAXPROCS(0), 4)
	}
	// plaintext placement of units around stored blocks (as in Decode)
	type stored struct{ atTok, n int }
	var sts []stored
	tok := 0
	var total int64 // the stream's plaintext: the ring never needs more (DF107)
	for i := range sk.Blocks {
		if sk.Blocks[i].Kind == repDFStored {
			sts = append(sts, stored{tok, sk.Blocks[i].StoredLen})
			total += int64(sk.Blocks[i].StoredLen)
		}
		tok += sk.Blocks[i].NTokens
	}
	for _, u := range sk.Units {
		total += int64(u.PlainLen)
	}
	// DF107: a stream shorter than the ring is held whole (it never wraps), so a small ZIP entry no longer
	// allocates and zeroes a 4 MiB ring (d-pywheel whole reads spent 48% of CPU there)
	win := repDFNewWindow(int(min(int64(opt.MaxUnitPlain+2*repIRwarmMax+4096+repIRdecodeAhead), total+4096)))
	var cc repIRcountCRC
	sw := repDFNewStreamWriter(io.MultiWriter(&cc, w))
	rd := &repIRplainFeed{r: plain, win: win}
	startPos := make([]int64, len(sk.Units))
	tokStart := make([]int, len(sk.Units))
	{
		var acc int64
		si, ti := 0, 0
		for k, u := range sk.Units {
			for si < len(sts) && sts[si].atTok <= ti {
				acc += int64(sts[si].n)
				si++
			}
			if si < len(sts) && sts[si].atTok < ti+u.NTokens {
				return repIRcorrupt("unit %d spans a stored block", k)
			}
			if u.PlainLen > opt.MaxUnitPlain {
				return fmt.Errorf("%w: unit %d has %d plaintext bytes (max %d)", repIRErrLimit, k, u.PlainLen, opt.MaxUnitPlain)
			}
			startPos[k], tokStart[k] = acc, ti
			acc += int64(u.PlainLen)
			ti += u.NTokens
		}
	}
	if opt.UnitBits != nil && len(opt.UnitBits) != len(sk.Units) {
		return repIRcorrupt("seek index lists %d units, the skeleton %d", len(opt.UnitBits), len(sk.Units))
	}
	written, checked := 0, 0 // tokens written; units whose starting bit was compared with the seek index
	put := func(t repDFToken) error {
		if checked < len(opt.UnitBits) && written == tokStart[checked] {
			if sw.BitPos() != opt.UnitBits[checked] {
				return repIRcorrupt("unit %d starts at bit %d, the seek index says %d", checked, sw.BitPos(), opt.UnitBits[checked])
			}
			checked++
		}
		written++
		return sw.Token(t)
	}

	var (
		pos      int64
		unitIdx  int // next unit to load
		runs     []repIRRun
		ri       int
		lits     uint32
		unitLeft int
	)
	// Units are decoded on a bounded pool ahead of the token writer: each needs only a private copy of its plaintext
	// window, and the ring holds at most decodeAhead bytes beyond the unit being written. After the first few,
	// consecutive units travel together: they share the copy, and each goes on with the chains of the one before.
	var ahead []*repIRunitDecode
	nextIssue := 0
	sem := make(chan struct{}, workers)
	var inline repIRcarry // of the writing goroutine (workers 1)
	defer inline.release()
	issue := func() error {
		for nextIssue < len(sk.Units) && len(ahead) < 2*workers*repIRbatchUnits {
			foreground := opt.ForegroundBusy != nil && opt.ForegroundBusy()
			busy := foreground && len(ahead) >= max(1, workers/2)
			if busy || nextIssue < 2*workers && len(ahead) >= 2*workers {
				break
			}
			first, n := nextIssue, 1
			if workers > 1 && first >= 2*workers {
				if opt.ForegroundBusy == nil {
					n = repIRbatchUnits
				} else if !foreground && len(ahead) < workers {
					n = 2
				}
			}
			unitEnd := func(k int) int64 { return startPos[k] + int64(sk.Units[k].PlainLen) }
			if len(ahead) > 0 && unitEnd(first)-pos > repIRdecodeAhead {
				break
			}
			last := first
			for last+1 < min(first+n, len(sk.Units)) && startPos[last+1] == unitEnd(last) && unitEnd(last+1)-pos <= repIRdecodeAhead {
				last++
			}
			if opt.Checkpoint != nil {
				if err := opt.Checkpoint(); err != nil {
					return err
				}
			}
			if err := rd.upto(unitEnd(last)); err != nil {
				return err
			}
			batch := make([]*repIRunitDecode, 0, last-first+1)
			datas := make([][]byte, 0, last-first+1)
			for k := first; k <= last; k++ {
				data, err := unit(k)
				if err != nil {
					return err
				}
				if workers > 1 {
					data = slices.Clone(data)
				}
				batch, datas = append(batch, &repIRunitDecode{done: make(chan struct{})}), append(datas, data)
			}
			wbase := max(0, startPos[first]-repIRwarmMax)
			pl := win.Read(wbase, unitEnd(last))
			job := func(carry *repIRcarry) {
				for i, d := range batch {
					k := first + i
					end := int(unitEnd(k) - wbase)
					if d.runs, d.err = repIRnewPredictor(pl[:end], 0).decodeUnitCarry(datas[i], int(startPos[k]-wbase), sk.Units[k].PlainLen, opt.buckets, carry, startPos[k]); d.err != nil {
						d.err = fmt.Errorf("unit %d: %w", k, d.err)
					}
					close(d.done)
				}
			}
			if workers > 1 {
				pl = repIRcloneBuf(pl)
				go func() {
					sem <- struct{}{}
					defer func() { <-sem }()
					var carry repIRcarry
					job(&carry)
					carry.release()
					repIRfreeBuf(pl)
				}()
			} else {
				job(&inline)
			}
			ahead = append(ahead, batch...)
			nextIssue = last + 1
		}
		return nil
	}
	loadUnit := func() error {
		if unitIdx >= len(sk.Units) {
			return repIRcorrupt("token stream exhausted")
		}
		u := sk.Units[unitIdx]
		if startPos[unitIdx] != pos {
			return repIRcorrupt("unit %d starts at %d, expected %d", unitIdx, startPos[unitIdx], pos)
		}
		if err := issue(); err != nil {
			return err
		}
		d := ahead[0]
		ahead = ahead[1:]
		<-d.done
		if d.err != nil {
			return d.err
		}
		runs = d.runs
		n, pl2 := 0, 0
		for _, r := range runs {
			n += r.tokens()
			pl2 += r.plainLen()
		}
		if n != u.NTokens || pl2 != u.PlainLen {
			return repIRcorrupt("unit %d decodes to %d tokens / %d bytes, index says %d / %d", unitIdx, n, pl2, u.NTokens, u.PlainLen)
		}
		ri, lits, unitLeft = 0, 0, u.NTokens
		unitIdx++
		return nil
	}
	nextTok := func() (repDFToken, error) {
		for unitLeft == 0 {
			if err := loadUnit(); err != nil {
				return 0, err
			}
		}
		run := runs[ri]
		var t repDFToken
		if lits < run.Lits {
			if err := rd.upto(pos + 1); err != nil {
				return 0, err
			}
			t = repDFLiteral(win.Read(pos, pos+1)[0])
			lits++
			pos++
		} else {
			t = run.M
			if t == 0 {
				return 0, repIRcorrupt("unit run without a match")
			}
			ri, lits = ri+1, 0
			if int64(t.Distance()) > pos {
				return 0, repIRcorrupt("match distance %d at %d", t.Distance(), pos)
			}
			pos += int64(t.Length())
		}
		unitLeft--
		return t, nil
	}

	for bi := range sk.Blocks {
		m := &sk.Blocks[bi]
		b := repDFBlock{Final: m.Final, Kind: m.Kind}
		switch m.Kind {
		case repDFStored:
			b.PadBits, b.PadLen, b.PlainLen, b.AutoPad = m.PadBits, m.PadLen, m.StoredLen, m.AutoPad
			if err := rd.upto(pos + int64(m.StoredLen)); err != nil {
				return err
			}
			if m.StoredLen > opt.MaxUnitPlain {
				return fmt.Errorf("%w: stored block of %d bytes", repIRErrLimit, m.StoredLen)
			}
			data := win.Read(pos, pos+int64(m.StoredLen))
			if err := sw.Begin(&b); err != nil {
				return err
			}
			if err := sw.Stored(&b, data); err != nil {
				return err
			}
			pos += int64(m.StoredLen)
			continue
		}
		var buf []repDFToken
		if m.Kind == repDFDynamic && !m.Pred {
			b.HLIT, b.HDIST, b.HCLEN, b.CLLens, b.CLSyms = m.HLIT, m.HDIST, m.HCLEN, m.CLLens, m.CLSyms
			if b.LitLens, b.DistLens = repIRExpandLengths(m); b.LitLens == nil {
				return repIRcorrupt("block %d code lengths", bi)
			}
		}
		if m.Pred { // the header depends on every token of the block
			start := pos
			buf = make([]repDFToken, 0, m.NTokens)
			for j := 0; j < m.NTokens; j++ {
				t, err := nextTok()
				if err != nil {
					return err
				}
				buf = append(buf, t)
			}
			kind, pm, ok := repIRzlibBlock(buf, int(pos-start))
			if !ok || kind != repDFDynamic {
				return repIRcorrupt("block %d: predicted header is not dynamic", bi)
			}
			b.HLIT, b.HDIST, b.HCLEN, b.CLLens, b.CLSyms = pm.HLIT, pm.HDIST, pm.HCLEN, pm.CLLens, pm.CLSyms
			if b.LitLens, b.DistLens = repIRExpandLengths(&pm); b.LitLens == nil {
				return repIRcorrupt("block %d: predicted code lengths", bi)
			}
		}
		if err := sw.Begin(&b); err != nil {
			return err
		}
		if m.Pred {
			for _, t := range buf {
				if err := put(t); err != nil {
					return err
				}
			}
		} else {
			for j := 0; j < m.NTokens; j++ {
				t, err := nextTok()
				if err != nil {
					return err
				}
				if err := put(t); err != nil {
					return err
				}
			}
		}
		if err := sw.End(); err != nil {
			return err
		}
	}
	if unitLeft != 0 || unitIdx != len(sk.Units) || checked != len(opt.UnitBits) {
		return repIRcorrupt("units not fully consumed")
	}
	if err := sw.Finish(sk.TailPadBits, sk.TailPadLen); err != nil {
		return err
	}
	if err := rd.drainCheck(pos); err != nil {
		return err
	}
	if int(cc.n) != sk.StreamLen || cc.crc != sk.CRC {
		return repIRcorrupt("replayed stream is %d bytes crc %08x, skeleton says %d crc %08x", cc.n, cc.crc, sk.StreamLen, sk.CRC)
	}
	return nil
}
