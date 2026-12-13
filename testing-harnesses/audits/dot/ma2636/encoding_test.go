package main

import (
 "bytes"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "os"
 "runtime"
 "testing"
 "time"
)

func ma2636Refs(t *testing.T,name string)[]syncChunkDescriptor {
 b,e:=os.ReadFile(os.Getenv("MA2636_"+name))
 if e!=nil||len(b)%36!=0||len(b)==0{t.Fatal("missing native captured refs",name,e)}
 out:=make([]syncChunkDescriptor,0,len(b)/36)
 for i:=0;i<len(b);i+=36{
  out=append(out,syncChunkDescriptor{SHA256:hex.EncodeToString(b[i:i+32]),Length:int64(binary.LittleEndian.Uint32(b[i+32:i+36]))})
 }
 return out
}

func ma2636Serialize(req nativeBatchEnvelope[syncCommitRequest],capBytes int)(wire []byte,held int,e error){
 const serverCap=16<<20
 pre,e:=json.Marshal(req)
 if e!=nil{return nil,0,e}
 if len(pre)>serverCap{return nil,0,fmt.Errorf("outside native limit")}
 if cap(pre)<=capBytes {return pre,cap(pre),nil}
 wire,e=json.Marshal(req)
 return wire,0,e
}

func TestMA2636CommitSerialization(t *testing.T){
 curl,cmake:=ma2636Refs(t,"curl"),ma2636Refs(t,"cmake")
 sizes:=[]struct{name string; n int; refs []syncChunkDescriptor}{
  {"small32",32,curl[:1]},{"curl_single",1,curl},{"cmake_single",1,cmake},{"cmake4",4,cmake},{"cmake12",12,cmake},{"cmake32",32,cmake},
 }
 caps:=[]int{0,0,64<<10,256<<10,1<<20}
 for _,s:=range sizes{
  req:=nativeBatchEnvelope[syncCommitRequest]{Version:3}
  for i:=range s.n{
   req.Items=append(req.Items,syncCommitRequest{Protocol:1,Hash:"sha256",CDC:"gear-v1",Bucket:"destination",Key:fmt.Sprintf("src/é/\t%04d/&/file",i),Metadata:map[string]string{"origin":"<'a'>"},ContentType:"application/octet-stream",Chunks:s.refs,ExpectAbsent:true})
  }
  exact,e:=json.Marshal(req)
  if e!=nil{t.Fatal(e)}
  for rep:=range 7{for j:=range caps{
   arm:=(rep+j)%len(caps)
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a);start:=time.Now()
   got,held,e:=ma2636Serialize(req,caps[arm]);ns:=time.Since(start).Nanoseconds()
   runtime.ReadMemStats(&b)
   if e!=nil||!bytes.Equal(exact,got)||held>caps[arm]{t.Fatal("wire/cap diverged",s.name,arm,e)}
   t.Logf("MA2636 family=%s items=%d refs=%d wire=%d rep=%d arm=%d cap=%d held=%d alloc=%d ns=%d",s.name,s.n,len(s.refs),len(got),rep,arm,caps[arm],held,b.TotalAlloc-a.TotalAlloc,ns)
  }}
 }
}
