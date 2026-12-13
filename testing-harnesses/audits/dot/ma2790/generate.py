from pathlib import Path
import sys
owner,dest,mode=sys.argv[1:]
s=Path(owner).read_text()
assert mode in ("cursor","uniform")
p=s.index("func (q *pieceSeq) ReadAt(")
q=s.index("\n}\n",p)+3
m=s[p:q]
head='''	n := 0
	for n < len(p) && off < q.size {
		i := sort.Search(len(q.offs), func(i int) bool { return q.offs[i] > off }) - 1
		lo := off - q.offs[i]'''
ahead='''	n := 0
	if len(p) == 0 {
		return 0, nil
	}
	if off >= q.size {
		return 0, io.EOF
	}
	i := q.findPiece(off)
	for n < len(p) && off < q.size {
		for i+1 < len(q.pieces) && q.pieceStart(i+1) <= off {
			i++
		}
		lo := off - q.pieceStart(i)'''
assert m.count(head)==1
m=m.replace(head,ahead)
s=s[:p]+m+s[q:]
p=s.index("func newPieceSeq(")
q=s.index("\n}\n",p)+3
stock=s[p:q]
helpers="""

func (q *pieceSeq) pieceStart(i int) int64 {
	return q.offs[i]
}

func (q *pieceSeq) findPiece(off int64) int {
	return sort.Search(len(q.offs), func(i int) bool { return q.offs[i] > off }) - 1
}
"""
if mode=="uniform":
    a='''q := &pieceSeq{c: c, pieces: pieces, offs: make([]int64, len(pieces)), lastI: -1}'''
    b='''q := &pieceSeq{c: c, pieces: pieces, lastI: -1}
	if len(pieces) > 0 && pieces[0].Len > 0 {
		stride := pieces[0].Len
		last := len(pieces) - 1
		if pieces[last].Len > 0 && pieces[last].Len <= stride {
			i := 0
			for ; i < last && pieces[i].Len == stride; i++ {
			}
			if i == last {
				q.size = int64(last)*stride + pieces[last].Len
				return q
			}
		}
	}
	q.offs = make([]int64, len(pieces))'''
    assert stock.count(a)==1
    stock=stock.replace(a,b)
    a='''	return q.offs[i]'''
    b='''	if q.offs == nil {
		return int64(i) * q.pieces[0].Len
	}
	return q.offs[i]'''
    assert helpers.count(a)==1
    helpers=helpers.replace(a,b)
    a='''	return sort.Search(len(q.offs), func(i int) bool { return q.offs[i] > off }) - 1'''
    b='''	if q.offs == nil {
		if off < 0 || len(q.pieces) == 0 {
			return -1
		}
		return int(min(int64(len(q.pieces)-1), off / q.pieces[0].Len))
	}
	return sort.Search(len(q.offs), func(i int) bool { return q.offs[i] > off }) - 1'''
    helpers=helpers.replace(a,b)
s=s[:p]+stock+helpers+s[q:]
p=s.index("func (c *authCtx) prefetchPieces(")
q=s.index("\n}\n",p)+3
pf=s[p:q]
pf=pf.replace('sort.Search(len(q.offs), func(i int) bool { return q.offs[i] > off }) - 1','q.findPiece(off)')
pf=pf.replace('q.offs[i]','q.pieceStart(i)')
s=s[:p]+pf+s[q:]
Path(dest).write_text(s)
