package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"os";"testing")
func TestBacklogNativeStreamingX86Leads3777(t *testing.T){
 var rows []struct{Name,Path string;Size int64;WireSHA string `json:"wire_sha"`;RawSHA string `json:"raw_sha"`}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3777/out/producers.json");if e!=nil{t.Fatal(e)}
 if e=json.Unmarshal(b,&rows);e!=nil{t.Fatal(e)}
 for _,r:=range rows{t.Run(r.Name,func(t *testing.T){
  wire,e:=os.ReadFile(r.Path);if e!=nil{t.Fatal(e)}
  if fmt.Sprintf("%x",sha256.Sum256(wire))!=r.WireSHA{t.Fatal("wire SHA")}
  h:=sha256.New();q,e:=DecodeXZSingleStream(context.Background(),bytes.NewReader(wire),int64(len(wire)),r.Size,4<<20,patchMaxDict,r.RawSHA,h)
  if e!=nil||q.Decoded!=r.Size||fmt.Sprintf("%x",q.SHA256)!=r.RawSHA||fmt.Sprintf("%x",h.Sum(nil))!=r.RawSHA{t.Fatal(q,e)}
  t.Logf("real wire=%d raw=%d blocks=%d check=%d",len(wire),q.Decoded,q.Blocks,q.Check)
 })}
}
