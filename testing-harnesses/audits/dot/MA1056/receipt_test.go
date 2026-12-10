package main

import("testing";"bytes";"sort";"encoding/binary";"math";"math/rand")
func TestMA1056RealRows(t *testing.T){
 for _,s:=range []int{1000,2000,100000,101000}{
  a:=lr403Load(t,s)
  var keys []string
  for k,v:=range a.rows {if v.DType=="F16"&&(v.DataOffsets[1]-v.DataOffsets[0])>=8192 {keys=append(keys,k)}}
  sort.Strings(keys)
  for j,k:=range keys {
   if j%5!=0{continue}
   d:=a.rows[k];p:=a.base+d.DataOffsets[0]
   m:=d.DataOffsets[1]-d.DataOffsets[0]
   for _,start:=range []int{0,(m/3)&^1}{
    w:=a.raw[p+start:p+start+4096]
    x,q:=make([]float32,len(w)/2),make([]float32,len(w)/2)
    for i:=range x {
     // Exact FP16 bit expansion; native model order unchanged.
     z:=binary.LittleEndian.Uint16(w[i*2:])
     sign:=uint32(z&0x8000)<<16
     ex:=uint32(z>>10)&31
     fr:=uint32(z&1023)
     if ex==0 {
      if fr==0 {x[i]=math.Float32frombits(sign)}else{
       x[i]=float32(math.Ldexp(float64(fr),-24));if sign!=0{x[i]=-x[i]}
      }
     }else if ex==31 {x[i]=math.Float32frombits(sign|0x7f800000|fr<<13)}else{x[i]=math.Float32frombits(sign|((ex+112)<<23)|fr<<13)}
     q[i]=0.5+float32((i*37)%227)/227
    }
    for _,sbs:=range []int{32,256}{
     n:=len(x)/sbs;if sbs==32{n*=18}else{n*=136}
     for _,fm:=range []bool{false,true}{
      for _,q:=range [][]float32{nil,q}{
       y,z:=make([]byte,n),make([]byte,n)
       ma1056OldRow(fm,x,y,q,sbs);ncQcore_rowIQ4(fm,x,z,q,sbs)
       if !bytes.Equal(y,z){t.Fatalf("step=%d name=%s start=%d sbs=%d fm=%v serialized data differs",s,k,start,sbs,fm)}
      }
     }
    }
   }
  }
 }
}
func TestMA1056Edges(t *testing.T) {
 r:=rand.New(rand.NewSource(614733))
 for i:=0;i<1<<20;i++{
  x:=math.Float32frombits(r.Uint32())
  if ncQcore_iq4Near(x)!=ncQcore_bestIndexInt8(&ncQcore_kvaluesIQ4NL,x) {t.Fatal("look-up differs")}
 }
}
