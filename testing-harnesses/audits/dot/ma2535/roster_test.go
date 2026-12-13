package main
import(
 "bytes"
 "encoding/json"
 "fmt"
 "os"
 "slices"
 "strconv"
 "testing"
)
func ma2535Duplicate(rows []syncObjectDescriptor) bool{
 end:=min(8,len(rows))
 for i:=1;i<end;i++{
  if len(rows[i].Chunks)>=16&&slices.Equal(rows[i-1].Chunks,rows[i].Chunks){return true}
 }
 return false
}
func ma2535RosterReply(rows []syncObjectDescriptor,guard bool)([]byte,error){
 if guard&&!ma2535Duplicate(rows){return ma2519TypedReply(rows)}
 out:=append([]byte(nil),`{"version":3,"items":[`...)
 suffix:=[]byte(`,"chunks":null}`)
 var prev []syncChunkDescriptor
 var encoded []byte
 have:=false
 for i,d:=range rows{
  if i!=0{out=append(out,',')}
  status:=200
  var body []byte
  var e error
  if d.Bucket==""{
   status=404
   body,e=json.Marshal(ma2519Body{"NoSuchKey","the specified key does not exist"})
  }else if len(d.Chunks)<16{
   body,e=json.Marshal(d)
  }else{
   if !have||!slices.Equal(prev,d.Chunks){
    encoded,e=json.Marshal(d.Chunks);if e!=nil{return nil,e}
    prev,have=d.Chunks,true
   }
   d.Chunks=nil
   body,e=json.Marshal(d);if e!=nil{return nil,e}
   if !bytes.HasSuffix(body,suffix){return ma2519TypedReply(rows)}
   body=body[:len(body)-len(suffix)];body=append(body,`,"chunks":`...);body=append(body,encoded...);body=append(body,'}')
  }
  if e!=nil{return nil,e}
  out=append(out,`{"status":`...)
  out=strconv.AppendInt(out,int64(status),10)
  out=append(out,`,"body":`...);out=append(out,body...);out=append(out,'}')
 }
 return append(out,']','}'),nil
}
var ma2535Sink []byte
func TestMA2535ExactRosterReuse(t *testing.T){
 p:=os.Getenv("LR744_REFS")
 cmake:=lr744Refs(t,p+"/cmake-4.3.6-gzip.refs")
 curl:=lr744Refs(t,p+"/curl-8.24.0-gzip.refs")
 for _,lane:=range []struct{name string;n int;tag string}{
  {"repeat-cmake",24,"repeat"},{"repeat-curl",24,"curl"},{"alternate",24,"alternate"},{"mostly-distinct",24,"distinct"},{"tiny",512,"tiny"},
 }{
  rows:=make([]syncObjectDescriptor,lane.n)
  for i:=range rows{
   if i%31==30{continue}
   refs:=cmake
   switch lane.tag{
   case "curl":refs=curl
   case "alternate":if i%2==1{refs=curl}
   case "distinct":k:=(i*24)%(len(cmake)-24+1);refs=cmake[k:k+24]
   case "tiny":k:=i%len(cmake);refs=cmake[k:k+1]
   }
   var size int64;for _,d:=range refs{size+=d.Length}
   rows[i]=syncObjectDescriptor{Protocol:1,CDC:"test-mode",Hash:"sha256",Bucket:"b",Key:fmt.Sprintf("part/%05d 雪<",i),
    VersionID:fmt.Sprintf("%032x",i),Size:size,ETag:"stable",Metadata:map[string]string{"a":"<&\u2028"},Chunks:refs}
  }
  exact,e:=ma2519TypedReply(rows);if e!=nil{t.Fatal(e)}
  for _,g:=range []bool{false,true}{r,e:=ma2535RosterReply(rows,g);if e!=nil||!bytes.Equal(r,exact){t.Fatal("wire differs",lane.name,g,e)}}
  for rep:=range 3{
   for j:=range 4{
    arm:=(rep+j)%4
    b:=testing.Benchmark(func(b *testing.B){for b.Loop(){
     if arm<2{ma2535Sink,e=ma2519TypedReply(rows)}else{ma2535Sink,e=ma2535RosterReply(rows,arm==3)}
     if e!=nil{b.Fatal(e)}
    }})
    t.Logf("MA2535 lane=%s rep=%d arm=%d ns=%d bytes=%d allocs=%d",lane.name,rep,arm,b.NsPerOp(),b.AllocedBytesPerOp(),b.AllocsPerOp())
   }
  }
 }
}
