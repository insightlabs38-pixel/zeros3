from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a="func (o *nsOverlay[V]) seal() {\n\tif o.m == nil {\n\t\treturn\n\t}\n"
assert s.count(a)==1
method="""var ma719AlternateSeal bool
func (o *nsOverlay[V]) ma719SealKeys() {
 keys:=make([]string,0,len(o.m))
 for k:=range o.m {keys=append(keys,k)}
 slices.Sort(keys)
 const fill=nsBlockMax*3/4
 o.blocks=nil
 for len(keys)>0{
  n:=min(fill,len(keys))
  b:=make([]nsKV[V],n)
  for i,k:=range keys[:n]{b[i]=nsKV[V]{k,o.m[k]}}
  o.blocks=append(o.blocks,b)
  keys=keys[n:]
 }
 o.n,o.m=len(o.m),nil
 o.lgen,o.bgen=o.epoch,make([]uint64,len(o.blocks))
 for i:=range o.bgen {o.bgen[i]=o.epoch}
}
"""
s=s.replace(a,method+a+"if ma719AlternateSeal {o.ma719SealKeys();return}\n")
Path(sys.argv[2]).write_text(s)
