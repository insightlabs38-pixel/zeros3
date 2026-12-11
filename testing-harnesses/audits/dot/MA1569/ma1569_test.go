package main

import (
 "debug/elf"
 "bytes"
 "math/bits"
 "unsafe"
 "os"
 "path/filepath"
 "testing"
)

type ma1569Fixture struct{name string; dict, body, encoded []byte; initial lzrcModel}
func ma1569Fixtures(t testing.TB)[]ma1569Fixture{
 t.Helper()
 root:=os.Getenv("MA1569_WORKSPACE")
 var fixtures []ma1569Fixture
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
  fixtures=append(fixtures,ma1569Fixture{tag,dict,contents,bytes.Clone(b),m})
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

func TestMA1569ModelContexts(t *testing.T){
 for _,x:=range ma1569Fixtures(t){
  var contextMask uint32
  out:=make([]byte,len(x.dict)+len(x.body));copy(out,x.dict)
  m:=x.initial
  mustOKTB(t,ma1569InspectDecode(out,len(x.dict),x.encoded,&m,&contextMask))
  if !bytes.Equal(out[len(x.dict):],x.body){t.Fatal("context trace changed output",x.name)}
  t.Logf("MA1569 exact fixture=%s n=%d preset=%d contexts=%d max_ctx=%d model_bytes=%d",
   x.name,len(x.body),len(x.dict),bits.OnesCount32(contextMask),1<<lzrcLitBits,unsafe.Sizeof(m))
 }
}

var ma1569Sink lzrcModel

func BenchmarkMA1569CopyAndDecode(b *testing.B){
 for _,x:=range ma1569Fixtures(b){
  b.Run(x.name+"/copy",func(b *testing.B){
   b.ReportAllocs()
   for b.Loop(){ma1569Sink=x.initial}
  })
  b.Run(x.name+"/decode",func(b *testing.B){
   out:=make([]byte,len(x.dict)+len(x.body));copy(out,x.dict)
   var m lzrcModel
   b.ReportAllocs()
   for b.Loop(){
    m=x.initial
    if e:=lzrcDecode(out,len(x.dict),x.encoded,&m);e!=nil{b.Fatal(e)}
   }
  })
 }
}
