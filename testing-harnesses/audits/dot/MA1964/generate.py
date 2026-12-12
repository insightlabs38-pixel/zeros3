from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func ma1962Plan(')
b=s.index('// bundleManifestRef',a)
v=s[a:b].replace('ma1962Plan(','ma1964Plan(',1)
v=v.replace('mode==1&&len(descs)>=1<<14','mode==1&&len(descs)>=1<<14',1)
old='if mode==1&&len(descs)>=1<<14{'
assert v.count(old)==1
v=v.replace(old,'''if mode==1&&len(descs)>=1<<14&&slices.IsSortedFunc(descs,func(a,b bundleChunkDesc)int{return bytes.Compare(a.sha[:],b.sha[:])}){
  // The input is already in wire order; retain exact below deduplication.
 }else if mode==1&&len(descs)>=1<<14{''',1)
p.write_text(s[:b]+v+s[b:])
