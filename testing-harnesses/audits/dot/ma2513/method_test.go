package main

import (
 "encoding/hex"
 "encoding/binary"
 "fmt"
 "maps"
 "os"
 "slices"
 "testing"
)

func reuse2513(w *nativeReplWindow, previous map[string]bool, discard bool) ([]syncChunkDescriptor,map[string]bool,map[string]bool) {
 want,missing:=w.want,w.missing
 if len(previous)!=0 {
  for i,d:=range want {
   if !previous[d.SHA256] {continue}
   filtered:=make([]syncChunkDescriptor,0,len(want)-1)
   filtered=append(filtered,want[:i]...)
   missing=make(map[string]bool,len(want)-1)
   for _,prior:=range filtered{missing[prior.SHA256]=true}
   for _,later:=range want[i+1:]{if !previous[later.SHA256]{filtered=append(filtered,later);missing[later.SHA256]=true}}
   want=filtered
   break
  }
 }
 if discard{return want,missing,missing}
 delivered:=make(map[string]bool,len(want))
 for _,d:=range want{delivered[d.SHA256]=true}
 return want,missing,delivered
}

var s2513 []syncChunkDescriptor
var m2513, d2513 map[string]bool

func TestMA2513WindowSets(t *testing.T) {
 b,e:=os.ReadFile(os.Getenv("MA2513_REFS"));if e!=nil||len(b)%36!=0{t.Fatal(e)}
 actual:=make([]syncChunkDescriptor,0,len(b)/36)
 seen:=map[string]bool{}
 for i:=0;i<len(b);i+=36{
  d:=syncChunkDescriptor{hex.EncodeToString(b[i:i+32]),int64(binary.LittleEndian.Uint32(b[i+32:i+36]))}
  if !seen[d.SHA256]{actual=append(actual,d);seen[d.SHA256]=true}
 }
 for _,lane:=range []struct{name string;n,shared int;none bool}{
  {"release-disjoint",len(actual),0,false},{"release-sparse",len(actual),3,false},{"release-half",len(actual),len(actual)/2,false},{"release-repeated",len(actual),len(actual),false},
  {"wide-disjoint",32768,0,false},{"wide-empty-prior",32768,0,true},{"wide-half",32768,16384,false},
  {"small-disjoint",8,0,false},{"no-want",0,0,false},
 }{
  cur:=&nativeReplWindow{missing:map[string]bool{}}
  previous:=map[string]bool{}
  if !lane.none{previous["before-unrelated"]=true}
  for i:=range lane.n {
   row:=syncChunkDescriptor{fmt.Sprintf("%064x",i),int64(512+i%17)}
   if i<len(actual){row=actual[i]}
   cur.want=append(cur.want,row);cur.missing[row.SHA256]=true
   if i>=lane.n-lane.shared {previous[row.SHA256]=true}
  }
  a,am,ad:=stock2513(cur,previous)
  for _,discard:=range []bool{false,true}{
   r,m,d:=reuse2513(cur,previous,discard)
   if !slices.Equal(a,r)||!maps.Equal(m,am)||!maps.Equal(d,ad){t.Fatal("mismatch",lane.name,discard)}
   if len(cur.want)!=lane.n||len(cur.missing)!=lane.n{t.Fatal("plan mutated",lane.name)}
  }
  for rep:=range 3{
   for j:=range 4{
    arm:=(rep+j)%4
    result:=testing.Benchmark(func(b *testing.B){
     for b.Loop(){
      if arm<2{s2513,m2513,d2513=stock2513(cur,previous)}else{s2513,m2513,d2513=reuse2513(cur,previous,arm==3)}
     }
    })
    t.Logf("MA2513 lane=%s n=%d shared=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d",lane.name,lane.n,lane.shared,rep,arm,result.NsPerOp(),result.AllocedBytesPerOp(),result.AllocsPerOp())
   }
  }
 }
}
