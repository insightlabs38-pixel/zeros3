from pathlib import Path
import hashlib
p=Path(__file__).parent;base=Path('/workspace/scratch/59970b1bf780/zs-2546-src/zeros3.go')
assert hashlib.sha256(base.read_bytes()).hexdigest()=='1bdacbdbdb847df08b2acbea9473dc8a9b29e1bd93f903b65f33aad368245698'
s=base.read_text()
anchor='''names, read := treeRefs(ext, in.size, off, n, cmp.Or(x.least, cdcMinChunkSize))
	if err := x.mapped(h, at, n, names, off); err != nil {'''
assert s.count(anchor)==1
s=s.replace(anchor,'''least:=cmp.Or(x.least,cdcMinChunkSize)
 // An entire object already cut on a recognized CFrame's physical geometry
 // can keep its exact whole source pieces. Do not change generic, partial,
 // tree/volume, or caller-selected least policies. An optional hint read
 // failure leaves the ordinary proven compose path in charge.
 if x.least==0 && in.man!=nil && at==0 && off==0 && n==in.size &&
  slices.ContainsFunc(ext,func(e ftExt)bool{return e.end!=in.size&&e.flags!=ftInline&&e.flags!=ftWoven&&e.off==0&&e.n==e.clen&&e.n<cdcMinChunkSize}) && n>=47 {
  var h [47]byte
  r:=in.open(0,int64(len(h)));_,e:=io.ReadFull(r,h[:]);closeErr:=r.Close()
  if _,_,ok:=cframePhysicalStart(h[:]);ok&&e==nil&&closeErr==nil&&binary.BigEndian.Uint64(h[16:24])==uint64(n){least=1}
 }
 names,read:=treeRefs(ext,in.size,off,n,least)
 if err:=x.mapped(h,at,n,names,off);err!=nil{''')
(p/'candidate.go.part').write_text(s)
