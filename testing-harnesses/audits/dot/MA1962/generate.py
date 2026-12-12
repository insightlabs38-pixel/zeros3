from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func planBundleChunks(')
b=s.index('// bundleManifestRef',a)
v=s[a:b].replace('planBundleChunks(descs []bundleChunkDesc)','ma1962Plan(descs []bundleChunkDesc,mode int)',1)
old='slices.SortFunc(descs, func(a, b bundleChunkDesc) int { return bytes.Compare(a.sha[:], b.sha[:]) })'
assert v.count(old)==1
v=v.replace(old,'''sortRange:=func(d []bundleChunkDesc){slices.SortFunc(d,func(a,b bundleChunkDesc)int{return bytes.Compare(a.sha[:],b.sha[:])})}
 if mode==1&&len(descs)>=1<<14{
  var count,next,end [256]int
  largest:=0
  for _,d:=range descs{k:=d.sha[0];count[k]++;largest=max(largest,count[k])}
  if largest<=len(descs)*7/8{
   p:=0
   for i,c:=range count{next[i]=p;p+=c;end[i]=p}
   for i:=range next{
    for next[i]<end[i]{
     at:=next[i];target:=int(descs[at].sha[0])
     if target==i{next[i]++;continue}
     n:=next[target]
     descs[at],descs[n]=descs[n],descs[at]
     next[target]++
    }
   }
   p=0
   for _,e:=range end{sortRange(descs[p:e]);p=e}
  }else{sortRange(descs)}
 }else if mode==2&&len(descs)>=1<<14{
  const sample=2048
  init:=make(map[[32]byte]uint32,sample)
  for _,d:=range descs[:sample]{init[d.sha]=d.length}
  if len(init)<=sample/2{
   clear(init)
   distinct:=descs[:0]
   for _,d:=range descs{
    if n,found:=init[d.sha];found{
     if n!=d.length{return nil,bundleErr("chunk %x recorded with contradictory lengths %d and %d",d.sha,n,d.length)}
     continue
    }
    init[d.sha]=d.length;distinct=append(distinct,d)
   }
   descs=distinct
  }
  sortRange(descs)
 }else{sortRange(descs)}''',1)
p.write_text(s[:b]+v+s[b:])
