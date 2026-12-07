#!/usr/bin/env python3
from pathlib import Path
import sys
a=Path(sys.argv[1]).read_text()
spot='// Port source: zeros3-z3/idxref/window.go\n// FNVRange hashes a range in bounded windows, identical to FNV64 over its bytes.'
body='''// repIXWindowCursor is private to CLR's serial item hash traversal. It
// never aliases or changes the shareable ReaderAt's immutable index.
type repIXWindowCursor struct {
	v *repIXWindowView
	next, fileEnd int64
	span, patch int
	valid bool
}

func (c *repIXWindowCursor) ReadAt(b []byte, off int64) (int, error) {
	if off < 0 {
		return 0, fmt.Errorf("negative payload offset")
	}
	if len(b) == 0 {
		return 0, nil
	}
	v := c.v
	if off >= v.size {
		return 0, io.EOF
	}
	carry := c.valid && c.next == off
	c.valid = false
	i, j, fileEnd := c.span, c.patch, c.fileEnd
	if !carry {
		i = sort.Search(len(v.spans), func(i int) bool { return v.spans[i].payload+v.spans[i].n > off })
	}
	n := 0
	for n < len(b) && off < v.size {
		s := v.spans[i]
		file := s.file + off - s.payload
		take := min(int64(len(b)-n), s.n-(off-s.payload))
		dst := b[n : n+int(take)]
		got, err := v.r.ReadAt(dst, file)
		if err != nil && err != io.EOF {
			return n + got, err
		}
		if got != len(dst) {
			return n + got, io.ErrUnexpectedEOF
		}
		// Non-adjacent file offsets (even at adjacent logical spans)
		// must reseek. On a contiguous offset, j is already the first
		// mask that might still intersect the next byte.
		if !carry || file != fileEnd {
			j = sort.Search(len(v.patches), func(j int) bool { return v.patches[j].Off+int64(v.patches[j].Len) > file })
		}
		fileEnd = file + take
		for j < len(v.patches) && v.patches[j].Off < fileEnd {
			p := &v.patches[j]
			a, z := max(p.Off, file), p.Off+int64(p.Len)
			end := min(z, fileEnd)
			copy(dst[a-file:end-file], p.Bytes[a-p.Off:end-p.Off])
			if z > fileEnd {
				break // the unconsumed tail is a mask for the next call
			}
			j++
		}
		n += int(take)
		off += take
		if off == s.payload+s.n {
			i++
		}
		carry = true
	}
	c.span, c.patch, c.next, c.fileEnd, c.valid = i, j, off, fileEnd, true
	if n < len(b) {
		return n, io.EOF
	}
	return n, nil
}

'''
assert a.count(spot)==1
b=a.replace(spot,body+spot,1)
p=b.index('func repCLEncodeAt(')
where='''	// item hashes: payload bytes plus the reference bytes of the slots inside
	if err := spool.Rewind(); err != nil {'''
pos=b.find(where,p);assert pos>=p
b=b[:pos]+b[pos:].replace(where,'''	// item hashes: payload bytes plus the reference bytes of the slots inside
	cursor := repIXWindowCursor{v: payload}
	if err := spool.Rewind(); err != nil {''',1)
needle='h, err := repIXFNVRange(payload, int64(a), int64(end), scratch)'
assert b.count(needle)==1
b=b.replace(needle,'h, err := repIXFNVRange(&cursor, int64(a), int64(end), scratch)')
Path(sys.argv[2]).write_text(b)
