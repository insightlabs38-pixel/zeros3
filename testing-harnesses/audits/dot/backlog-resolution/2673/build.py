from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='if r := p.res[i]; r != xdNoData {'
assert s.count(a)==1;s=s.replace(a,'if r := p.residualAt(i); r != xdNoData {')
a='// find is the operation that produces target offset off of the unit.'
assert s.count(a)==1
s=s.replace(a,'''// residualAt reads either the ordinary dense per-op offset, or a shorter
// immutable bitmap, word-prefix ranks and offsets stored in one slice.
func (p *xdProg) residualAt(i int) uint32 {
 if len(p.res)==len(p.rel){return p.res[i]}
 words:=(len(p.rel)+31)/32
 word:=p.res[i/32];mask:=uint32(1)<<uint(i%32)
 if word&mask==0{return xdNoData}
 j:=int(p.res[words+i/32])+bits.OnesCount32(word&(mask-1))
 return p.res[2*words+j]
}

// compactResidual is a cache-only copy; the decoded program passed to its
// caller and any in-flight waiters stays immutable. No extra struct fields.
func (p *xdProg) compactResidual() *xdProg {
 if p.res==nil||len(p.res)!=len(p.rel){return p}
 n:=0;for _,r:=range p.res{if r!=xdNoData{n++}}
 if n==0{return p}
 words:=(len(p.rel)+31)/32
 size:=2*words+n
 if size>=len(p.rel)||cap(p.res)-size<16{return p}
 q:=*p;q.res=make([]uint32,size);at:=2*words
 for i,r:=range p.res{if r!=xdNoData{q.res[i/32]|=uint32(1)<<uint(i%32);q.res[at]=r;at++}}
 for i:=1;i<words;i++{q.res[words+i]=q.res[words+i-1]+uint32(bits.OnesCount32(q.res[i-1]))}
 return &q
}

'''+a)
a='''n := p.size()
	if n > c.budget/8 || c.m[k] != nil {
		return
	}'''
assert s.count(a)==1
s=s.replace(a,'''if c.m[k]!=nil{return}
 p=p.compactResidual()
 n:=p.size()
 if n>c.budget/8{return}''')
p.write_text(s)
