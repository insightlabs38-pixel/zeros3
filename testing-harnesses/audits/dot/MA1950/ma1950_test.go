package main

import (
 "cmp"
 "slices"
 "testing"
)

func TestMA1950DirectPostingScatterExact(t *testing.T){
 type posting struct{ h uint64; node int32 }
 for _,n:=range []int{0,1,2,15,16,17,128,513,4096}{
  for _,lanes:=range []bool{false,true}{
   feat:=make([][]rsFeat,n)
   var exact []posting
   for i:=range feat{
    vary:=uint64(i+3)*0x9e3779b97f4a7c15
    fixed:=vary&0xffff
    if lanes {fixed=vary}
    feat[i]=[]rsFeat{{h:fixed},{h:fixed+4},{h:0xffffffffffffffff}}
    for _,f:=range feat[i]{exact=append(exact,posting{f.h,int32(i)})}
   }
   slices.SortFunc(exact,func(a,b posting)int{return cmp.Or(cmp.Compare(a.h,b.h),cmp.Compare(a.node,b.node))})
   x:=newRSIndex(rsDefaultParams(),feat,make([]uint8,n))
   if len(x.hs)!=len(exact)||len(x.nodes)!=len(exact)||x.dir[0]!=0||int(x.dir[len(x.dir)-1])!=len(exact){t.Fatal("index shape changed",n,lanes)}
   for i,e:=range exact{
    if x.hs[i]!=e.h||x.nodes[i]!=e.node{t.Fatal("posting order changed",n,lanes,i)}
   }
   var j int
   for k:=range len(x.dir)-1{
    if int(x.dir[k])!=j{t.Fatal("bucket start changed",n,lanes,k)}
    for j<len(exact)&&int(exact[j].h>>x.shift)==k{j++}
    if int(x.dir[k+1])!=j{t.Fatal("bucket end changed",n,lanes,k)}
   }
  }
 }
}
