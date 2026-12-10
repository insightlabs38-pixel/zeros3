package main

import ("testing";"math/rand";"slices";"reflect";"fmt";"os";"io";"compress/gzip")

func ma1034Inputs(t testing.TB, shape string)(*rsIndex, []int32, []int32) {
 t.Helper()
 p:=rsDefaultParams()
 var fs [][]rsFeat
 var levels []uint8
 r:=rand.New(rand.NewSource(712339))
 hashes:=make([]uint64,20000)
 for i:=range hashes {hashes[i]=r.Uint64()}
 add:=func(n int, dup bool) {
  f:=make([]rsFeat,0,n)
  l:=uint8(7+r.Intn(3))
  for range n {j:=r.Intn(len(hashes));if shape=="common"&&j%8!=0{j%=5}; x:=rsFeat{h:hashes[j],lvl:l+uint8(r.Intn(7)),pos:uint32(len(f))};f=append(f,x);if dup&&j%99==0{f=append(f,x)}}
  fs=append(fs,f);levels=append(levels,l)
 }
 if shape=="release" {
  for _,file:=range []string{"jq-1.6.tar.gz","jq-1.7.tar.gz","jq-1.8.1.tar.gz","release-1.26.3.tar.gz","release-1.28.0.tar.gz","release-1.29.4.tar.gz","curl-8_10_1.tar.gz","curl-8_15_0.tar.gz","curl-8_17_0.tar.gz"} {
   fd,e:=os.Open("../../ma849/archives/"+file);if e!=nil{t.Fatal(e)}
   g,e:=gzip.NewReader(fd);if e!=nil{t.Fatal(e)}
   b,e:=io.ReadAll(io.LimitReader(g,2390<<10));g.Close();fd.Close();if e!=nil{t.Fatal(e)}
   for k:=0;k+(224<<10)<=len(b);k+=96<<10 {f,l:=p.features(b[k:k+(224<<10)]);fs=append(fs,f);levels=append(levels,l)}
  }
 } else {
  add(4096,true)
  for i:=range 8192 {n:=26+i%6;if shape=="medium"{n=5+i%6};add(n,true)}
 }
 extra:=[]int32{2,7,1,9,9,5,27,71,63}
 share:=make([]int32,len(fs[0]));for i:=range share{share[i]=int32(i%6)}
 return newRSIndex(p,fs,levels),extra,share
}

func TestMA1034RankExact(t *testing.T) {
 for _,shape:=range []string{"medium","common","release"} {
  x,e,h:=ma1034Inputs(t,shape)
  for _,i:=range []int32{0,1,5,10,50,85} {
   hl:=h;if i!=0 {hl=nil}
   for _,k:=range []int{1,5,24,65,300} {
    x.p.Short=k
    ok:=func(u int32)bool{return u!=i && u%7!=3}
    want:=x.rank(i,1<<20,ok,e,hl)
    for _,mode:=range []int{0,1,2,6,8,11,15} {
     got:=x.rankMA1034(mode,i,1<<20,ok,e,hl)
     if !reflect.DeepEqual(want,got) {t.Fatalf("%s i%d short%d mode%d differs count %d/%d",shape,i,k,mode,len(want),len(got))}
    }
   }
   for _,f:=range x.feats[i] {
    for _,v:=range []uint64{f.h,f.h^1,f.h^(1<<63)} {
     if !slices.Equal(x.postings(v),x.postingsMA1034(v)) {t.Fatal("postings not equal")}
    }
   }
  }
 }
}

var ma1034Sink []rsCand
func BenchmarkMA1034(b *testing.B) {
 for _,shape:=range []string{"medium","common","release"} {
  x,e,h:=ma1034Inputs(b,shape)
  for _,pos:=range []int32{0,2} {
   ok:=func(u int32)bool{return u!=pos && u%7!=3}
   hl:=h;if pos!=0 {hl=nil}
   for i,m:=range []int{-1,1,2,6,8,11,15,-1}{
    b.Run(fmt.Sprintf("%s/v%d/%d-m%d",shape,pos,i,m),func(b *testing.B){
     b.ReportAllocs()
     if m<0 {for b.Loop(){ma1034Sink=x.rank(pos,1<<20,ok,e,hl)}} else {for b.Loop(){ma1034Sink=x.rankMA1034(m,pos,1<<20,ok,e,hl)}}
    })
   }
  }
 }
}
