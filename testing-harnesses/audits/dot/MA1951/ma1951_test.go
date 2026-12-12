package main

import (
 "bytes"
 "io"
 "slices"
 "testing"
)
type ma1951Short struct{b []byte;cap int}
func(r ma1951Short) ReadAt(out []byte,at int64)(int,error){
 if at>=int64(len(r.b)){return 0,io.EOF}
 n:=copy(out[:min(len(out),r.cap)],r.b[at:])
 if n<len(out){return n,io.EOF}
 return n,nil
}
func TestMA1951BorrowedRegionWorkspaces(t *testing.T){
 p:=rsDefaultParams()
 var data []byte
 for i:=range (5<<20)+64{data=append(data,byte((i*131)^(i>>5)^(i>>10)))}
 buf:=bytes.Repeat([]byte{0x5d},rsStreamBufferBytes)
 for _,size:=range []int{0,1,31,32,257,(1<<20)-32,1<<20,(1<<20)+33,(4<<20)+30,(4<<20)+31,(4<<20)+32}{
  b:=data[:size]
  wantSketch,want,wantLevel,e:=p.sketchFeaturesAt(bytes.NewReader(b),int64(size),16)
  if e!=nil{t.Fatal(e)}
  for _,stride:=range []int{137,65539,1<<20}{
   gotSketch,got,gotLevel,e:=p.sketchFeaturesAtBuffer(ma1951Short{b,stride},int64(size),16,buf)
   if e!=nil||gotLevel!=wantLevel||!slices.Equal(gotSketch,wantSketch)||!slices.Equal(got,want){t.Fatal("workspace changed feature values",size,stride,e)}
  }
 }
}
