from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('func unmarshalCAR(');hi=s.index('// block returns a ref',lo)
p=s[lo:hi]
x='\tvar tbl []tableEntry'
assert p.count(x)==1
p=p.replace(x,x+'''
 if ma3826Mode&1!=0 && n>=16 && n<=uint64(len(b)-p)/33 {
    tbl=make([]tableEntry,0,min(n,4096))
 }''')
x='''	if n > carMaxBlocks {
		return nil, fmt.Errorf("%w: %d CAR blocks", errRepLimit, n)
	}'''
assert p.count(x)==1
p=p.replace(x,x+'''
 if ma3826Mode&1!=0 && n>=16 && n<=uint64(len(b)-p)/2 {
    rep.refs=make([]carRef,0,min(n,4096))
 }''')
x='''	buf := append([]byte(nil), head...)
	for i := range c.Rep.Members {'''
assert p.count(x)==1
p=p.replace(x,'''    var buf []byte
    if ma3826Mode&2!=0 {
       const bound=512<<10
       total:=len(head)+len(tail)
       for _,m:=range c.Rep.Members{
          if m.Size<0||m.Size>int64(bound-total){total=0;break}
          total+=int(m.Size)
       }
       if total>=4096&&total<=bound{buf=make([]byte,0,total)}
    }
    buf=append(buf,head...)
	for i := range c.Rep.Members {''')
b.write_text(s[:lo]+p+s[hi:])
