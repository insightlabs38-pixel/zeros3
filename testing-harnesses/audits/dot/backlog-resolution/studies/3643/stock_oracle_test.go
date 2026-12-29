package main

import (
	"errors"
	"io"
)

func (f *repPQFile) stockPages3643(r io.ReaderAt, c *repPQChunk, fn func(p *repPQPage, hdr []byte) error) error {
	off := c.Start
	win := make([]byte, 0, 512)
	n := 0
	for off < c.End {
		if n++; n > f.lim.MaxPages {
			return repPQlimitErr("more than %d pages", f.lim.MaxPages)
		}
		want := 512
		var p *repPQPage
		for {
			w := int64(want)
			if w > c.End-off {
				w = c.End - off
			}
			if int64(cap(win)) < w {
				win = make([]byte, 0, w)
			}
			win = win[:w]
			if err := repPQreadFull(r, win, off); err != nil {
				return err
			}
			var err error
			p, err = repPQParsePageHeader(win, f.lim)
			if err == nil {
				break
			}
			if errors.Is(err, repTCErrShort) && w < c.End-off && want < f.lim.MaxHeader {
				want = min(want*4, f.lim.MaxHeader)
				continue
			}
			if errors.Is(err, repTCErrShort) {
				return repPQcorrupt("page header at %d runs past its column chunk", off)
			}
			return err
		}
		p.Off = off
		if p.End() > c.End || p.End() < p.Off {
			return repPQcorrupt("page at %d (%d header + %d payload bytes) runs past its chunk end %d", off, p.HdrLen, p.Comp, c.End)
		}
		if err := fn(p, win[:p.HdrLen]); err != nil {
			return err
		}
		off = p.End()
	}
	if off != c.End {
		return repPQcorrupt("pages end at %d, chunk ends at %d", off, c.End)
	}
	return nil
}
