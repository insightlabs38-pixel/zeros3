from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (q *pieceSeq) ReadAt(');b=s.index('type authPinBody struct',a)
r=s[a:b]
i=r.index('\t\t\tvar data []byte')
j=r.index('\n\t\t}',i)
stock=r[i:j]
assert 'q.c.readPieceSpan' in stock and 'q.lastI, q.last, q.lastAt' in stock
fetch='\n'.join(l[2:] for l in stock.splitlines()).replace('return n, err','return err')
r=r[:i]+'''			if err := q.fetchPiece(i, lo, hi); err != nil {
				return n, err
			}'''+r[j:]
helper='''// fetchPiece fills the same verified last-piece/span cache for copying
// and immediate read-only views.
func (q *pieceSeq) fetchPiece(i int,lo,hi int64) error {
'''+fetch+'''
 return nil
}

'''
s=s[:a]+helper+r+s[b:]
a=s.index('// authRepBody materializes')
f='''// dictionaryView borrows a verified contiguous cache span for the immediate
// read-only inflater. It does not retain a new slice in any cache. Spanning
// pieces and non-pin bases remain on their normal copying paths.
func (b *authPinBody) dictionaryView(off,n int64) ([]byte,bool,error){
 // Keep the exact read-before-fetch trace order for pricing and proof.
 if b.c.trace != nil {return nil,false,nil}
 if b.q==nil{b.q=newPieceSeq(b.c,b.rec.Pieces)}
 q:=b.q
 if off<0||off>=q.size||n<=0||n>q.size-off{return nil,false,nil}
 i:=sort.Search(len(q.offs),func(i int)bool{return q.offs[i]>off})-1
 lo:=off-q.offs[i];hi:=lo+n
 if hi>q.pieces[i].Len{return nil,false,nil}
 if i!=q.lastI||lo<q.lastAt||hi>q.lastAt+int64(len(q.last)){
  if err:=q.fetchPiece(i,lo,hi);err!=nil{
   return nil,true,err
  }
 }
 first,last:=lo-q.lastAt,hi-q.lastAt
 if first<0||last>int64(len(q.last)){return nil,false,nil}
 return q.last[first:last:last],true,nil
}

'''
s=s[:a]+f+s[a:]
a=s.index('func (d *authDeltaBody) dict(');b=s.index('func (d *authDeltaBody) ReadAt(',a)
r=s[a:b]
q='''func (d *authDeltaBody) dict(segs []xdDictSeg) ([]byte, error) {
'''
assert r.count(q)==1
r=r.replace(q,q+'''	if len(segs)==1{
      s:=segs[0]
      if p,ok:=d.bases[s.base].(*authPinBody);ok{
       if view,handled,err:=p.dictionaryView(s.off,s.n);handled{
        if err!=nil{
         if err==io.EOF {err=errDelta}
         return nil,err
        }
        d.dictionaryDone(int64(len(view)))
        return view,nil
       }
      }
    }
''')
i=r.index('\td.c.st.dicts.Add(1)')
r=r[:i]+'''	d.dictionaryDone(int64(len(out)))
	return out,nil
}

func (d *authDeltaBody) dictionaryDone(n int64){
 d.c.st.dicts.Add(1)
 d.c.st.dictBytes.Add(n)
 if d.c.trace != nil {
  d.c.trace('d',d.rec.SHA,0,n)
 }
}

'''
p.write_text(s[:a]+r+s[b:])
