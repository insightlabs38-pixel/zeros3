package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeMiniSEED2FieldSamples4353(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type record struct{Record,Encoding,Samples,RawBytes int;RawSHA,PayloadSHA string}
 var panel struct{Rows []struct{File,SourceSHA string;Records []record}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4353/out/samples.json");must(e);must(json.Unmarshal(b,&panel));if len(panel.Rows)!=1||len(panel.Rows[0].Records)!=1243{t.Fatal("field inventory")}
 f:=panel.Rows[0];src,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4352_INPUT"),f.File));must(e);h:=sha256.Sum256(src);if fmt.Sprintf("%x",h)!=f.SourceSHA||len(src)!=636416{t.Fatal("source")}
 v,e:=OpenMiniSEED2Physical(ctx,bytes.NewReader(src),int64(len(src)),h,int64(len(src)),512,0,1243);must(e)
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var d [32]byte;copy(d[:],b);return d}
 total,rawBytes:=0,0
 for i,q:=range f.Records{r:=v.Records[i];if q.Record!=i||r.Encoding!=q.Encoding||r.Encoding!=11||int(r.Samples)!=q.Samples||r.PayloadSHA!=id(q.PayloadSHA){t.Fatal("physical/sample receipt")}
  want:=id(q.RawSHA);raw,_,e:=ReadMiniSEED2ExactSamples(ctx,bytes.NewReader(src),int64(len(src)),r,want,512,int64(q.RawBytes));must(e)
  if len(raw)!=q.RawBytes||sha256.Sum256(raw)!=want{t.Fatal("exact field words",i)}
  total+=q.Samples;rawBytes+=len(raw)
 }
 if total!=288000||rawBytes!=1152000{t.Fatal(total,rawBytes)}
 t.Logf("four-hour actual field holdout exact %d original signed sample words (%d bytes) across %d records",total,rawBytes,len(v.Records))
}
