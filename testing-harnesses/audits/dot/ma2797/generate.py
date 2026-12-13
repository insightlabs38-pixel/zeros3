from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func newPieceSeq(')
b=s.index('\n}\n',a)+3
original=s[a:b]
q=original.replace(
'''q := &pieceSeq{c: c, pieces: pieces, offs: make([]int64, len(pieces)), lastI: -1}''',
'''q := &pieceSeq{c: c, pieces: pieces, lastI: -1}
	// Short, irregular rosters keep the existing offsets and lookup.
	if ma2797Uniform && len(pieces)>=128 && pieces[0].Len>0 {
		stride:=pieces[0].Len
		last:=len(pieces)-1
		if tail:=pieces[last].Len;tail>0&&tail<=stride {
			i:=0
			for ;i<last&&pieces[i].Len==stride;i++{}
			if i==last {
				q.size=int64(last)*stride+tail
				return q
			}
			q.offs=make([]int64,len(pieces))
			for j:=0;j<i;j++ {q.offs[j]=int64(j)*stride}
			q.size=int64(i)*stride
			for j:=i;j<len(pieces);j++ {q.offs[j]=q.size;q.size+=pieces[j].Len}
			return q
		}
	}
	q.offs=make([]int64,len(pieces))''')
assert q!=original
q+="""

var ma2797Uniform=os.Getenv("MA2797_LAYOUT")=="uniform"

func (q *pieceSeq) pieceStart(i int) int64{
	if q.offs==nil {return int64(i)*q.pieces[0].Len}
	return q.offs[i]
}

func (q *pieceSeq) findPiece(off int64) int{
	if q.offs==nil {
		if off<0 ||len(q.pieces)==0{return -1}
		return int(min(int64(len(q.pieces)-1),off/q.pieces[0].Len))
	}
	return sort.Search(len(q.offs),func(i int)bool{return q.offs[i]>off})-1
}
"""
s=s[:a]+q+s[b:]
for key in ('func (q *pieceSeq) ReadAt(', 'func (c *authCtx) prefetchPieces('):
    a=s.index(key)
    b=s.index('\n}\n',a)+3
    q=s[a:b]
    o='sort.Search(len(q.offs), func(i int) bool { return q.offs[i] > off }) - 1'
    assert q.count(o)==1
    q=q.replace(o,'q.findPiece(off)').replace('q.offs[i]','q.pieceStart(i)')
    s=s[:a]+q+s[b:]
Path(dst).write_text(s)
