package main

import (
 "bytes"
 "fmt"
 "testing"
)

func TestLR78SmallTieSpace(t *testing.T){
 var base stockPDHuffScratch; var candidate pdHuffScratch
 var a,b [8]uint8
 tests:=0
 // Complete 0..5 frequency grid on seven symbol slots, restricted
 // to small alphabets. Unit-weight ties and empty/one-symbol controls
 // naturally recur at every placement.
 for n:=0;n<279936;n++{
  x,m:=n,0
  var f [8]int32
  for i:=0;i<7;i++{f[i]=int32(x%6);x/=6;if f[i]!=0{m++}}
  if m>4{continue}
  stockPDHuffLens(f[:],7,a[:],&base);pdHuffLens(f[:],7,b[:],&candidate)
  if !bytes.Equal(a[:],b[:]){t.Fatalf("freq=%v state=%v vs %v",f,a,b)}
  tests++
 }
 fmt.Printf("HUFF78\t%d\n",tests)
}
func TestLR78Census(t *testing.T){
 var worker pdEncoder
 for _,n:=range []int{24,64,192,768,4096}{
  var count int
  a,b:=lr78Choices.Load(),lr78Skipped.Load()
  for _,r:=range pd126Data(){if len(r)==n{worker.Encode(nil,nil,r,len(r)+64);count++}}
  fmt.Printf("GATE78\t%d\t%d\t%d\t%d\n",n,count,lr78Choices.Load()-a,lr78Skipped.Load()-b)
 }
}
