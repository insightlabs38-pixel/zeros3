package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"os"
	"slices"
)

func ociCutStock1654(f *os.File, size int64, sum [32]byte, path string) (ociFile, map[[32]byte]ociSrc, error) {
	out := ociFile{path: path, sum: sum, size: size, how: ociChunks}
	c := &ociCutter{f: f, file: &out, src: map[[32]byte]ociSrc{}, index: map[[32]byte]int{}}
	if size <= ociAlone {
		b, err := c.load(0, size)
		out.how, out.data = ociInline, bytes.Clone(b)
		return out, nil, err
	}
	if err := c.members(size); err != nil {
		return out, nil, err
	}
	c.seal(&c.group, len(c.group.data))
	c.flush(true)
	order := make([]int, len(c.at))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return cmp.Compare(c.at[a], c.at[b]) })
	pieces := make([]ociPiece, 0, len(order))
	for _, i := range order {
		p := out.pieces[i]
		if n := len(pieces) - 1; n >= 0 && pieces[n].chunk == p.chunk && (p.chunk < 0 || pieces[n].off+pieces[n].n == p.off) {
			pieces[n].n += p.n
			continue
		}
		if p.chunk < 0 {
			p.off = 0
		}
		pieces = append(pieces, p)
	}
	out.pieces = pieces
	return out, c.src, nil
}

func stableFrameGroups1672(c *ociCutter, frames []ociZstdSpan) error {
	const minGroup, maxGroup = 8 << 10, 16 << 10
	var strand ociStrand
	flush := func() { c.seal(&strand, len(strand.data)) }
	for _, f := range frames {
		n := f.end - f.start
		if f.skip || n > maxGroup {
			flush()
			if n > maxGroup {
				if e := c.region(f.start, f.end); e != nil {
					return e
				}
			} else {
				b, e := c.load(f.start, n)
				if e != nil {
					return e
				}
				strand.add(f.start, b)
				flush()
			}
			continue
		}
		if int64(len(strand.data))+n > maxGroup {
			flush()
		}
		b, e := c.load(f.start, n)
		if e != nil {
			return e
		}
		h := sha256.Sum256(b)
		strand.add(f.start, b)
		if len(strand.data) >= minGroup && h[0]&1 == 0 {
			flush()
		}
	}
	flush()
	return nil
}
func ociCutStable1672(f *os.File, size int64, sum [32]byte, path string) (ociFile, map[[32]byte]ociSrc, error) {
	out := ociFile{path: path, sum: sum, size: size, how: ociChunks}
	c := &ociCutter{f: f, file: &out, src: map[[32]byte]ociSrc{}, index: map[[32]byte]int{}}
	if size <= ociAlone {
		b, err := c.load(0, size)
		out.how, out.data = ociInline, bytes.Clone(b)
		return out, nil, err
	}
	frames := ociZstdFrames(f, size)
	if frames != nil {
		if err := stableFrameGroups1672(c, frames); err != nil {
			return out, nil, err
		}
	} else if err := c.members(size); err != nil {
		return out, nil, err
	}
	c.seal(&c.group, len(c.group.data))
	c.flush(true)
	order := make([]int, len(c.at))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return cmp.Compare(c.at[a], c.at[b]) })
	pieces := make([]ociPiece, 0, len(order))
	for _, i := range order {
		p := out.pieces[i]
		if n := len(pieces) - 1; n >= 0 && pieces[n].chunk == p.chunk && (p.chunk < 0 || pieces[n].off+pieces[n].n == p.off) {
			pieces[n].n += p.n
			continue
		}
		if p.chunk < 0 {
			p.off = 0
		}
		pieces = append(pieces, p)
	}
	out.pieces = pieces
	return out, c.src, nil
}

func (c *ociCutter) zstdFramesGreedy1679(frames []ociZstdSpan) error {
	const target int64 = 16 << 10
	lo, hi := int64(0), int64(0)
	emit := func() error {
		if hi == lo {
			return nil
		}
		b, err := c.load(lo, hi-lo)
		if err != nil {
			return err
		}
		var strand ociStrand
		strand.add(lo, b)
		c.seal(&strand, len(b))
		lo = hi
		return nil
	}
	for _, f := range frames {
		if f.skip || f.end-f.start > target {
			if err := emit(); err != nil {
				return err
			}
			if f.end-f.start > target {
				if err := c.region(f.start, f.end); err != nil {
					return err
				}
			} else {
				lo, hi = f.start, f.end
				if err := emit(); err != nil {
					return err
				}
			}
			lo, hi = f.end, f.end
			continue
		}
		if f.end-lo > target {
			if err := emit(); err != nil {
				return err
			}
		}
		hi = f.end
	}
	return emit()
}

func ociCutGreedy1679(f *os.File, size int64, sum [32]byte, path string) (ociFile, map[[32]byte]ociSrc, error) {
	out := ociFile{path: path, sum: sum, size: size, how: ociChunks}
	c := &ociCutter{f: f, file: &out, src: map[[32]byte]ociSrc{}, index: map[[32]byte]int{}}
	if size <= ociAlone {
		b, err := c.load(0, size)
		out.how, out.data = ociInline, bytes.Clone(b)
		return out, nil, err
	}
	frames := ociZstdFrames(f, size)
	if frames != nil {
		if err := c.zstdFramesGreedy1679(frames); err != nil {
			return out, nil, err
		}
	} else if err := c.members(size); err != nil {
		return out, nil, err
	}
	c.seal(&c.group, len(c.group.data))
	c.flush(true)
	order := make([]int, len(c.at))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return cmp.Compare(c.at[a], c.at[b]) })
	pieces := make([]ociPiece, 0, len(order))
	for _, i := range order {
		p := out.pieces[i]
		if n := len(pieces) - 1; n >= 0 && pieces[n].chunk == p.chunk && (p.chunk < 0 || pieces[n].off+pieces[n].n == p.off) {
			pieces[n].n += p.n
			continue
		}
		if p.chunk < 0 {
			p.off = 0
		}
		pieces = append(pieces, p)
	}
	out.pieces = pieces
	return out, c.src, nil
}
