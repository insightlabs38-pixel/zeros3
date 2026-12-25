package main

import (
	"fmt"
	"io"
)

func repDFStreamParseAt1065(r io.Reader, win *repDFWindow, h repDFHandler, opt repDFOptions, prefixBits uint) (*repDFStreamResult, error) {
	opt = opt.norm()
	repDFinitFixed()
	p := &repDFparser{br: repDFbitReader{src: r, data: make([]byte, 0, 64<<10)}, opt: opt}
	if prefixBits > 0 {
		if _, err := p.br.bits(prefixBits); err != nil {
			return nil, err
		}
	}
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
				ntok, err = repDFstreamTokens(p, win, h, repDFfixedLit, repDFfixedDist, res)
			}
		case repDFDynamic:
			var lit, dist *repDFdecoder
			if lit, dist, err = p.dynamicHeader(&b); err == nil {
				if err = h.BeginBlock(&b); err == nil {
					ntok, err = repDFstreamTokens(p, win, h, lit, dist, res)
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
