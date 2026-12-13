package main

import (
 "bytes"
 "slices"
 "testing"
)
func TestMA2604AuthorityLookaheadDefersLargeClosures(t *testing.T){
 src,cur,newDest:=df88AuthNamespace(t,5)
 before:=authLookaheadSpoolCap
 t.Cleanup(func(){authLookaheadSpoolCap=before})
 var counts [2]nsReplicateResult
 for i,cap:=range []int64{before,32}{
  authLookaheadSpoolCap=cap
  dst:=newDest(true)
  out,imports:=df88ReplicateCur(t,src,dst,4,nil)
  if !out.OK()||out.Replicated!=len(cur)||len(imports)==0||!slices.IsSorted(imports){t.Fatalf("did not exercise ordered authority cap=%d: %+v %v",cap,out,imports)}
  for key,want:=range cur{
   _,got,err:=dst.s.GetObject("b",key);mustOK(t,err)
   if !bytes.Equal(got,want){t.Fatal("changed body",key)}
  }
  counts[i]=out
  t.Logf("MA2604 cap=%d imports=%d bytes=%d objects=%d",cap,len(imports),out.Stats.AuthorityBytes,out.Replicated)
 }
 if counts[0].Stats!=counts[1].Stats{t.Fatal("lookahead cap changed transfer decisions",counts)}
}
