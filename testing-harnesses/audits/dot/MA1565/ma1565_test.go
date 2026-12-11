package main

import (
 "archive/tar"
 "bytes"
 "compress/gzip"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "testing"
)

type ma1565Fixture struct{name string; dict, body, encoded []byte; initial lzrcModel}
func ma1565Fixtures(t testing.TB)[]ma1565Fixture{
 t.Helper()
 root:=os.Getenv("MA1565_WORKSPACE")
 var fixtures []ma1565Fixture
 add:=func(tag string,dict,contents []byte){
  var m lzrcModel
  m.reset()
  e:=newLZRCEncoder()
  if len(dict)>0{
   d,ok:=e.encodeBlock(nil,dict,len(dict))
   if !ok {t.Fatalf("valid dictionary primer did not encode: %s",tag)}
   mustOKTB(t,lzrcDecode(make([]byte,len(dict)),0,d,&m))
   e.setDict(dict,&m)
  }
  b,ok:=e.encodeBlock(nil,contents,len(contents)-1)
  if !ok{t.Fatalf("valid record did not encode: %s",tag)}
  fixtures=append(fixtures,ma1565Fixture{tag,dict,contents,bytes.Clone(b),m})
 }
 for _,f:=range []struct{tag,path string}{
  {"nginx","lr430/inputs/nginx-1.28.0.tar.gz"},
  {"curl","lr430/inputs/curl-8.14.1.tar.gz"},
 }{
  file,e:=os.Open(filepath.Join(root,f.path));mustOKTB(t,e)
  g,e:=gzip.NewReader(file);mustOKTB(t,e)
  reader:=tar.NewReader(g)
  found:=0
  for found<2{
   h,e:=reader.Next();mustOKTB(t,e)
   if h.Typeflag!=tar.TypeReg||h.Size<16<<10{continue}
   data,e:=io.ReadAll(io.LimitReader(reader,64<<10));mustOKTB(t,e)
   add(fmt.Sprintf("%s-%d",f.tag,found),nil,data)
   if found==0{
    n:=min(len(data)/4,8192)
    add(f.tag+"-preset",data[:n],data[n:])
   }
   found++
  }
  mustOKTB(t,g.Close());mustOKTB(t,file.Close())
 }
 pattern:=b5Text(1565,48<<10)
 add("generated-match",nil,bytes.Repeat(pattern,1))
 return fixtures
}

type ma1565Fn func([]byte,int,[]byte,*lzrcModel)error
var ma1565Fns=[]ma1565Fn{lzrcDecode,ma1565Decode2,ma1565Decode4,ma1565Decode8}

func TestMA1565ExactLiteralLoop(t *testing.T){
 for _,x:=range ma1565Fixtures(t){
  var want lzrcModel
  var counts [3]int
  traced:=make([]byte,len(x.dict)+len(x.body));copy(traced,x.dict)
  tracedM:=x.initial
  mustOKTB(t,ma1565TraceDecode(traced,len(x.dict),x.encoded,&tracedM,&counts))
  if !bytes.Equal(traced[len(x.dict):],x.body){t.Fatal("traced decode differs",x.name)}
  t.Logf("MA1565 symbols fixture=%s normal=%d matched=%d match_tokens=%d",x.name,counts[0],counts[1],counts[2])
  for i,f:=range ma1565Fns{
   out:=make([]byte,len(x.dict)+len(x.body));copy(out,x.dict)
   m:=x.initial
   mustOKTB(t,f(out,len(x.dict),x.encoded,&m))
   if !bytes.Equal(out[len(x.dict):],x.body){t.Fatal("decoded body differs",x.name,i)}
   if i==0{want=m;if m!=tracedM{t.Fatal("traced model differs",x.name)}}else if m!=want{t.Fatal("decoder final model differs",x.name,i)}
   t.Logf("MA1565 exact fixture=%s mode=%d logical=%d encoded=%d",x.name,i,len(x.body),len(x.encoded))
  }
 }
}

func BenchmarkMA1565LiteralLoop(b *testing.B){
 for _,x:=range ma1565Fixtures(b){
  for pair:=range 3{for j:=range len(ma1565Fns){
   idx:=(pair+j)%len(ma1565Fns)
   f:=ma1565Fns[idx]
   b.Run(fmt.Sprintf("%s/%d/%d",x.name,pair,idx),func(b *testing.B){
    out:=make([]byte,len(x.dict)+len(x.body));copy(out,x.dict)
    var m lzrcModel
    b.ReportAllocs();b.SetBytes(int64(len(x.body)))
    for b.Loop(){
     m=x.initial
     if e:=f(out,len(x.dict),x.encoded,&m);e!=nil{b.Fatal(e)}
    }
   })
  }}
 }
}
