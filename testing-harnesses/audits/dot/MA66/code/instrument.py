"""Add a test-only observer around the native posting build, never around I/O/proof."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a="g.rs = newRSIndex(pol.Region, feats, lvls)"
assert s.count(a)==1
s=s.replace(a,"g.rs = ma66NewRSIndex(pol.Region, feats, lvls)",1)
a="func newRSIndex(p rsParams, feats [][]rsFeat, lvl []uint8) *rsIndex {"
assert s.count(a)==1
s=s.replace(a,'''var ma66IndexHook func(before bool,x *rsIndex)
func ma66NewRSIndex(p rsParams, feats [][]rsFeat, lvl []uint8)*rsIndex{
 if ma66IndexHook!=nil{ma66IndexHook(true,nil)}
 x:=newRSIndex(p,feats,lvl)
 if ma66IndexHook!=nil{ma66IndexHook(false,x)}
 return x
}
'''+a,1)
p.write_text(s)
