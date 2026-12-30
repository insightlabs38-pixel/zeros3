package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeDICOMDeflated4305(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{File,SourceSHA,WireSHA,RawSHA,Status string;Offset,WireBytes,RawBytes int64;TailBytes int}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4304/out/result.json");must(e);var rows []row;must(json.Unmarshal(b,&rows))
 n,padded,refused:=0,0,0;var total int64
 for _,q:=range rows{dir:=os.Getenv("ZS4303_INPUT");if q.Status!="strict exact"{dir=filepath.Join(os.Getenv("ZS4296_INPUT"),"vendor/pydicom/data/test_files")}
  raw,e:=os.ReadFile(filepath.Join(dir,q.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(raw))!=q.SourceSHA{t.Fatal("source")};wire:=raw[q.Offset:];if int64(len(wire))!=q.WireBytes||fmt.Sprintf("%x",sha256.Sum256(wire))!=q.WireSHA{t.Fatal("wire")}
  h,e:=hex.DecodeString(q.RawSHA);must(e);var expected [32]byte;copy(expected[:],h)
  out,e:=DecodeExactDICOMDeflatedDataset(ctx,wire,q.RawBytes,expected,q.RawBytes,q.WireBytes)
  if q.Status!="strict exact"{if e==nil||out!=nil{t.Fatal("noncanonical source accepted")};refused++;continue}
  must(e);if int64(len(out))!=q.RawBytes||sha256.Sum256(out)!=expected{t.Fatal("raw proof")};n++;padded+=q.TailBytes;total+=q.RawBytes
  bad:=func(z []byte,decoded int64,d [32]byte,maxBytes,maxWire int64){if a,e:=DecodeExactDICOMDeflatedDataset(ctx,z,decoded,d,maxBytes,maxWire);e==nil||a!=nil{t.Fatal("accepted invalid stream")}}
  bad(wire[:len(wire)-2],q.RawBytes,expected,q.RawBytes,q.WireBytes)
  bad(append(append([]byte{},wire...),0,0),q.RawBytes,expected,q.RawBytes,q.WireBytes+2)
  bad(wire,q.RawBytes,expected,q.RawBytes-1,q.WireBytes);bad(wire,q.RawBytes,expected,q.RawBytes,q.WireBytes-1)
  wrong:=expected;wrong[0]^=1;bad(wire,q.RawBytes,wrong,q.RawBytes,q.WireBytes)
  if q.TailBytes==1{z:=append([]byte(nil),wire...);z[len(z)-1]=1;bad(z,q.RawBytes,expected,q.RawBytes,q.WireBytes)}
  cancel,stop:=context.WithCancel(ctx);stop();if a,e:=DecodeExactDICOMDeflatedDataset(cancel,wire,q.RawBytes,expected,q.RawBytes,q.WireBytes);e==nil||a!=nil{t.Fatal("cancel")}
 }
 if n!=3||padded!=1||refused!=1||total!=2100754{t.Fatal("inventory",n,padded,refused,total)}
 t.Logf("actual independent deflated producers=%d original decoded bytes=%d proper padded=%d original noncanonical refused=%d",n,total,padded,refused)
}
