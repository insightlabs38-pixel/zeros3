package main
import("testing";"math";"bytes";"math/rand";"fmt")
var ma1055Cfgs=[]ncNumcore_nrcCfg{{true,1},{false,1},{true,4},{false,4}}

func ma1055Scores(w int,r []byte,er []uint8,n int)[4]float64 {
 const S=ncNumcoreNRCSyms
 var h [2][4][S]int
 var counts [4]int
 raw:=0
 for i:=range n{
  z:=ncNumcoreBitlen(ncNumcoreLE(r,w,i));e:=int(er[i]);c:=e>>4
  h[0][c][z+e]++;h[1][c][z]++;counts[c]++
  raw+=max(z-1,0)
 }
 var score [4]float64
 for j,c:=range ma1055Cfgs {
  idx:=j%2
  bits,tab:=float64(raw),0
  for i:=range c.nc {
   for k:=range S {
    v,tot:=h[idx][i][k],counts[i]
    if c.nc==1 {v+=h[idx][1][k]+h[idx][2][k]+h[idx][3][k];tot=n}
    if v>0 {bits-=float64(v)*math.Log2(float64(v)/float64(tot));tab+=3}
   }
  }
  score[j]=bits/8+float64(tab)
 }
 return score
}
func ma1055Reference(d ncNumcoreDType,r,p []byte,mode int)[]byte {
 w:=d.Width();n:=len(r)/w;ex,eb:=ncNumcoreExps(d,p)
 best,bestE:=ma1055Cfgs[0],math.Inf(1)
 if mode&1!=0 {
  for i,e:=range ma1055Scores(w,r,ex,n){
   if e<bestE {best,bestE=ma1055Cfgs[i],e}
  }
 } else {
  for _,c:=range ma1055Cfgs {if e:=ncNumcore_nrcEstimate(c,w,r,ex,n);e<bestE{best,bestE=c,e}}
 }
 if mode&2!=0{return ma1055Cfg(best,w,r,ex,eb,n)}
 return ncNumcore_nrcEncodeCfg(best,w,r,ex,eb,n)
}
func ma1055Synth(d ncNumcoreDType,n,k int)([]byte,[]byte){
 w:=d.Width();p,x:=make([]byte,n*w),make([]byte,n*w);r:=rand.New(rand.NewSource(int64(741377+k)))
 for i:=range n{
  y:=r.Uint32()
  if k%2==0 && i%7!=0 && w==2 {y&=0x3fff}
  v:=y
  if i%7!=0 || k==1{
   if k>1{v+=uint32(r.Intn(128)-64)}else{v+=uint32(r.Intn(5)-2)}
  }
  ncNumcorePutLE(p,w,i,y);ncNumcorePutLE(x,w,i,v)
 }
 return p,x
}
func TestMA1055Exact(t *testing.T) {
 check:=func(d ncNumcoreDType,p,x []byte) {
  w:=d.Width();n:=len(p)/w
  r:=ncNumcoreMakeResidual(ncNumcoreRKey,w,x,p)
  ex,_:=ncNumcoreExps(d,p);f:=ma1055Scores(w,r,ex,n)
  for i,c:=range ma1055Cfgs {if want:=ncNumcore_nrcEstimate(c,w,r,ex,n);math.Float64bits(want)!=math.Float64bits(f[i]){t.Fatalf("score %v %v",want,f[i])}}
  want:=ncNumcoreNRCEncode(d,r,p)
  for _,m:=range []int{0,1,2,3} {
   z:=ma1055Reference(d,r,p,m)
   if !bytes.Equal(want,z){t.Fatalf("wire differs for %d",m)}
   got,e:=ma1055Decode(d,z,p,n)
   if e!=nil||!bytes.Equal(ncNumcoreApplyResidual(ncNumcoreRKey,w,got,p),x){t.Fatalf("reconstruction %d %v",m,e)}
  }
 }
 for _,d:=range []ncNumcoreDType{ncNumcoreDF16,ncNumcoreDBF16,ncNumcoreDF32}{
  for _,n:=range []int{0,1,17,513,8192,65536} {for k:=range 3 {p,x:=ma1055Synth(d,n,k);check(d,p,x)}}
 }
 p,x:=ma1055Real(t);check(ncNumcoreDF16,p,x)
}
var ma1055Tmp []byte
func BenchmarkMA1055(b *testing.B) {
 for _,k:=range []string{"real","wide-synth","sparse-synth"} {
  var p,x []byte;d:=ncNumcoreDF16
  if k=="real" {p,x=ma1055Real(b)}else {d=ncNumcoreDF32;j:=0;if k=="wide-synth"{j=2};p,x=ma1055Synth(d,65536,j)}
  w:=d.Width();n:=len(p)/w;r:=ncNumcoreMakeResidual(ncNumcoreRKey,w,x,p)
  z:=ncNumcoreNRCEncode(d,r,p)
  for j,mode:=range []int{0,1,2,3,0} {
   b.Run(fmt.Sprintf("%s/enc/%d-mode%d",k,j,mode),func(b *testing.B){
    b.SetBytes(int64(len(r)));b.ReportAllocs()
    for b.Loop(){if mode==0{ma1055Tmp=ncNumcoreNRCEncode(d,r,p)}else{ma1055Tmp=ma1055Reference(d,r,p,mode)}}
   })
  }
  for j,mode:=range []int{0,1,0} {
   b.Run(fmt.Sprintf("%s/dec/%d-mode%d",k,j,mode),func(b *testing.B){
    b.SetBytes(int64(len(r)));b.ReportAllocs()
    for b.Loop(){if mode==0{ma1055Tmp,_=ncNumcoreNRCDecode(d,z,p,n)}else{ma1055Tmp,_=ma1055Decode(d,z,p,n)}}
   })
  }
 }
}
