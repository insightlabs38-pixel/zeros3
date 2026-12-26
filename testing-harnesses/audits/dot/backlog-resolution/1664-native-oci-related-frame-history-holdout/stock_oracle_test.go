package main

import (
	"bytes"
	"cmp"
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
