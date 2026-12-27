import pathlib,hashlib,difflib
p=pathlib.Path(__file__).parent; base=pathlib.Path('/tmp/zs-base235/zeros3.go'); raw=base.read_bytes(); assert hashlib.sha256(raw).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'; s=raw.decode(); initial=s
def replace(a,b):
 global s
 assert s.count(a)==1,(a[:120],s.count(a));s=s.replace(a,b,1)
replace('pqSeek // looking for a header from next on\n)', 'pqSeek // looking for a header from next on\n\tpqCFrame // following physical chunks in a contiguous Blosc2 frame\n)')
replace('\tcol, rows int64   // values in the pages', '\tcol, rows int64   // values in the pages') if False else None
replace('\tcol, rows int64   ', '\tcol, rows int64   ') if False else None
# Source spacing is stable, select the line via exact substring.
line=next(l for l in s.splitlines(True) if 'ascending; those a chunk went past are dropped' in l)
replace(line,line+'\tcfEnd, cfLast int64 // physical data end and latest bounded cut hint\n')
replace('w.state == pqOn && w.next >= w.pos+int64(len(p))','(w.state == pqOn || w.state == pqCFrame) && w.next >= w.pos+int64(len(p))')
anchor='\t\t\tif len(hdr) < 4 || string(hdr[:4]) != "PAR1" {'
replace(anchor,'''\t\t\t// CFrame cuts are physical hints only, not a claim about the
			// logical index, codec or complete validity of the producer file.
			if len(hdr) >= 4 && string(hdr[:4]) == "\\x9e\\xa8b2" {
				if len(hdr) < 47 && !eof { wait(); return }
				h, end, ok := cframePhysicalStart(hdr)
				if !ok { w.state = pqDone; return }
				w.state, w.next, w.cfEnd = pqCFrame, h, end
				continue
			}
'''+anchor)
anchor='\t\tcase pqSeek:\n\t\t\ti := pqHeaderLike(hdr)'
replace(anchor,'''\t\tcase pqCFrame:
			if len(hdr) < 32 && !eof { wait(); return }
			n, ok := cframePhysicalChunk(hdr, w.cfEnd-w.next)
			if !ok { w.state = pqDone; return }
			// Separate the small frame header from the first ordinary
			// component. Further hints are spaced; the ordinary budget in
			// limit also bounds admitted cuts by the bytes already seen.
			if w.cfLast == 0 {
				w.places = append(w.places, pqCut{w.next, 1})
				w.cfLast = w.next
			} else if w.next-w.cfLast >= cdcFormatMinSegment {
				w.places = append(w.places, pqCut{w.next, cdcFormatMinSegment})
				w.cfLast = w.next
			}
			w.next += n
			if w.next == w.cfEnd {
				if w.next-w.cfLast >= cdcFormatMinSegment { w.places = append(w.places, pqCut{w.next, cdcFormatMinSegment}) }
				w.state = pqDone
				return
			}
			continue
'''+anchor)
anchor='// pqHeaderLike returns the first offset'
replace(anchor,'''// cframePhysicalStart recognizes the producer's regular contiguous frame
// header only. The declared size is a routing bound, never authority over
// the actual input length. Small files remain ordinary CDC.
func cframePhysicalStart(h []byte) (int64, int64, bool) {
	if len(h) < 47 || h[0] != 0x9e || h[1] != 0xa8 || string(h[2:10]) != "b2frame\\x00" || h[10] != 0xd2 || h[15] != 0xcf || h[24] != 0xa4 || h[25] != 0x12 || h[26] != 0 || h[29] != 0xd3 || h[38] != 0xd3 { return 0, 0, false }
	start := uint64(binary.BigEndian.Uint32(h[11:15]))
	total, data := binary.BigEndian.Uint64(h[16:24]), binary.BigEndian.Uint64(h[39:47])
	if start < 87 || total > math.MaxInt64 || start > total || data < cdcMinChunkSize || data > total-start || total-start-data < 55 { return 0, 0, false }
	return int64(start), int64(start+data), true
}

func cframePhysicalChunk(h []byte, remaining int64) (int64, bool) {
	if len(h) < 32 || h[0] != 5 || h[2]&5 != 5 || h[31]&8 != 0 || binary.LittleEndian.Uint32(h[4:8]) == 0 { return 0, false }
	n := int64(binary.LittleEndian.Uint32(h[12:16]))
	return n, n >= 32 && n <= remaining
}

'''+anchor)
(p/'native.patch').write_text(''.join(difflib.unified_diff(initial.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
