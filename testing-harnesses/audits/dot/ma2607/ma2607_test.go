package main

import(
 "slices"
 "testing"
)
func TestMA2607WholeGroupProspectiveWindows(t *testing.T){
 sizes:=[]int{3,1,2,30,1,6,7,2,5,135}
 ms:=make([]wholeMember,len(sizes))
 for i,n:= range sizes{ms[i].refs=make([]uint32,n)}
 gs:=[][]int32{{0,1},{2},{3},{4},{5},{6},{7,8},{9}}
 for _,tc:= range []struct{limit int;ends []int}{{7,[]int{2,3,5,6,7,8}},{6,[]int{2,3,4,5,6,7,8}},{1,[]int{1,2,3,4,5,6,7,8}},{300,[]int{8}}}{
  var got []int
  for i:=0;i<len(gs);{
   j:=wholeGroupWindowEnd(ms,gs,i,tc.limit)
   if j<=i||j>len(gs){t.Fatalf("invalid split %d→%d",i,j)}
   got=append(got,j);i=j
  }
  if !slices.Equal(got,tc.ends){t.Fatalf("limit %d got %v want %v",tc.limit,got,tc.ends)}
  t.Logf("MA2607 cap=%d ends=%v",tc.limit,got)
 }
}
