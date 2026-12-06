package main

import(
 "fmt"
 "math"
 "testing"
)

func TestMA131GeometryEdges(t *testing.T){
 nums:=[]int64{math.MinInt64,math.MinInt64+1,-1000,-1,0,1,16,1024,math.MaxInt64-1,math.MaxInt64}
 for _,off:=range nums{for _,n:=range nums{for _,size:=range nums{
   last:=off+n-1
   for _,h:=range []string{fmt.Sprintf("bytes %d-%d/%d",off,last,size),fmt.Sprintf("bytes %d-%d/%d",off,last+1,size),""} {
    a,b:=ma131Error(checkContentRange(h,off,n,size)),ma131Error(legacyRange131(h,off,n,size))
    if a!=b{t.Fatal(off,n,size,h,a,b)}
   }
 }}}
}
