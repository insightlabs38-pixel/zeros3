from pathlib import Path
import sys
src, out, requested = sys.argv[1:]
mode = "sample8" if requested == "sample8fast" else requested
s = Path(src).read_text()
def only(old, new, hay=None):
    global s
    hay=s if hay is None else hay
    assert hay.count(old)==1,old
    s=hay.replace(old,new)
first=s.index('func (c *authCtx) prefetchPieces(')
end=s.index('\nfunc (c *authCtx) record(',first)
segment=s[first:end]
segment=segment.replace('if !c.prefetch || n <= 0 {', 'if !c.prefetch || n <= 0 || off < 0 || off >= q.size {')
a=segment.index('\tfor i := sort.Search')
b=segment.index('\n\t\tc.pmu.Lock()',a)
segment=segment[:a]+'''	i, at := q.locate(off)
	for ; i < len(q.pieces) && at < off+n && budget < authPrefetchBytes; i++ {
		p := q.pieces[i]
		lo := max(0, off-at)
		hi := min(p.Len, off+n-at)
		at += p.Len'''+segment[b:]
s=s[:first]+segment+s[end:]
first=s.index('type pieceSeq struct {')
end=s.index('\ntype authPinBody struct {',first)
seg=s[first:end]
seg=seg.replace('lastAt int64 // piece offset of last[0]', 'lastAt int64 // piece offset of last[0]\n\tlastStart int64 // object offset of the last piece')
a=seg.index('func newPieceSeq')
b=seg.index('func (q *pieceSeq) ReadAt',a)
ctor={
'sample8':'''const authPieceStride = 8

func newPieceSeq(c *authCtx, pieces []authPiece) *pieceSeq {
	q := &pieceSeq{c: c, pieces: pieces, lastI: -1}
	if len(pieces) > authPieceStride {
		// Offset zero is implicit. Only cache offsets of subsequent blocks.
		q.offs = make([]int64, (len(pieces)-1)/authPieceStride)
	}
	for i := range pieces {
		if i != 0 && i % authPieceStride == 0 {
			q.offs[i/authPieceStride-1] = q.size
		}
		q.size += pieces[i].Len
	}
	return q
}

// locate finds the piece containing a checked offset in [0, q.size).
func (q *pieceSeq) locate(off int64) (i int, start int64) {
	block := sort.Search(len(q.offs), func(j int) bool { return q.offs[j] > off })
	i = block * authPieceStride
	if block != 0 {
		start = q.offs[block-1]
	}
	for {
		next := start + q.pieces[i].Len
		if next > off {
			return
		}
		i, start = i+1, next
	}
}

''',
'relative':'''const authPieceStride = 32

func newPieceSeq(c *authCtx, pieces []authPiece) *pieceSeq {
	q := &pieceSeq{c: c, pieces: pieces, lastI: -1}
	if len(pieces) > authPieceStride {
		q.offs = make([]int64, (len(pieces)-1)/authPieceStride)
		q.rel = make([]uint32, len(pieces))
	}
	var start int64
	for i := range pieces {
		if i != 0 && i % authPieceStride == 0 {
			start = q.size
			q.offs[i/authPieceStride-1] = start
		}
		if q.rel != nil {
			if relative := q.size-start; relative <= int64(^uint32(0)) {
				q.rel[i] = uint32(relative)
			} else {
				// The checkpoints and original lengths are still exact.
				q.rel = nil
			}
		}
		q.size += pieces[i].Len
	}
	return q
}

// locate finds the piece containing a checked offset in [0, q.size).
func (q *pieceSeq) locate(off int64) (i int, start int64) {
	block := sort.Search(len(q.offs), func(j int) bool { return q.offs[j] > off })
	i = block * authPieceStride
	if block != 0 {
		start = q.offs[block-1]
	}
	if q.rel != nil {
		view := q.rel[i:min(i+authPieceStride,len(q.rel))]
		k := sort.Search(len(view), func(j int) bool { return int64(view[j]) > off-start })-1
		return i+k, start+int64(view[k])
	}
	for {
		next := start + q.pieces[i].Len
		if next > off {
			return
		}
		i, start = i+1, next
	}
}

'''
}[mode]
if requested == "sample8fast":
    ca=ctor.index("\tfor i := range pieces")
    cb=ctor.index("\treturn q",ca)
    ctor=ctor[:ca]+"""	for i := range q.offs {
		block := pieces[:authPieceStride]
		q.size += block[0].Len + block[1].Len + block[2].Len + block[3].Len +
			block[4].Len + block[5].Len + block[6].Len + block[7].Len
		q.offs[i] = q.size
		pieces = pieces[authPieceStride:]
	}
	for i := range pieces {
		q.size += pieces[i].Len
	}
"""+ctor[cb:]
if mode=='relative':
    seg=seg.replace('offs   []int64','offs   []int64\n\trel []uint32')
seg=seg.replace(seg[a:b] if mode=='sample8' else seg[seg.index('func newPieceSeq'):seg.index('func (q *pieceSeq) ReadAt')],ctor)
a=seg.index('\tn, i := 0, -1')
b=seg.index('\n\t\thi :=',a)
seg=seg[:a]+'''	n, i := 0, -1
	var start int64
	if len(p) != 0 && off >= 0 && off < q.size {
		last := q.lastI
		if last >= 0 && q.lastStart <= off && off < q.lastStart+q.pieces[last].Len {
			i, start = last, q.lastStart
		} else {
			i, start = q.locate(off)
		}
	}
	for i >= 0 && n < len(p) && off < q.size {
		lo := off - start'''+seg[b:]
seg=seg.replace('q.lastI, q.last, q.lastAt = i, data, at','q.lastI, q.last, q.lastAt, q.lastStart = i, data, at, start')
seg=seg.replace('if i+1 < len(q.offs) && off >= q.offs[i+1] {\n\t\t\ti++','if next := start+q.pieces[i].Len; off >= next {\n\t\t\ti++\n\t\t\tstart = next')
assert seg.count('q.offs[') == 3
s=s[:first]+seg+s[end:]
Path(out).write_text(s)
