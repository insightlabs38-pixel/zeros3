package main

import "testing"

func TestMA1675ScratchCapDoesNotRetainOversize(t *testing.T) {
 var scratch []byte
 for _,n:=range []int{23,128,1027,2048,9023,40792,61287,listRecordScratchMax,84,61840}{
  view:=takeListRecordScratch(&scratch,n)
  if len(view)!=n||cap(scratch)>listRecordScratchMax{t.Fatal(n,len(view),cap(scratch))}
 }
 old:=&scratch[0]
 x:=takeListRecordScratch(&scratch,listRecordScratchMax+1)
 if len(x)!=listRecordScratchMax+1||&x[0]==old||&scratch[0]!=old||cap(scratch)!=listRecordScratchMax{t.Fatal("oversize read replaced request scratch")}
}
