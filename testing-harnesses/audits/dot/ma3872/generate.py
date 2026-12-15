from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:]);s=a.read_text()
lx='func (f *reconFamily) layoutAs(mode int, cluster int64) [][32]byte {'
cx='func (f *reconFamily) crossCluster() (n, d int) {'
assert s.count(lx)==s.count(cx)==1
s=s.replace(lx,c.read_text()+lx+'\n if ma3872Mode&1!=0 {if out,ok:=f.ma3872Layout(mode,cluster);ok{return out}}')
s=s.replace(cx,cx+'\n if ma3872Mode&2!=0 {return f.ma3872Cross()}')
b.write_text(s)
