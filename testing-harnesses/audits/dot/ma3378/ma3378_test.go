package main

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "slices"
 "testing"
)

func ma3378Build(n int, failEvery int) (*dirSyncWindow, []syncChunkDescriptor) {
 w:=&dirSyncWindow{holders:make(map[string]dirSyncHolders,n)}
 one,two:=&dirSyncJob{},&dirSyncJob{done:true}
 for i:=range n {
   sha:=sha256.Sum256([]byte(fmt.Sprint(i)))
   d:=syncChunkDescriptor{SHA256:hex.EncodeToString(sha[:]),Length:int64(1+i)}
   w.unique=append(w.unique,d)
   h:=dirSyncHolders{first:dirSyncHolder{one,0}}
   if failEvery>0 && i%failEvery==0 {
      h.first.job=two
      if i%3==0 {h.rest=[]dirSyncHolder{{one,0}}}
   }
   w.holders[d.SHA256]=h
 }
 return w,slices.Clone(w.unique)
}
func ma3378Stock(w *dirSyncWindow) []syncChunkDescriptor {
 var out []syncChunkDescriptor
 for _,d:=range w.unique {if w.liveHolder(d.SHA256) {out=append(out,d)}}
 return out
}
func TestMA3378Roster(t *testing.T) {
 for _,n:=range []int{0,1,17,4096,32768} {
  for _,failEvery:=range []int{0,1,5,11} {
   w,input:=ma3378Build(n,failEvery)
   if failEvery==11 { // entirely failed, including alternates
      for _,h:=range w.holders {h.first.job.done=true;for _,a:=range h.rest {a.job.done=true}}
   }
   want:=ma3378Stock(w)
   w.retainLiveUnique()
   if !slices.Equal(w.unique,want) {t.Fatalf("stable roster n=%d failure=%d",n,failEvery)}
   for _,d:=range w.unique[:len(input)][len(w.unique):] {if d!=(syncChunkDescriptor{}) {t.Fatal("retained removed descriptor")}}
   if n>0 && len(w.unique)>0 && testing.AllocsPerRun(4,func(){w.unique=w.unique[:n];copy(w.unique,input);w.retainLiveUnique()})!=0 {t.Fatal("compaction allocated")}
  }
 }
 t.Log("MA3378 exact: 20 rosters including alternate holders, all failed, and zero allocation")
}
var ma3378Result []syncChunkDescriptor
func BenchmarkMA3378Roster(b *testing.B) {
 for _,n:=range []int{128,4096,32768} {
  for _,failEvery:=range []int{0,5} {
   for _,inPlace:=range []bool{false,true} {
    b.Run(fmt.Sprintf("%d/failure%d/inplace%t",n,failEvery,inPlace),func(b *testing.B){
     w,input:=ma3378Build(n,failEvery)
     b.ReportAllocs()
     b.ResetTimer()
     for range b.N {
       if failEvery!=0 {w.unique=w.unique[:n];copy(w.unique,input)}
       if inPlace {w.retainLiveUnique();ma3378Result=w.unique} else {ma3378Result=ma3378Stock(w)}
     }
    })
   }
  }
 }
}
