from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) manifestBytes(')
b=s.index('\n}\n',a)+3
f=s[a:b]
needle='\tfor {\n\t\tb, err := rd.next()'
assert f.count(needle)==1
f=f.replace(needle,'''    var pr *primedReader
    var ar *authObjReader
    if ma3144Enabled.Load() {
        if p,ok:=rd.(*primedReader);ok {
            if r,ok:=p.rd.(*authObjReader);ok && r.whole {pr,ar=p,r}
        }
    }
    for {
        var to []byte
        if ar!=nil && !pr.have && ar.off==int64(len(out)) && len(out)<cap(out){
            n:=min(authReadPiece,cap(out)-len(out))
            to=out[len(out):len(out)+n:len(out)+n]
            ar.buf=to
        }
        b,err:=rd.next()''',1)
needle='\t\tout = append(out, b...)'
assert f.count(needle)==1
f=f.replace(needle,'''        if len(to)!=0 && len(to)==len(b) && &b[0]==&to[0] {
            out=out[:len(out)+len(b)]
            ma3144Direct.Add(int64(len(b)))
        }else{
            out=append(out,b...)
            ma3144Copies.Add(int64(len(b)))
        }''',1)
Path(sys.argv[2]).write_text(s[:a]+'''var ma3144Enabled atomic.Bool
var ma3144Direct,ma3144Copies atomic.Int64

'''+f+s[b:])
