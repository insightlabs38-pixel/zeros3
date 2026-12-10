package main

import("testing";"bytes";"fmt";"reflect";"compress/gzip";"os";"io";"math/rand")

func ma1072Input(t testing.TB,shape string,n int)[]byte{
 t.Helper()
 if shape=="git"||shape=="libarchive" {
  f,e:=os.Open("../../ma808/inputs/"+shape+".tar.gz");if e!=nil{t.Fatal(e)}
  g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)}
  b,e:=io.ReadAll(io.LimitReader(g,int64(n)));g.Close();f.Close();if e!=nil{t.Fatal(e)}
  return b
 }
 r:=rand.New(rand.NewSource(105358));b:=make([]byte,n);r.Read(b)
 for i:=0;i<n;i+=4096 {if i%(3*4096)==0{copy(b[i:],bytes.Repeat([]byte("structured parquet page"),155))}}
 return b
}
func ma1072Streams(t testing.TB,run func(string,[]byte,[]byte,*hcBrotliz3Trace,int)) {
 t.Helper()
 if e:=hcBrotliEnsureDict();e!=nil {t.Fatal(e)}
 for k,shape:=range []string{"git","libarchive","mixed"}{
  body:=ma1072Input(t,shape,310<<10)
  for j,rec:=range []hcBrotliz3Recipe{
   {Quality:5,LgWin:20,LgBlock:16,Flushes:[]uint64{71331,133349}},
   {Quality:8,LgWin:23,LgBlock:19,BigHint:true,Flushes:[]uint64{113814}},
   {Quality:9,LgWin:21,Legacy:false,Flushes:[]uint64{164061,198006}},
  }{
   out,e:=rec.Replay(body);if e!=nil{t.Fatal(e)}
   b,tr,e:=hcBrotliz3DecodeTrace(out,len(body));if e!=nil||!bytes.Equal(b,body){t.Fatal("valid stream differs",e)}
   first:=[]int{9,5,7}[(j+k)%3]
   run(fmt.Sprintf("%s/q%d",shape,rec.Quality),out,body,tr,first)
  }
 }
}
func TestMA1072AllRecipesExact(t *testing.T){
 ma1072Streams(t,func(name string,z,b []byte,tr *hcBrotliz3Trace,q int){
  want,ok:=hcBrotliz3Derive(z,b,tr,q);if !ok{t.Fatalf("stock rejected %s",name)}
  for _,m:=range []int{1,2,3}{
   r,yes:=ma1072Derive(z,b,tr,q,m);if !yes||!reflect.DeepEqual(r,want){t.Fatalf("%s same recipe mode%d %v %v",name,m,want,r)}
   y,e:=r.Replay(b);if e!=nil||!bytes.Equal(y,z){t.Fatal("exact stored stream changed",e)}
  }
 })
}
var ma1072Sink hcBrotliz3Recipe
func BenchmarkMA1072(b *testing.B){
 ma1072Streams(b,func(name string,z,x []byte,tr *hcBrotliz3Trace,q int){
  for j,m:=range []int{0,1,2,3,0}{
   b.Run(fmt.Sprintf("%s/%d-m%d",name,j,m),func(b *testing.B){
    b.ReportAllocs();b.SetBytes(int64(len(x)));var ok bool
    for b.Loop(){if m==0{ma1072Sink,ok=hcBrotliz3Derive(z,x,tr,q)}else{ma1072Sink,ok=ma1072Derive(z,x,tr,q,m)};if !ok{b.Fatal("missing replay")}}
   })
  }
 })
}
