package main

import(
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "os"
 "testing"
)

type lr744Identity struct{
 Projected bool `json:"identity_only"`
 Protocol int `json:"protocol"`
 CDC string `json:"cdc"`
 Hash string `json:"hash"`
 Bucket string `json:"bucket"`
 Key string `json:"key"`
 VersionID string `json:"version_id"`
 ETag string `json:"etag"`
}

func lr744Refs(t *testing.T,p string)[]syncChunkDescriptor{
 b,e:=os.ReadFile(p);if e!=nil||len(b)%36!=0{t.Fatal(p,e)}
 refs:=make([]syncChunkDescriptor,0,len(b)/36)
 for i:=0;i<len(b);i+=36{
  refs=append(refs,syncChunkDescriptor{hex.EncodeToString(b[i:i+32]),int64(binary.LittleEndian.Uint32(b[i+32:i+36]))})
 }
 return refs
}

func lr744Encode(rows []syncObjectDescriptor, projected bool)([]byte,error){
 env:=nativeBatchEnvelope[nativeBatchItem]{Version:3,Items:make([]nativeBatchItem,len(rows))}
 for i,d:=range rows{
  var b []byte
  var e error
  if d.Bucket=="" {
   env.Items[i]=nativeBatchItem{Status:404,Body:json.RawMessage(`{"code":"NoSuchKey","message":"the specified key does not exist"}`)}
   continue
  }
  if projected {
   b,e=json.Marshal(lr744Identity{true,d.Protocol,d.CDC,d.Hash,d.Bucket,d.Key,d.VersionID,d.ETag})
  }else{b,e=json.Marshal(d)}
  if e!=nil{return nil,e}
  env.Items[i]=nativeBatchItem{Status:200,Body:b}
 }
 return json.Marshal(env)
}

func lr744Decode(body []byte, projected bool, n int)([]string,error){
 var env nativeBatchEnvelope[nativeBatchItem]
 if e:=json.Unmarshal(body,&env);e!=nil{return nil,e}
 if env.Version!=3||len(env.Items)!=n{return nil,fmt.Errorf("envelope mismatch")}
 etags:=make([]string,len(env.Items))
 for i,item:=range env.Items{
  if item.Status==404{continue}
  if item.Status!=200{return nil,fmt.Errorf("status mismatch")}
  key:=fmt.Sprintf("prefix/path-%d",i)
  if projected {
   var d lr744Identity
   if e:=json.Unmarshal(item.Body,&d);e!=nil{return nil,e}
   if !d.Projected||d.Protocol!=1||d.CDC!="test-mode"||d.Hash!="sha256"||d.Bucket!="b"||d.Key!=key||d.ETag==""{return nil,fmt.Errorf("identity mismatch")}
   etags[i]=d.ETag
  }else{
   var d syncObjectDescriptor
   if e:=json.Unmarshal(item.Body,&d);e!=nil{return nil,e}
   if d.Protocol!=1||d.CDC!="test-mode"||d.Hash!="sha256"||d.Bucket!="b"||d.Key!=key||d.ETag==""{return nil,fmt.Errorf("descriptor identity mismatch")}
   var total int64
   for _,c:=range d.Chunks{
    h,e:=hex.DecodeString(c.SHA256);if e!=nil||len(h)!=32||c.Length<1{return nil,fmt.Errorf("descriptor reference differs")}
    total+=c.Length
   }
   if total!=d.Size{return nil,fmt.Errorf("descriptor length mismatch")}
   etags[i]=d.ETag
  }
 }
 return etags,nil
}

var LR744wire []byte
var LR744tags []string
func TestLR744WireAndClient(t *testing.T){
 root:=os.Getenv("LR744_REFS")
 curl:=lr744Refs(t,root+"/curl-8.24.0-gzip.refs")
 cmake:=lr744Refs(t,root+"/cmake-4.3.6-gzip.refs")
 for _,lane:=range []struct{label string;n int;refs []syncChunkDescriptor;all bool}{
  {"small",512,curl,false},{"missing-half",512,curl,false},{"curl-wide",8,curl,true},{"cmake-wide",8,cmake,true},
 }{
  rows:=make([]syncObjectDescriptor,lane.n)
  for i:=range rows{
   if lane.label=="missing-half"&&i%2==0{continue}
   chunks:=lane.refs
   if !lane.all{j:=i%len(chunks);chunks=chunks[j:j+1]}
   var total int64;for _,c:=range chunks{total+=c.Length}
   rows[i]=syncObjectDescriptor{Protocol:1,CDC:"test-mode",Hash:"sha256",Bucket:"b",Key:fmt.Sprintf("prefix/path-%d",i),VersionID:fmt.Sprintf("%032x",i),Size:total,ETag:fmt.Sprintf("\"%032x\"",i),ContentType:"application/octet-stream",Chunks:chunks}
  }
  for rep:=range 3{
   for j:=range 3{
    arm:=(rep+j)%3
    data,e:=lr744Encode(rows,arm==2);if e!=nil{t.Fatal(e)}
    tags,e:=lr744Decode(data,arm==2,len(rows));if e!=nil{t.Fatal(e)}
    for i:=range rows{if tags[i]!=rows[i].ETag{t.Fatal("wrong ETag")}}
    enc:=testing.Benchmark(func(b *testing.B){for b.Loop(){LR744wire,e=lr744Encode(rows,arm==2);if e!=nil{b.Fatal(e)}}})
    dec:=testing.Benchmark(func(b *testing.B){for b.Loop(){LR744tags,e=lr744Decode(data,arm==2,len(rows));if e!=nil{b.Fatal(e)}}})
    t.Logf("LR744 lane=%s rep=%d arm=%d wire=%d encode-ns=%d decode-ns=%d encode-bytes=%d decode-bytes=%d",
     lane.label,rep,arm,len(data),enc.NsPerOp(),dec.NsPerOp(),enc.AllocedBytesPerOp(),dec.AllocedBytesPerOp())
   }
  }
 }
}
