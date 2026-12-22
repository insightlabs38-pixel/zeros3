package main
import("fmt";"math/rand/v2")
type S struct{start,next,used,covered int64;miss int;active bool}
func triggered(size int64, reads int, seed uint64, mode int)(bool,int){
 const page int64=16<<10
 var streams [16]S
 seen:=map[int64]bool{}
 rng:=rand.New(rand.NewPCG(seed,1))
 for i:=0;i<reads;i++{
  clock:=int64(i)+1;off:=rng.Int64N(size-4096);end:=off+4096;miss:=false
  for p:=off/page;p<=(end-1)/page;p++{if !seen[p]{seen[p]=true;miss=true}}
  var st *S
  for j:=range streams{x:=&streams[j];if x.active&&(mode==0||clock-x.used<=int64(len(streams)))&&(mode<2||end>x.next)&&off>=x.next-page&&off<=x.next+page{st=x;break}}
  if st==nil{if miss{old:=&streams[0];for j:=range streams{if streams[j].used<old.used{old=&streams[j]}};*old=S{off,end,clock,end-off,1,true}};continue}
  st.covered+=max(0,end-max(off,st.next));st.next,st.used=max(st.next,end),clock;if miss{st.miss++}
  if miss&&(st.miss>=3||st.next-st.start>=256<<10)&&(mode<3||st.covered>=int64(mode-2)*page){return true,i}
 }
 return false,0
}
func main(){
 for _,size:=range []int64{2502324,5011034,64<<20}{
  for _,reads:=range []int{200,1000}{
   var counts [5]int
   for seed:=uint64(1);seed<=1000;seed++{for m:=0;m<5;m++{if ok,_:=triggered(size,reads,seed,m);ok{counts[m]++}}}
   fmt.Printf("size=%d reads=%d seeds=1000 stock/age/age-forward/16KiB/32KiB=%v\n",size,reads,counts)
  }
 }
}
