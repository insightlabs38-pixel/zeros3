package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"io";"os";"testing")
func TestXZConcatenated3613(t *testing.T){
 var rows []struct{Name,Path string;Wire,Raw int64;RawSHA string `json:"raw_sha"`;Streams []XZStreamExtent3613}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3612/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&rows);e!=nil{t.Fatal(e)}
 ctx:=context.Background()
 for _,x:=range rows{
  f,e:=os.Open(x.Path);if e!=nil{t.Fatal(e)};p,e:=planXZStreams3613(ctx,f,x.Wire,x.Raw,4<<20,32);if e!=nil||len(p)!=len(x.Streams){t.Fatal(x.Name,p,e)}
  for i:=range p{if p[i]!=x.Streams[i]{t.Fatal(x.Name,i,p[i],x.Streams[i])}}
  h:=sha256.New();z,e:=decodeXZConcatenated3613(ctx,f,x.Wire,x.Raw,4<<20,patchMaxDict,32,x.RawSHA,h);if e!=nil||z.Streams!=len(p)||z.Decoded!=x.Raw||fmt.Sprintf("%x",z.SHA256)!=x.RawSHA||fmt.Sprintf("%x",h.Sum(nil))!=x.RawSHA{t.Fatal(x.Name,z,e)}
  f.Close();wire,e:=os.ReadFile(x.Path);if e!=nil{t.Fatal(e)}
  if len(p)>1{var out bytes.Buffer;if _,e:=decodeXZConcatenated3613(ctx,bytes.NewReader(wire),x.Wire,x.Raw,4<<20,patchMaxDict,len(p)-1,x.RawSHA,&out);e==nil||out.Len()!=0{t.Fatal("stream descriptor budget",e,out.Len())}}
  if _,e:=planXZStreams3613(ctx,bytes.NewReader(append(bytes.Clone(wire),0)),x.Wire+1,x.Raw,4<<20,32);e==nil{t.Fatal("nonaligned trailing padding")}
  for _,q:=range p{if q.Padding>0{bad:=bytes.Clone(wire);bad[q.Offset+q.Wire]=1;if _,e:=planXZStreams3613(ctx,bytes.NewReader(bad),x.Wire,x.Raw,4<<20,32);e==nil{t.Fatal("nonzero stream padding")};break}}
  if _,e:=decodeXZConcatenated3613(ctx,bytes.NewReader(wire),x.Wire,x.Raw,4<<20,patchMaxDict,32,fmt.Sprintf("%064x",0),io.Discard);e==nil{t.Fatal("wrong aggregate expected SHA")}
  t.Logf("actual %s streams=%d blocks=%d raw=%d max-window=%d",x.Name,z.Streams,z.Blocks,z.Decoded,z.MaxWindow)
 }
}
