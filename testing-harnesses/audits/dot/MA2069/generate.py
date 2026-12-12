from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (d *authDeltaBody) dict(');b=s.index('func (d *authDeltaBody) ReadAt(',a)
r=s[a:b]
q='\td.c.st.dicts.Add(1)'
assert r.count(q)==1
r=r.replace(q,'''	ma2069Stats[0].Add(1)
    if len(segs)==1{
        ma2069Stats[1].Add(1)
        s:=segs[0]
        if b,ok:=d.bases[s.base].(*authPinBody);ok && b.q!=nil{
           ma2069Stats[2].Add(1)
           q:=b.q
           i:=sort.Search(len(q.offs),func(i int)bool{return q.offs[i]>s.off})-1
           if i>=0 && s.off-q.offs[i]+s.n<=q.pieces[i].Len && q.lastI==i{
              lo:=s.off-q.offs[i]-q.lastAt
              if lo>=0&&lo+s.n<=int64(len(q.last)){
                 ma2069Stats[3].Add(1)
                 ma2069Stats[4].Add(s.n)
                 if !bytes.Equal(out,q.last[lo:lo+s.n]){ma2069Stats[5].Add(1)}
              }
           }
        }
    }
'''+q)
p.write_text(s[:a]+'var ma2069Stats [6]atomic.Int64\n\n'+r+s[b:])
