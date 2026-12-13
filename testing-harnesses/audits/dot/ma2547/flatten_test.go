package main
import(
 "reflect"
 "testing"
)
func ma2547Flatten(parts [][]wholeMember,arm int)[]wholeMember{
 var out []wholeMember
 if arm>=2{
  n:=0
  var first []wholeMember
  for _,p:=range parts{if n==0&&len(p)>0{first=p};n+=len(p)}
  if n==0{return nil}
  if arm==3&&n==len(first){return first}
  out=make([]wholeMember,0,n)
 }
 for _,p:=range parts{out=append(out,p...)}
 return out
}
var ma2547Sink []wholeMember
func TestMA2547Flatten(t *testing.T){
 for _,lane:=range []struct{name string;blocks,n int;single bool}{
  {"none",120,0,false},{"one-block",120,384,true},{"sparse",120,8,false},
  {"eight-thousand",8,1024,false},{"many-wide",120,1024,false},
 }{
  parts:=make([][]wholeMember,lane.blocks)
  ref:=[3]uint32{1,3,7}
  for i:=range parts{
   if lane.single&&i!=lane.blocks/2{continue}
   for j:=range lane.n{
    parts[i]=append(parts[i],wholeMember{k:int32(i*1024+j),refs:ref[:],total:int64(j)})
   }
  }
  want:=ma2547Flatten(parts,0)
  for arm:=1;arm<4;arm++{if !reflect.DeepEqual(want,ma2547Flatten(parts,arm)){t.Fatal("member order changed",lane.name,arm)}}
  for rep:=range 3{
   for j:=range 4{
    arm:=(j+rep)%4
    q:=testing.Benchmark(func(b *testing.B){for b.Loop(){ma2547Sink=ma2547Flatten(parts,arm)}})
    t.Logf("MA2547 lane=%s n=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d",lane.name,len(want),rep,arm,q.NsPerOp(),q.AllocedBytesPerOp(),q.AllocsPerOp())
   }
  }
 }
}
