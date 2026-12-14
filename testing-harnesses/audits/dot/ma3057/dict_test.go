package main

import (
 "bytes"
 "compress/flate"
 "io"
 "testing"
)
func TestMA3057ExactResetStreams(t *testing.T){
 src:=authHistory(184,2,540000)[0]
 n:=0
 for _,limit:=range []int{0,17,4096,32768,36000}{
  dict:=src[:limit]
  var w,prior *flate.Writer
  var outputs [][]byte
  for _,data:=range [][]byte{nil,src[:65],src[:7000],src[17000:93000],src[9000:13891]}{
   want:=xdDeflateDict(data,dict)
   got:=xdDeflateDictReuse(&w,data,dict)
   if w==nil||(prior!=nil&&prior!=w)||!bytes.Equal(got,want){t.Fatalf("reset exact %d %d",limit,len(data))}
   prior=w
   r:=flate.NewReaderDict(bytes.NewReader(got),dict)
   back,e:=io.ReadAll(r);r.Close()
   if e!=nil||!bytes.Equal(back,data){t.Fatalf("%v %d",e,len(back))}
   outputs=append(outputs,got)
   n++
  }
  if !bytes.Equal(outputs[0],xdDeflateDict(nil,dict)){t.Fatal("later trials modified earlier output")}
 }
 t.Logf("MA3057 exact seeded streams=%d",n)
}
