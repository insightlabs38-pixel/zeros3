from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('// planBundleChunks sorts')
b=s.index('// bundleManifestRef',a)
v=s[a:b]
old='slices.SortFunc(descs, func(a, b bundleChunkDesc) int { return bytes.Compare(a.sha[:], b.sha[:]) })'
assert v.count(old)==1
v=v.replace(old,'sortBundleChunkDigests(descs)',1)
helper='''
func compareBundleChunkDigests(a,b bundleChunkDesc)int{return bytes.Compare(a.sha[:],b.sha[:])}

// Sampling chooses only the sorting implementation; it never
// supplies an ordering result or discards any key.
func likelyOrderedBundleChunkDigests(descs []bundleChunkDesc)bool{
 const samples=32
 if len(descs)<=samples{return true}
 step:=(len(descs)-1)/samples
 rises,falls:=0,0
 for i:=1;i<=samples;i++{
  order:=compareBundleChunkDigests(descs[(i-1)*step],descs[i*step])
  if order<0{rises++}else if order>0{falls++}
 }
 return min(rises,falls)<=2
}

func sortBundleChunkDigests(descs []bundleChunkDesc){
 if len(descs)<1<<14||likelyOrderedBundleChunkDigests(descs){
  slices.SortFunc(descs,compareBundleChunkDigests)
  return
 }
 var counts,next,end [256]int
 largest:=0
 for _,d:=range descs{
  k:=d.sha[0]
  counts[k]++
  largest=max(largest,counts[k])
 }
 if largest>len(descs)*7/8{
  slices.SortFunc(descs,compareBundleChunkDigests)
  return
 }
 at:=0
 for i,c:=range counts{next[i]=at;at+=c;end[i]=at}
 // Stripe by the first byte in place. Every swap advances
 // the destination cursor for the record that was just placed.
 for i:=range next{
  for next[i]<end[i]{
   here:=next[i];stripe:=int(descs[here].sha[0])
   if stripe==i{next[i]++;continue}
   other:=next[stripe]
   descs[here],descs[other]=descs[other],descs[here]
   next[stripe]++
  }
 }
 at=0
 for _,to:=range end{
  slices.SortFunc(descs[at:to],compareBundleChunkDigests)
  at=to
 }
}

'''
p.write_text(s[:a]+helper+v+s[b:])
