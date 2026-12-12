from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
at=s.index('// bundleManifestRef')
v='''
// Preserve the stock sort's near-linear monotone and reverse paths.
// Sampling affects only the algorithm selected, never key order.
func ma1969Plan(d []bundleChunkDesc,mode int)([]bundleChunkDesc,error){
 if mode==0||len(d)<1<<14{return planBundleChunks(d)}
 const samples=32
 step:=(len(d)-1)/samples
 rises,falls:=0,0
 for i:=1;i<=samples;i++{
  cmp:=bytes.Compare(d[(i-1)*step].sha[:],d[i*step].sha[:])
  if cmp<0{rises++}else if cmp>0{falls++}
 }
 if min(rises,falls)<=2{return planBundleChunks(d)}
 return ma1962Plan(d,1)
}

'''
p.write_text(s[:at]+v+s[at:])
