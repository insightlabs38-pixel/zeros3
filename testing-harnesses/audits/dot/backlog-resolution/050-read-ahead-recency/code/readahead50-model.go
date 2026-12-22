package main
import("fmt";"math/rand/v2")
type S struct {start,next,used,covered int64;miss int;active bool}
func run(size int64, sequential bool, mode int) {
 const page int64=16384
 var stream [16]S
 var clock int64
 seen:=map[int64]bool{}
 rng:=rand.New(rand.NewPCG(80,1))
 for i:=0;i<200;i++ {
  off:=rng.Int64N(size-4096)
  if sequential {off=int64(i)*4096}
  if off+4096>size {break}
  end:=off+4096
  miss:=false
  for p:=off/page;p<=(end-1)/page;p++{if !seen[p]{miss=true;seen[p]=true}}
  clock++
  var st *S
  for j:=range stream {
   x:=&stream[j]
   if x.active&&off>=x.next-page&&off<=x.next+page&&
    (mode<1||clock-x.used<=16)&&
    (mode<2||end>x.next){st=x;break}
  }
  if st==nil{
   if miss{
    old:=&stream[0];for j:=range stream{if stream[j].used<old.used{old=&stream[j]}}
    *old=S{start:off,next:end,used:clock,covered:end-off,miss:1,active:true}
   }
   continue
  }
  age,gap:=clock-st.used,off-st.next
  st.covered+=max(0,end-max(off,st.next))
  st.next,st.used=max(st.next,end),clock
  if miss{st.miss++}
  if miss&&(st.miss>=3||st.next-st.start>=256<<10)&&(mode<3||st.covered>=2*page){
   fmt.Printf("size=%d seq=%v mode=%d first i=%d age=%d gap=%d misses=%d span=%d covered=%d\n",size,sequential,mode,i,age,gap,st.miss,st.next-st.start,st.covered);return
  }
 }
 fmt.Printf("size=%d seq=%v mode=%d no window\n",size,sequential,mode)
}
func main(){for _,s:=range []int64{2502324,5011034}{for _,seq:=range []bool{false,true}{for m:=0;m<4;m++{run(s,seq,m)}}}}
