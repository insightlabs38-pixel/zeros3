package main

import (
 "debug/elf"
 "bytes"
 "fmt"
 "os"
 "path/filepath"
 "testing"
)

type ma1568Fixture struct{name string; dict, body, encoded []byte; initial lzrcModel}
func ma1568Fixtures(t testing.TB)[]ma1568Fixture{
 t.Helper()
 root:=os.Getenv("MA1568_WORKSPACE")
 var fixtures []ma1568Fixture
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
  fixtures=append(fixtures,ma1568Fixture{tag,dict,contents,bytes.Clone(b),m})
 }
 for _,name:=range []string{"git-code","git-docs","ffmpeg-code","ffmpeg-docs"}{
  data,e:=os.ReadFile(filepath.Join(root,"ma1568/tmp",name));mustOKTB(t,e)
  add(name,nil,data)
  if name=="git-code"||name=="ffmpeg-docs"{
   n:=min(len(data)/4,8192)
   add(name+"-preset",data[:n],data[n:])
  }
 }
 path,e:=os.Executable();mustOKTB(t,e)
 ef,e:=elf.Open(path);mustOKTB(t,e)
 text:=ef.Section(".text")
 if text==nil{t.Fatal("expected Linux ELF text")}
 b:=make([]byte,65536)
 _,e=text.ReadAt(b,65536);mustOKTB(t,e)
 mustOKTB(t,ef.Close())
 add("elf-text",nil,b)
 return fixtures
}

type ma1568Fn func([]byte,int,[]byte,*lzrcModel)error
var ma1568Fns=[]ma1568Fn{lzrcDecode,ma1566Decode2,ma1567Decode1,ma1568Combined}

func TestMA1568ExactDecoderHoldouts(t *testing.T){
 for _,x:=range ma1568Fixtures(t){
  var want lzrcModel
  var counts [4]int
  traced:=make([]byte,len(x.dict)+len(x.body));copy(traced,x.dict)
  tracedM:=x.initial
  mustOKTB(t,ma1567TraceDecode(traced,len(x.dict),x.encoded,&tracedM,&counts))
  if !bytes.Equal(traced[len(x.dict):],x.body){t.Fatal("traced decode differs",x.name)}
  t.Logf("MA1568 symbols fixture=%s match_bytes=%d overlap_bytes=%d overlap_tokens=%d distance1_bytes=%d",x.name,counts[0],counts[1],counts[2],counts[3])
  for i,f:=range ma1568Fns{
   out:=make([]byte,len(x.dict)+len(x.body));copy(out,x.dict)
   m:=x.initial
   mustOKTB(t,f(out,len(x.dict),x.encoded,&m))
   if !bytes.Equal(out[len(x.dict):],x.body){t.Fatal("decoded body differs",x.name,i)}
   if i==0{want=m;if m!=tracedM{t.Fatal("traced model differs",x.name)}}else if m!=want{t.Fatal("decoder final model differs",x.name,i)}
   t.Logf("MA1568 exact fixture=%s mode=%d logical=%d encoded=%d",x.name,i,len(x.body),len(x.encoded))
  }
 }
}

func BenchmarkMA1568DecoderHoldouts(b *testing.B){
 for _,x:=range ma1568Fixtures(b){
  for pair:=range 3{for j:=range len(ma1568Fns){
   idx:=(pair+j)%len(ma1568Fns)
   f:=ma1568Fns[idx]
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
