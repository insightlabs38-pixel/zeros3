package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"testing")
func TestBtrfsSendV2WriteProjections4661(t *testing.T){
 var m struct{SourceSHA string;Bytes int64;Rows []struct{Path,SHA,EncodedSHA string;Codec uint32;RawBytes,Declared,Offset,Size uint64;CommandOffset int64}}
 raw,e:=os.ReadFile("/tmp/zs-resume/studies/4659/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)};wire,e:=os.ReadFile("/tmp/zs-resume/studies/4658/fixtures/protocol-v2-control.stream");if e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{z,e:=hex.DecodeString(s);if e!=nil||len(z)!=32{t.Fatal("digest")};return [32]byte(z)}
 var offsets []int64;var want []int;for i,r:=range m.Rows{if os.Getenv("ZS4661_ZLIB_ONLY")=="1"&&r.Codec==2{continue};offsets=append(offsets,r.CommandOffset);want=append(want,i)}
 ctx:=context.Background();v,e:=BuildBtrfsSendV2WriteProjections(ctx,bytes.NewReader(wire),m.Bytes,id(m.SourceSHA),offsets,m.Bytes,1<<20,1<<20,1<<20,1<<20,10,1000,10000);if e!=nil||len(v)!=len(want){t.Fatal(e)}
 var logical int64;for i,a:=range v{q:=m.Rows[want[i]];if string(a.Path)!=q.Path||a.CommandOffset!=q.CommandOffset||a.Compression!=q.Codec||a.ActualDecoded!=q.RawBytes||a.Declared!=q.Declared||a.UnencodedOffset!=q.Offset||uint64(len(a.Data))!=q.Size||a.DataSHA!=id(q.SHA)||a.WireSHA!=id(q.EncodedSHA)||sha256.Sum256(a.Data)!=a.DataSHA{t.Fatal("selected extent",q.Path)};logical+=int64(len(a.Data));if q.Path=="zlib-extend"&&!bytes.Equal(a.Data[4096:],make([]byte,12288)){t.Fatal("declared zero extension")}}
 if p,e:=BuildBtrfsSendV2WriteProjections(ctx,bytes.NewReader(wire),m.Bytes,id(m.SourceSHA),offsets,m.Bytes,1<<20,1<<20,1<<20,1,10,1000,10000);e==nil||p!=nil{t.Fatal("aggregate output budget")}
 t.Logf("protocol-authored selected v2 values=%d logical bytes=%d exact codec output vs declared length",len(v),logical)
}
