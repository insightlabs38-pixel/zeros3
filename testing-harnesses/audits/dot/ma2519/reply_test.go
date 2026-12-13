package main

import (
 "bytes"
 "encoding/json"
 "fmt"
 "os"
 "strconv"
 "testing"
)

type ma2519Body struct {
 Code string `json:"code"`
 Message string `json:"message"`
}

func ma2519TypedReply(rows []syncObjectDescriptor) ([]byte,error) {
 // This helper builds from typed data only. No RawMessage or mutable reply
 // buffers are accepted across the boundary.
 out:=append([]byte(nil),`{"version":3,"items":[`...)
 for i,d:=range rows{
  if i!=0{out=append(out,',')}
  status:=200
  var b []byte
  var err error
  if d.Bucket==""{
   status=404
   b,err=json.Marshal(ma2519Body{"NoSuchKey","the specified key does not exist"})
  }else{
   b,err=json.Marshal(d)
  }
  if err!=nil{return nil,err}
  out=append(out,`{"status":`...)
  out=strconv.AppendInt(out,int64(status),10)
  out=append(out,`,"body":`...)
  out=append(out,b...)
  out=append(out,'}')
 }
 return append(out,']','}'),nil
}

var ma2519Reply []byte
func TestMA2519TypedResponse(t *testing.T){
 stash:=os.Getenv("LR744_REFS")
 curl:=lr744Refs(t,stash+"/curl-8.24.0-gzip.refs")
 cmake:=lr744Refs(t,stash+"/cmake-4.3.6-gzip.refs")
 for _,lane:=range []struct{
  name string;n int;refs []syncChunkDescriptor; wide,miss bool
 }{
  {"cold-empty",0,curl,false,false},{"small",512,curl,false,false},{"mixed",512,curl,false,true},{"curl-wide",8,curl,true,false},{"cmake-wide",8,cmake,true,false},
 }{
  rows:=make([]syncObjectDescriptor,lane.n)
  for i:=range rows{
   if lane.miss&&i%2==0{continue}
   chunks:=lane.refs
   if !lane.wide{j:=i%len(chunks);chunks=chunks[j:j+1]}
   var size int64;for _,d:=range chunks{size+=d.Length}
   rows[i]=syncObjectDescriptor{Protocol:1,CDC:"test-mode",Hash:"sha256",Size:size,Bucket:"b",Key:fmt.Sprintf("path-%d /雪<&",i),
    ContentType:"application/octet-stream",Metadata:map[string]string{"special":"\u2028<>"} ,VersionID:fmt.Sprintf("%032x",i),
    ETag:fmt.Sprintf("\"%032x\"",i),Chunks:chunks}
  }
  a,e:=lr744Encode(rows,false);if e!=nil{t.Fatal(e)}
  b,e:=ma2519TypedReply(rows);if e!=nil{t.Fatal(e)}
  if !bytes.Equal(a,b){t.Fatal("exact output differs",lane.name,len(a),len(b))}
  for rep:=range 3{
   for j:=range 3{
    arm:=(rep+j)%3
    q:=testing.Benchmark(func(b *testing.B){
     for b.Loop(){
      if arm<=1{ma2519Reply,e=lr744Encode(rows,false)}else{ma2519Reply,e=ma2519TypedReply(rows)}
      if e!=nil{b.Fatal(e)}
     }
    })
    t.Logf("MA2519 lane=%s rep=%d arm=%d wire=%d ns=%d bytes=%d allocs=%d",lane.name,rep,arm,len(a),q.NsPerOp(),q.AllocedBytesPerOp(),q.AllocsPerOp())
   }
  }
 }
}
