from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('// rsPost is one posting',s.index('func (p rsParams) sketchFeaturesAt('))
impl='''
// Keep the same byte windows and sampling cap. Test ring removal
// alone, and ring removal plus one fused streaming traversal.
func (p rsParams) ma1960Sketch(r io.ReaderAt,size int64,k int,fuse bool)([]uint64,[]rsFeat,uint8,error){
 sk:=authSketch{k:k}
 var h uint64
 lvl:=p.level(size)
 var fs []rsFeat
 buf:=make([]byte,rsWindow-1+1<<20)
 tail:=0
 for off:=int64(0);off<size;{
  m,err:=r.ReadAt(buf[tail:tail+int(min(1<<20,size-off))],off)
  if m==0&&err!=nil{return nil,nil,0,err}
  w:=buf[:tail+m]
  if fuse{
   var bh uint64
   for i,c:=range w[tail:]{
    j:=i+tail
    at:=off+int64(i)
    if at>=xdWindow{h=(h-(uint64(w[j-xdWindow])+1)*xdPow)*xdP+uint64(c)+1}else{h=h*xdP+uint64(c)+1}
    if at>=xdWindow-1{sk.add(xdMix(h))}
    if j<rsWindow-1{continue}
    if j==rsWindow-1{bh=dwDcore_rollInit(w[:rsWindow])}else{bh=dwDcore_rollNext(bh,w[j-rsWindow],c,rsWindow)}
    if z:=bits.LeadingZeros64(bh*rsSampleK);z>=int(lvl){
     pos:=at-int64(rsWindow-1)
     fs=append(fs,rsFeat{dwDcore_mix64(bh),uint32(min(pos>>rsPosShift,math.MaxUint32)),uint8(z)})
     if len(fs)>2*p.MaxFeat{
      lvl++
      fs=slices.DeleteFunc(fs,func(f rsFeat)bool{return f.lvl<lvl})
     }
    }
   }
  }else{
   for i,c:=range w[tail:]{
    j:=i+tail;at:=off+int64(i)
    if at>=xdWindow{h=(h-(uint64(w[j-xdWindow])+1)*xdPow)*xdP+uint64(c)+1}else{h=h*xdP+uint64(c)+1}
    if at>=xdWindow-1{sk.add(xdMix(h))}
   }
   fs=rsScan(fs,w,0,len(w)-rsWindow+1,off-int64(tail),&lvl,2*p.MaxFeat)
  }
  off+=int64(m)
  tail=min(rsWindow-1,len(w))
  copy(buf,w[len(w)-tail:])
 }
 return sk.out,rsNorm(fs,lvl),lvl,nil
}

'''
p.write_text(s[:a]+impl+s[a:])
