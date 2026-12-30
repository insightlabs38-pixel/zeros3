package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"testing")
func TestBtrfsSendV2Directory4660(t *testing.T){
 var m struct{SourceSHA string;Bytes int64;Version uint32;Commands []struct{Type uint16;Offset,Bytes int64;CRC uint32;SHA string;Attrs []struct{Type uint16;Offset,Bytes int64;SHA string}}}
 raw,e:=os.ReadFile("/tmp/zs-resume/studies/4659/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)};wire,e:=os.ReadFile("/tmp/zs-resume/studies/4658/fixtures/protocol-v2-control.stream");if e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{z,e:=hex.DecodeString(s);if e!=nil||len(z)!=32{t.Fatal("digest")};return [32]byte(z)}
 ctx:=context.Background();d,e:=BuildBtrfsSendV1V2Directory(ctx,bytes.NewReader(wire),m.Bytes,id(m.SourceSHA),m.Bytes,1<<20,1<<20,10,1000,10000);if e!=nil||len(d.Streams)!=1||d.Streams[0].Version!=2||d.Streams[0].SHA!=id(m.SourceSHA)||len(d.Streams[0].Commands)!=len(m.Commands){t.Fatal("source receipt",e)}
 var data int64;wide:=false;for i,c:=range m.Commands{v:=d.Streams[0].Commands[i];if v.Type!=c.Type||v.Offset!=c.Offset||v.Bytes!=c.Bytes||v.CRC!=c.CRC||v.SHA!=id(c.SHA)||len(v.Attributes)!=len(c.Attrs){t.Fatal("command receipt")};for j,a:=range c.Attrs{x:=v.Attributes[j];if x.Type!=a.Type||x.Offset!=a.Offset||x.Bytes!=a.Bytes||x.SHA!=id(a.SHA)||sha256.Sum256(wire[x.Offset:x.Offset+x.Bytes])!=x.SHA{t.Fatal("attribute receipt")};if x.Type==19{data+=x.Bytes;if x.Bytes>65535{wide=true};if len(x.Metadata)!=0{t.Fatal("DATA retained")}}}}
 if !wide||d.DataBytes!=data||d.MetadataBytes+d.DataBytes!=m.Bytes{t.Fatal("complete wire/accounting")};if p,e:=BuildBtrfsSendV1Directory(ctx,bytes.NewReader(wire),m.Bytes,id(m.SourceSHA),m.Bytes,1<<20,1<<20,10,1000,10000);e==nil||p!=nil{t.Fatal("v1 scope widened unexpectedly")}
 t.Logf("protocol-authored Btrfs v2 commands=%d raw DATA>65535 exact data=%d metadata=%d",len(m.Commands),data,d.MetadataBytes)
}
