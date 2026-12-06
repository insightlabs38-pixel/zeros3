package main

import (
 "math"
 "math/rand"
 "slices"
 "testing"
)

func TestLR101PreviewAgreement(t *testing.T){
 rng:=rand.New(rand.NewSource(99171))
 for _,size:=range []int{64,321,1024,1600,3900,9999,10000}{
  perm:=rng.Perm(maxPartNumber)
  parts:=make(map[int]*multipartPart,size)
  for _,v:=range perm[:size]{n:=v+1;parts[n]=&multipartPart{partNumber:n}}
  for rep:=range 192{
   marker:=rng.Intn(maxPartNumber+1024)-128
   if rep%17==0{marker=math.MaxInt}
   if rep%19==0{marker=math.MinInt}
   cap:=[]int{1,8,16,48,49,1000,10000}[rep%7]
   nums:=[]int{}
   for n:=range parts{if n>marker{nums=append(nums,n)}}
   slices.Sort(nums)
   more:=len(nums)>cap
   if more{nums=nums[:cap]}
   got:=bitmapPartPage101(parts,marker,cap)
   if len(got.parts)!=len(nums)||got.truncated!=more{t.Fatalf("size=%d marker=%d max=%d",size,marker,cap)}
   if more&&got.nextPartNumberMarker!=nums[len(nums)-1]{t.Fatal("cursor")}
   if !more&&got.nextPartNumberMarker!=0{t.Fatal("unexpected cursor")}
   for i,n:=range nums{if got.parts[i]!=parts[n]{t.Fatal("part snapshot mismatch")}}
  }
 }
}
