package main

import("testing";"math";"math/rand";"encoding/binary";"bytes";"fmt")

func ma1058Proxy(d ncNumcoreDType,t,p []byte)float64 {
 w:=d.Width();n:=len(t)/w;sh,m:=ncNumcore_expShiftMask(d);emax:=0
 for i:=range n {emax=max(emax,int(ncNumcoreLE(p,w,i)>>sh)&m)}
 eb:=max(0,emax-63)
 var cnt [ncNumcoreNRCSyms]int;raw:=0
 switch w {
 case 2:
  for i:=range n {
   x:=binary.LittleEndian.Uint16(t[2*i:]);y:=binary.LittleEndian.Uint16(p[2*i:])
   z:=ncNumcore_zigzag2(ncNumcore_key2(x)-ncNumcore_key2(y))
   s:=ncNumcoreBitlen(uint32(z));er:=max(0,int(uint32(y)>>sh)&m-eb)
   cnt[s+er]++;raw+=max(s-1,0)
  }
 case 4:
  for i:=range n {
   x:=binary.LittleEndian.Uint32(t[4*i:]);y:=binary.LittleEndian.Uint32(p[4*i:])
   z:=ncNumcore_zigzag4(ncNumcore_key4(x)-ncNumcore_key4(y))
   s:=ncNumcoreBitlen(z);er:=max(0,int(y>>sh)&m-eb)
   cnt[s+er]++;raw+=max(s-1,0)
  }
 default:
  return ncNumcore_nrcProxy(d,ncNumcoreMakeResidual(ncNumcoreRKey,w,t,p),p)
 }
 h:=0.0
 for _,c:=range cnt {if c>0{h-=float64(c)*math.Log2(float64(c)/float64(n))}}
 return (h+float64(raw))/8
}
func ma1058NarrowWord(b uint32,to ncNumcoreDType,direct bool)(uint16,bool) {
 if to==ncNumcoreDBF16{return uint16(b>>16),b&0xffff==0}
 e:=(b>>23)&255
 if direct&&e>=113&&e<=142 {
  if b&8191!=0{return 0,false}
  return uint16((b>>16)&0x8000|((e-112)<<10)|(b>>13)&1023),true
 }
 x:=math.Float32frombits(b)
 h:=ncNumcoreF64ToF16(float64(x))
 return uint16(h),math.Float32bits(float32(ncNumcoreF16ToF64(h)))==b
}
func ma1058Narrow(src []byte,to ncNumcoreDType,m int)([]byte,bool){
 n:=len(src)/4;var start int
 var small [64]byte
 if m&1!=0 {
  start=min(n,len(small)/2)
  for i:=range start {
   h,ok:=ma1058NarrowWord(binary.LittleEndian.Uint32(src[4*i:]),to,m&2!=0)
   if !ok{return nil,false}
   binary.LittleEndian.PutUint16(small[i*2:],h)
  }
 }
 dst:=make([]byte,n*2);copy(dst,small[:start*2])
 for i:=start;i<n;i++{
  h,ok:=ma1058NarrowWord(binary.LittleEndian.Uint32(src[4*i:]),to,m&2!=0)
  if !ok{return nil,false}
  binary.LittleEndian.PutUint16(dst[i*2:],h)
 }
 return dst,true
}
func ma1058Inputs(d ncNumcoreDType,n,k int)([]byte,[]byte) {
 w:=d.Width();p,x:=make([]byte,n*w),make([]byte,n*w);r:=rand.New(rand.NewSource(int64(741377+k)))
 for i:=range n{y:=r.Uint32();v:=y;if i%7!=0||k>0{v+=uint32(r.Intn(24)-12)};ncNumcorePutLE(p,w,i,y);ncNumcorePutLE(x,w,i,v)}
 return p,x
}
func TestMA1058ProxyExact(t *testing.T) {
 for _,d:=range []ncNumcoreDType{ncNumcoreDF16,ncNumcoreDBF16,ncNumcoreDF32}{
  for _,n:=range []int{0,1,17,513,8192,65536} {for k:=range 3{
   p,x:=ma1058Inputs(d,n,k)
   a:=ncNumcore_nrcProxy(d,ncNumcoreMakeResidual(ncNumcoreRKey,d.Width(),x,p),p)
   b:=ma1058Proxy(d,x,p)
   if math.Float64bits(a)!=math.Float64bits(b){t.Fatalf("score not exact dtype=%d n=%d a=%g b=%g",d,n,a,b)}
  }}
 }
}
func TestMA1058NarrowExact(t *testing.T) {
 r:=rand.New(rand.NewSource(446210))
 var x [4]byte
 check:=func(b uint32){
  binary.LittleEndian.PutUint32(x[:],b)
  for _,fmt:=range []ncNumcoreDType{ncNumcoreDBF16,ncNumcoreDF16}{
   z,b0:=ncNumcoreNarrow(x[:],fmt)
   for _,m:=range []int{1,2,3} {
    d,b1:=ma1058Narrow(x[:],fmt,m);if b0!=b1||!bytes.Equal(z,d){t.Fatalf("narrow %08x fmt%d mode%d",b,fmt,m)}
   }
  }
 }
 for i:=range 65536 {
  x:=math.Float32bits(float32(ncNumcoreF16ToF64(uint32(i))))
  check(x);check(x+1);check(x-1);check(uint32(i)<<16)
 }
 for range 2<<20{check(r.Uint32())}
 for _,b:=range []uint32{0,1<<31,0x7f800000,0xff800000,0x7f800001,0x7fc10000}{check(b)}
}
var ma1058Float float64
var ma1058Bytes []byte
func BenchmarkMA1058(b *testing.B) {
 for _,dt:=range []ncNumcoreDType{ncNumcoreDF16,ncNumcoreDBF16,ncNumcoreDF32}{
  for _,n:=range []int{2048,65536}{
   p,x:=ma1058Inputs(dt,n,0)
   for i,m:=range []int{0,1,0}{
    b.Run(fmt.Sprintf("proxy/%d/%d/%d-m%d",dt,n,i,m),func(b *testing.B){
     b.ReportAllocs();b.SetBytes(int64(len(p)))
     for b.Loop(){if m==0 {ma1058Float=ncNumcore_nrcProxy(dt,ncNumcoreMakeResidual(ncNumcoreRKey,dt.Width(),x,p),p)}else{ma1058Float=ma1058Proxy(dt,x,p)}}
    })
   }
  }
 }
 for _,f:=range []ncNumcoreDType{ncNumcoreDBF16,ncNumcoreDF16}{
  for _,k:=range []int{0,1,2}{
   r:=rand.New(rand.NewSource(27325));x:=make([]byte,64<<10)
   for i:=0;i<len(x);i+=4 {
    y:=uint32(0x3c00+(r.Intn(1<<13)))
    z:=math.Float32bits(float32(ncNumcoreF16ToF64(y)))
    if f==ncNumcoreDBF16{z&=0xffff0000}
    binary.LittleEndian.PutUint32(x[i:],z)
   }
   if k==1{x[0]^=1}else if k==2{x[len(x)-4]^=1}
   for i,m:=range []int{0,1,2,3,0}{
    b.Run(fmt.Sprintf("narrow/%d/%d/%d-m%d",f,k,i,m),func(b *testing.B){
     b.ReportAllocs();for b.Loop(){if m==0{ma1058Bytes,_=ncNumcoreNarrow(x,f)}else{ma1058Bytes,_=ma1058Narrow(x,f,m)}}
    })
   }
  }
 }
}
