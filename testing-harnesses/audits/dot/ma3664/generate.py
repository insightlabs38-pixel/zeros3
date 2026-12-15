from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def one(old,new):
 global s
 assert s.count(old)==1, old
 s=s.replace(old,new,1)
one('type pieceSeq struct {', 'var ma3664Mode int\n\ntype pieceSeq struct {')
i=s.index('func (q *pieceSeq) ReadAt(')
j=s.index('type authPinBody struct',i)
p=s[i:j]
old='''		i := sort.Search(len(q.offs), func(i int) bool { return q.offs[i] > off }) - 1'''
assert p.count(old)==1
p=p.replace(old,'''		i:=q.lastI
		if ma3664Mode&2==0 || i<0 || off<q.offs[i] || off-q.offs[i]>=q.pieces[i].Len {
			if ma3664Mode&2!=0 && i>=0 && i+1<len(q.offs) && off>=q.offs[i+1] && off-q.offs[i+1]<q.pieces[i+1].Len {
				i++
			} else {
				i=sort.Search(len(q.offs),func(i int)bool{return q.offs[i]>off})-1
			}
		}''')
s=s[:i]+p+s[j:]
one('''		pos, tpos int64
	}
	rawOps []xdOp''','''		pos, tpos int64
		literalData, literalEnd, literalNext int64
	}
	rawOps []xdOp''')
one('''	if r := &d.raw; r.ok && r.fi == fi && r.tpos <= off {
		pos, tpos = r.pos, r.tpos
	}
	ops := d.rawOps[:0]''','''	n:=0
	if r:=&d.raw; r.ok&&r.fi==fi&&r.tpos<=off {
		pos,tpos=r.pos,r.tpos
		if ma3664Mode&1!=0 && r.literalEnd!=0 {
			if off<r.literalEnd {
				n=int(min(int64(len(q)),r.literalEnd-off))
				if err:=d.blobFull(q[:n],r.literalData+off-r.tpos);err!=nil {return 0,err}
				off+=int64(n)
				if off<r.literalEnd {return n,nil}
			}
			pos,tpos=r.literalNext,r.literalEnd
			r.pos,r.tpos,r.literalEnd=pos,tpos,0
			if n==len(q){return n,nil}
		}
	}
	ops := d.rawOps[:0]''')
one('''	var hb [1 + 3*binary.MaxVarintLen64]byte
	n := 0
	for n < len(q) {''','''	var hb [1 + 3*binary.MaxVarintLen64]byte
	for n < len(q) {''')
one('''		if tpos <= off {
			d.raw.ok, d.raw.fi, d.raw.pos, d.raw.tpos = true, fi, pos, tpos // wholly before the read''','''		if tpos <= off {
			d.raw.literalEnd=0
			d.raw.ok, d.raw.fi, d.raw.pos, d.raw.tpos = true, fi, pos, tpos // wholly before the read''')
one('''		if tpos > off {
			d.raw.ok, d.raw.fi, d.raw.pos, d.raw.tpos = true, fi, opPos, opT // q ends inside this operation''','''		d.raw.literalEnd=0
		if tpos > off {
			if ma3664Mode&1!=0 && h[0]==0 {
				d.raw.literalData,d.raw.literalEnd,d.raw.literalNext=opPos+int64(hl),tpos,pos
			}
			d.raw.ok, d.raw.fi, d.raw.pos, d.raw.tpos = true, fi, opPos, opT // q ends inside this operation''')
b.write_text(s)
