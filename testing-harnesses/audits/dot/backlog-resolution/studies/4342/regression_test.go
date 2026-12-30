package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing";"encoding/binary")
func TestBacklogNativeMiniSEED2Legacy4342(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{File,DerivedSHA,PayloadSHA,RawSHA string;Record,Encoding,Order,Samples,RawBytes int}
 var original,derived []row;var physical struct{Rows []struct{File,SourceSHA string;Records []struct{Encoding *int}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4340/out/result.json");must(e);must(json.Unmarshal(b,&original));b,e=os.ReadFile("/tmp/zs-resume/studies/4341/out/result.json");must(e);must(json.Unmarshal(b,&derived));b,e=os.ReadFile("/tmp/zs-resume/studies/4337/out/result.json");must(e);must(json.Unmarshal(b,&physical))
 identity:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 sourceSHA:=map[string]string{};for _,f:=range physical.Rows{sourceSHA[f.File]=f.SourceSHA}
 total,count:=0,0
 for _,set:=range []struct{Rows []row;Base string;Derived bool}{{original,os.Getenv("ZS4336_INPUT"),false},{derived,os.Getenv("ZS4341_INPUT"),true}}{
  for _,q:=range set.Rows{
   src,e:=os.ReadFile(filepath.Join(set.Base,q.File));must(e);digest:=q.DerivedSHA;if !set.Derived{digest=sourceSHA[q.File]};h:=identity(digest);if sha256.Sum256(src)!=h{t.Fatal("source")}
   v,e:=OpenMiniSEED2Physical(ctx,bytes.NewReader(src),int64(len(src)),h,int64(len(src)),8192,0,10);must(e);r:=v.Records[q.Record]
   if r.Encoding!=q.Encoding||int(r.Samples)!=q.Samples||r.PayloadOrder!=q.Order||r.PayloadSHA!=identity(q.PayloadSHA){t.Fatal("record")}
   raw,e:=ReadMiniSEED2LegacySamples(ctx,bytes.NewReader(src),int64(len(src)),r,identity(q.RawSHA),8192,int64(q.RawBytes));must(e);if len(raw)!=q.RawBytes||sha256.Sum256(raw)!=identity(q.RawSHA){t.Fatal("sample identity")}
   total+=q.Samples;count++
   if set.Derived&&q.Encoding==30{
    p:=src[r.Offset+int64(r.DataOffset):r.Offset+r.Size];wrong:=identity(q.RawSHA);wrong[0]^=1
    bad:=func(b []byte,d [32]byte,max int64){if got,e:=DecodeMiniSEED2LegacySamples(ctx,b,r.Encoding,r.PayloadOrder,r.Samples,d,max);e==nil||got!=nil{t.Fatal("invalid accepted")}}
    bad(p,wrong,int64(len(raw)));bad(p,identity(q.RawSHA),int64(len(raw))-1);bad(p[:len(raw)/2-1],identity(q.RawSHA),int64(len(raw)))
    z:=bytes.Clone(p);var bo binary.ByteOrder=binary.BigEndian;if r.PayloadOrder==0{bo=binary.LittleEndian};bo.PutUint16(z,0xf000);bad(z,identity(q.RawSHA),int64(len(raw)))
   }
  }
 }
 if count!=8||total!=16064{t.Fatal(count,total)}
 t.Logf("four actual and four valid all-gain control records, %d exact stored values",total)
}
