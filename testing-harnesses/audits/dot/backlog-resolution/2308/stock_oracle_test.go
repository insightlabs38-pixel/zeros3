package main

import (
	"fmt"
	"io"
)

func stockStreamParse2308(r io.Reader, win *repDFWindow, h repDFHandler, opt repDFOptions) (*repDFStreamResult, error) {
	opt = opt.norm()
	repDFinitFixed()
	p := &repDFparser{br: repDFbitReader{src: r, data: make([]byte, 0, 64<<10)}, opt: opt}
	res := &repDFStreamResult{}
	for {
		if res.Blocks >= opt.MaxBlocks {
			return nil, fmt.Errorf("%w: more than %d blocks", repDFErrLimit, opt.MaxBlocks)
		}
		start := p.br.bitPos()
		hdr, err := p.br.bits(3)
		if err != nil {
			return nil, repDFstreamErr(&p.br, err)
		}
		b := repDFBlock{Final: hdr&1 == 1, Kind: repDFBlockKind(hdr >> 1), StartBit: start, PlainOff: int(win.Len())}
		ntok := 0
		switch b.Kind {
		case repDFStored:
			err = repDFstreamStored(p, win, h, &b)
		case repDFFixed:
			if err = h.BeginBlock(&b); err == nil {
				ntok, err = stockStreamTokens2308(p, win, h, repDFfixedLit, repDFfixedDist, res)
			}
		case repDFDynamic:
			var lit, dist *repDFdecoder
			if lit, dist, err = p.dynamicHeader(&b); err == nil {
				if err = h.BeginBlock(&b); err == nil {
					ntok, err = stockStreamTokens2308(p, win, h, lit, dist, res)
				}
			}
		default:
			return nil, repDFcorrupt(start, "reserved block type 3")
		}
		if err != nil {
			return nil, repDFstreamErr(&p.br, err)
		}
		b.EndBit = p.br.bitPos()
		b.PlainLen = int(win.Len()) - b.PlainOff
		if err := h.EndBlock(&b, ntok); err != nil {
			return nil, err
		}
		res.Blocks++
		if b.Final {
			break
		}
	}
	n := uint((8 - p.br.bitPos()%8) % 8)
	v, err := p.br.bits(n)
	if err != nil {
		return nil, repDFstreamErr(&p.br, err)
	}
	res.TailPadBits, res.TailPadLen = uint8(v), uint8(n)
	res.Consumed = (p.br.bitPos() + 7) / 8
	res.Plain = win.Len()
	res.Rest = p.br.leftover()
	return res, nil
}
func stockStreamTokens2308(p *repDFparser, win *repDFWindow, h repDFHandler, lit, dist *repDFdecoder, res *repDFStreamResult) (int, error) {
	br := &p.br
	n := 0
	for {
		sym, err := lit.decode(br)
		if err != nil {
			return n, err
		}
		if sym == 256 {
			return n, nil
		}
		n++
		res.Tokens++
		if sym < 256 {
			win.Put(byte(sym))
			if err := h.Token(repDFLiteral(byte(sym))); err != nil {
				return n, err
			}
			continue
		}
		if sym > 285 {
			return n, repDFcorrupt(br.bitPos(), "invalid length symbol")
		}
		le, err := br.bits(uint(repDFlenExtra[sym-257]))
		if err != nil {
			return n, err
		}
		dc, err := dist.decode(br)
		if err != nil {
			return n, err
		}
		if dc > 29 {
			return n, repDFcorrupt(br.bitPos(), "invalid distance symbol")
		}
		de, err := br.bits(uint(repDFdistExtr[dc]))
		if err != nil {
			return n, err
		}
		t := repDFMatch(sym, le, dc, de)
		d := t.Distance()
		if int64(d) > win.Len() {
			return n, repDFcorrupt(br.bitPos(), "distance beyond start of output")
		}
		stockCopy2308(win, d, t.Length())
		if err := h.Token(t); err != nil {
			return n, err
		}
	}
}
func stockCopy2308(w *repDFWindow, d, length int) {
	for i := 0; i < length; i++ {
		w.buf[w.n&w.mask] = w.buf[(w.n-int64(d))&w.mask]
		w.n++
	}
}
