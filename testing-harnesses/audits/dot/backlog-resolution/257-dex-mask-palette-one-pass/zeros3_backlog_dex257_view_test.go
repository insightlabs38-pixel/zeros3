package main

import (
	"fmt"
	"io"
	"sort"
)

type dex257Mask struct {
	b [5]byte
	n uint8
}
type dex257Patch struct {
	off  uint32
	code uint8
}

func (v *dex257View) patch(p dex257Patch) repIXPatch {
	x := v.palette[p.code]
	return repIXPatch{Off: int64(p.off), Bytes: x.b, Len: x.n}
}

type dex257View struct {
	r       io.ReaderAt
	spans   []repIXviewSpan
	patches []dex257Patch
	palette []dex257Mask
	size    int64
}

// Port source: zeros3-z3/idxref/window.go
func dex257NewView(r io.ReaderAt, size int64, excised []repIXSpan, patches []dex257Patch, palette []dex257Mask) (*dex257View, error) {
	if size < 0 || len(patches) > 4<<20 || len(excised) > 1<<16 {
		return nil, repIXbad("masked view limits")
	}
	v := &dex257View{r: r, patches: patches, palette: palette}
	pos := int64(0)
	for _, x := range excised {
		if x.Off < pos || x.Off > size || x.Len < 0 || x.Len > size-x.Off {
			return nil, repIXbad("excised geometry")
		}
		if pos < x.Off {
			v.spans = append(v.spans, repIXviewSpan{pos, v.size, x.Off - pos})
			v.size += x.Off - pos
		}
		pos = x.Off + x.Len
	}
	if pos < size {
		v.spans = append(v.spans, repIXviewSpan{pos, v.size, size - pos})
		v.size += size - pos
	}
	sort.SliceStable(v.patches, func(i, j int) bool { return v.patches[i].off < v.patches[j].off })
	end := int64(0)
	for _, packed := range v.patches {
		if int(packed.code) >= len(v.palette) {
			return nil, repIXbad("mask palette")
		}
		p := v.patch(packed)
		if p.Len == 0 || p.Len > 5 || p.Off < end || p.Off > size || int64(p.Len) > size-p.Off {
			return nil, repIXbad("mask geometry")
		}
		end = p.Off + int64(p.Len)
	}
	return v, nil
}

// Port source: zeros3-z3/idxref/window.go
func (v *dex257View) Size() int64 { return v.size }

// Port source: zeros3-z3/idxref/window.go
func (v *dex257View) ReadAt(b []byte, off int64) (int, error) {
	if off < 0 {
		return 0, fmt.Errorf("negative payload offset")
	}
	if len(b) == 0 {
		return 0, nil
	}
	if off >= v.size {
		return 0, io.EOF
	}
	n := 0
	for n < len(b) && off < v.size {
		i := sort.Search(len(v.spans), func(i int) bool { return v.spans[i].payload+v.spans[i].n > off })
		s := v.spans[i]
		file := s.file + off - s.payload
		take := int64(len(b) - n)
		if take > s.n-(off-s.payload) {
			take = s.n - (off - s.payload)
		}
		dst := b[n : n+int(take)]
		got, err := v.r.ReadAt(dst, file)
		if err != nil && err != io.EOF {
			return n + got, err
		}
		if got != len(dst) {
			return n + got, io.ErrUnexpectedEOF
		}
		j := sort.Search(len(v.patches), func(j int) bool { return int64(v.patches[j].off)+int64(v.palette[v.patches[j].code].n) > file })
		for ; j < len(v.patches) && int64(v.patches[j].off) < file+take; j++ {
			p := v.patch(v.patches[j])
			a, z := p.Off, p.Off+int64(p.Len)
			if a < file {
				a = file
			}
			if z > file+take {
				z = file + take
			}
			copy(dst[a-file:z-file], p.Bytes[a-p.Off:z-p.Off])
		}
		n += int(take)
		off += take
	}
	if n < len(b) {
		return n, io.EOF
	}
	return n, nil
}
