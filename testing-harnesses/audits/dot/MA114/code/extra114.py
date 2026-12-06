from pathlib import Path
import sys
src,out=map(Path,sys.argv[1:])
s=src.read_text()
def capture(start,end):
    a=s.index(start)
    return s[a:s.index(end,a)]
def sub(src,a,b):
    assert src.count(a)==1,(a,src.count(a))
    return src.replace(a,b)
co=capture('func repCLcompactFindBodiesAt(', '// Port source: zeros3-z3/clrz3/helpers_at.go\nfunc repCLcompactBlobSlotsAt')
co=sub(co,'func repCLcompactFindBodiesAt(', 'func collect114Advanced(')
co=sub(co,'\tcached := make(map[int64]int)','''	// On the monotone lane every earlier mapped positive offset is retained in
	// Body.Off, including parsed-but-opaque bodies. Unmapped rows keep zero.
	var cached map[int64]int
	if f.Size != d.size || f.Size != int64(int(f.Size)) {
		cached = make(map[int64]int)
	}
	for _, sec := range f.Secs {
		if sec.RawSize != 0 && sec.RawOff == 0 && cached == nil {
			cached = make(map[int64]int)
		}
	}
	var lastOff int64
	last := -1''')
co=sub(co,'''			if j, found := cached[int64(off)]; found {
				bi.Body = out[j].Body
				ok = !out[j].Opaque''','''			o := int64(off)
			if cached == nil && last >= 0 && o < lastOff {
				cached = make(map[int64]int, len(out))
				for i := range out {
					if p := out[i].Body.Off; p > 0 {
						if _, seen := cached[p]; !seen {
							cached[p] = i
						}
					}
				}
			}
			j := -1
			if cached == nil {
				if o == lastOff {
					j = last
				}
			} else if ix, found := cached[o]; found {
				j = ix
			}
			if j >= 0 {
				bi.Body = out[j].Body
				ok = !out[j].Opaque''')
co=sub(co,'''				cached[int64(off)] = len(out)''','''				if cached != nil {
					cached[o] = len(out)
				}
				lastOff, last = o, len(out)''')
mk=capture('func repCLderiveMarksAt(', '// Port source: zeros3-z3/clrz3/helpers_at.go\n// ValidateBodies')
mk=sub(mk,'func repCLderiveMarksAt(c *repCLCtx) []byte {','func marks114Advanced(c *repCLCtx, mode int) []byte {')
mk=sub(mk,'\tconflict := make([]bool, len(h.Blobs))','''	var conflict []bool
	if mode&2 == 0 {
		conflict = make([]bool, len(h.Blobs))
	}
	var small [24]repCLSigSlot
	buf := small[:0]''')
mk=sub(mk,'''				if marks[i] != repCLBlobOpaque && marks[i] != k {
					conflict[i] = true
				}
				marks[i] = k''','''				if conflict != nil {
					if marks[i] != repCLBlobOpaque && marks[i] != k {
						conflict[i] = true
					}
					marks[i] = k
				} else {
					old := marks[i] & 0x7f
					flag := marks[i] & 0x80
					if old != repCLBlobOpaque && old != k {
						flag = 0x80
					}
					marks[i] = k | flag
				}''')
mk=sub(mk,'''		sl, ok := repCLParseSig(marks[i], h.Blob[e.DataOff:e.DataOff+e.Len], true)''','''		k := marks[i] & 0x7f
		bad := marks[i] & 0x80 != 0 || conflict != nil && conflict[i]
		var sl []repCLSigSlot
		var ok bool
		if mode&1 != 0 {
			sl, _, ok = markSig114(k, h.Blob[e.DataOff:e.DataOff+e.Len], true, false, buf)
		} else {
			sl, ok = repCLParseSig(k, h.Blob[e.DataOff:e.DataOff+e.Len], true)
		}''')
mk=sub(mk,'''		if !ok || conflict[i] {''','''		if !ok || bad {''')
sg=capture('func repCLparseSigMode(', '// Port source: zeros3-z3/clrz3/sig.go\n// SniffKind')
sg=sub(sg,'func repCLparseSigMode(kind byte, b []byte, strict, countOnly bool)', 'func markSig114(kind byte, b []byte, strict, countOnly bool, buf []repCLSigSlot)')
sg=sub(sg,'countOnly: countOnly}', 'countOnly: countOnly, slots: buf}')
out.write_text('package main\n\n'+co+'\n'+mk+'\n'+sg)
