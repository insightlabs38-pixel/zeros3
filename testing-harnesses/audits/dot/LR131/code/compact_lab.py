"""In-memory alternative only. No persisted bytes or integrity checks are changed."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type locRun struct {');b=s.index('// locRunStats',a)
f=s[a:b].replace('fps      []uint16','compact *lr131Bounds\n\tfps      []uint16').replace('int64(len(r.tbl))*4','(int64(len(r.tbl))*4 + r.compact.bytes())')
assert f!=s[a:b];s=s[:a]+f+s[b:]
a=s.index('func openLocRun(');b=s.index('// readRow',a)
f=s[a:b].replace('return r, nil','''if os.Getenv("LR131_COMPACT")=="1" {
		if compact:=lr131Make(r.tbl);compact!=nil {
			r.compact,r.tbl=compact,nil
		}
	}
	return r, nil''',1).replace('lo, end := r.tbl[b], r.tbl[b+1]','lo,end:=r.lr131Pair(b)')
s=s[:a]+f+s[b:]
s=s.replace('if i >= uint32(r.count) || r.fps[i] != fp || i < r.tbl[b] || i >= r.tbl[b+1] {','lo,hi:=r.lr131Pair(b)\n\tif i >= uint32(r.count) || r.fps[i] != fp || i < lo || i >= hi {',1)
s=s.replace('// span is the rows',r"""
// Only this fixture uses compact local table bounds. Bit 31 tags a
// direct wide-group index; a larger supported stock run stays stock.
type lr131Group struct {
	ref uint32
	delta [17]uint8
}
type lr131Bounds struct {
	g []lr131Group
	extra [][17]uint32
}
func lr131Make(a []uint32) *lr131Bounds {
	n:=len(a)-1
	if n<16 || n%16!=0 || a[n]>=1<<31 {return nil}
	x:=&lr131Bounds{g:make([]lr131Group,n/16)}
	for i:=range x.g {
		b:=i*16; q:=a[b:b+17]; g:=&x.g[i]
		if q[16]-q[0]>255 {
			g.ref=1<<31|uint32(len(x.extra))
			x.extra=append(x.extra,[17]uint32(q))
			continue
		}
		g.ref=q[0]
		for j,v:=range q{g.delta[j]=uint8(v-q[0])}
	}
	if x.bytes()>=int64(len(a))*4 {return nil}
	return x
}
func (x *lr131Bounds) bytes() int64 {
	if x==nil {return 0}
	return int64(cap(x.g))*24+int64(cap(x.extra))*68
}
func (r *locRun) lr131Pair(b uint32)(uint32,uint32) {
	if r.compact==nil{return r.tbl[b],r.tbl[b+1]}
	g:=&r.compact.g[b>>4]; i:=b&15
	if g.ref&1<<31!=0 {
		q:=&r.compact.extra[g.ref&0x7fffffff]
		return q[i],q[i+1]
	}
	return g.ref+uint32(g.delta[i]),g.ref+uint32(g.delta[i+1])
}

// span is the rows""",1).replace('if g.ref&1<<31!=0','if g.ref&(1<<31)!=0')
p.write_text(s)
