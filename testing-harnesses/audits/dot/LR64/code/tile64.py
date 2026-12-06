from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func TestLR64NativeFrames')
s=s[:i]+'''func lr64WindowOps(t *testing.T,f lr64Frame,base []byte,start int64)[]xdOp{
 entry:=xdFrame{tpos:start,span:f.span,mode:f.mode,plen:int64(len(f.program))}
 h:=xdHeader{ver:xdVersionResid,frames:[]xdFrame{entry},bases:[]xdBaseRef{{Size:int64(len(base))}}}
 o,e:=xdDecodeFrame(&h,0,f.program);if e!=nil{t.Fatal("window ops",e)};return o
}
func lr64CutOps(src []xdOp,lo,end int64) []xdOp {
 out:=make([]xdOp,0,len(src))
 for _,o:=range src{
  a,z:=max(lo,o.tpos),min(end,o.tpos+o.n);if a>=z{continue}
  cut,n:=a-o.tpos,z-a
  o.tpos,o.n=a,n
  if o.base>=0{o.off+=cut}
  if o.lit!=nil{o.lit=o.lit[cut:cut+n]}
  if o.res!=nil{o.res=o.res[cut:cut+n]}
  out=append(out,o)
 }
 return out
}
func lr64Tile(t *testing.T,base,raw []byte,a,z,step int,ref lr64Frame,alts ...lr64Frame)lr64Frame{
 match:=make([][]xdOp,0,len(alts)+1)
 match=append(match,lr64WindowOps(t,ref,base,int64(a)))
 for _,alt:=range alts{match=append(match,lr64WindowOps(t,alt,base,int64(a)))}
 var selected []xdOp
 for lo:=a;lo<z;lo+=step{
  hi:=min(lo+step,z)
  use:=lr64CutOps(match[0],int64(lo),int64(hi))
  price:=lr64FrameOf(use,base,raw[lo:hi],int64(lo))
  rb,rc:=lr64Probe(t,price,base,int64(lo))
  for _,o:=range match[1:] {
   co:=lr64CutOps(o,int64(lo),int64(hi))
   p:=lr64FrameOf(co,base,raw[lo:hi],int64(lo))
   if len(p.program)>=len(price.program){continue}
   b,c:=lr64Probe(t,p,base,int64(lo))
   if b<=rb+1024&&c<=rc+1{use,price=co,p}
  }
  selected=append(selected,use...)
 }
 r:=lr64FrameOf(selected,base,raw[a:z],int64(a))
 rb,rc:=lr64Probe(t,ref,base,int64(a));b,c:=lr64Probe(t,r,base,int64(a))
 if len(r.program)>=len(ref.program)||b>rb+1024||c>rc+1{return ref}
 return r
}

'''+s[i:]
old='var rf, nf, hf, lf, df, mf, sf, gf []lr64Frame'
assert s.count(old)==1
s=s.replace(old,'var rf, nf, hf, lf, df, mf, sf, gf, t8, t16 []lr64Frame')
old='extraTime += time.Since(ts).Microseconds()'
assert s.count(old)==1
s=s.replace(old,'''tile8:=lr64Tile(t,b,x,off,end,8<<10,f,n,m,diag)
 tile16:=lr64Tile(t,b,x,off,end,16<<10,f,n,m,diag)
 if len(guard.program)<len(tile8.program){tile8=guard}
 if len(guard.program)<len(tile16.program){tile16=guard}
 t8,t16=append(t8,tile8),append(t16,tile16)
 '''+old)
old='{"guard", gf, rtime + ntime + extraTime}'
assert s.count(old)==1
s=s.replace(old,old+', {"tile8",t8,rtime+ntime+extraTime},{"tile16",t16,rtime+ntime+extraTime}')
Path(sys.argv[2]).write_text(s)
