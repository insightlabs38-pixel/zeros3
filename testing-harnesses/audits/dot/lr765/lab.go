package main
import(
 "fmt"
 "os"
 "slices"
)
type g765 struct {
 refs int64
 fs []int
}
func groups765(fs []file755)[]g765{
 p:=make([]int,len(fs));for i:=range p{p[i]=i}
 root:=func(i int)int{for p[i]!=i{p[i]=p[p[i]]; i=p[i]};return i}
 owner:=map[[32]byte]int{}
 for i,f:=range fs{
  if len(f.digests)<2{continue}
  for _,d:=range f.digests{
   if j,ok:=owner[d];ok{a,b:=root(i),root(j);p[max(a,b)]=min(a,b)}else{owner[d]=i}
  }
 }
 merged:=map[int]g765{}
 for i,f:=range fs{
  if len(f.digests)<2{continue}
  j:=root(i);g:=merged[j];g.refs+=int64(len(f.digests));g.fs=append(g.fs,i);merged[j]=g
 }
 var keys []int;for k:=range merged{keys=append(keys,k)};slices.Sort(keys)
 out:=make([]g765,0,len(keys));for _,k:=range keys{out=append(out,merged[k])};return out
}
func score765(fs []file755,gs []g765,scale,cap int64)(peakOld,peakNew,overOld,overNew,maxGroup,intact,partition int64){
 var old,fresh int64
 for _,g:=range gs{
  w:=g.refs*scale
  maxGroup=max(w,maxGroup)
  old+=w
  if old>=cap{
   peakOld=max(peakOld,old)
   if old>cap&&old>w{overOld++}
   old=0
  }
  if fresh>0&&fresh+w>cap{peakNew=max(peakNew,fresh);fresh=0}
  fresh+=w
  if fresh>=cap{
   peakNew=max(peakNew,fresh)
   if fresh>cap&&fresh>w{overNew++}
   fresh=0
  }
  all:=map[[32]byte]struct{}{}
  for _,i:=range g.fs{for _,d:=range fs[i].digests{all[d]=struct{}{}}}
  intact+=int64(len(all))
  if w<=cap{partition+=int64(len(all));continue}
  var n int64
  bucket:=map[[32]byte]struct{}{}
  for range scale{for _,i:=range g.fs{
   f:=fs[i];sz:=int64(len(f.digests))
   if n>0&&n+sz>cap{partition+=int64(len(bucket));clear(bucket);n=0}
   for _,d:=range f.digests{bucket[d]=struct{}{}}
   n+=sz
  }}
  partition+=int64(len(bucket))
 }
 return max(peakOld,old),max(peakNew,fresh),overOld,overNew,maxGroup,intact,partition
}
func main(){
 a,b:=files755(os.Args[1],"older"),files755(os.Args[2],"newer")
 fs:=append(a,b...)
 gs:=groups765(fs);if len(gs)==0{panic("no multiple-chunk groups")}
 for _,scale:=range []int64{1,32,128,512,2048}{
  for _,cap:=range []int64{256,1<<14,1<<18}{
   a,b,c,d,maxg,one,part:=score765(fs,gs,scale,cap)
   if b>max(maxg,cap)||d!=0||part<one{panic("incorrect modeled cap or distinct count")}
   fmt.Printf("LR765 lane=%s files=%d groups=%d copies=%d cap=%d old_peak=%d new_peak=%d old_mixed_violations=%d new_mixed_violations=%d giant=%d ideal_group_distinct=%d split_distinct=%d\n",os.Args[3],len(fs),len(gs),scale,cap,a,b,c,d,maxg,one,part)
  }
 }
}
