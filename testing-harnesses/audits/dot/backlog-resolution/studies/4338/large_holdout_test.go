package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeMiniSEED2Field4353(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type record struct{Offset,Size,PayloadBytes int64;DataOffset,Samples uint16;RecordSHA,PayloadSHA,SID string;EpochNS *int64;Encoding,PayloadOrder int}
 var panel struct{Rows []struct{File,SourceSHA string;Records []record}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4353/out/physical.json");must(e);must(json.Unmarshal(b,&panel));if len(panel.Rows)!=1||len(panel.Rows[0].Records)!=1243{t.Fatal("real field inventory")}
 f:=panel.Rows[0];src,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4352_INPUT"),f.File));must(e);h:=sha256.Sum256(src);if fmt.Sprintf("%x",h)!=f.SourceSHA||len(src)!=636416{t.Fatal("field identity")}
 v,e:=OpenMiniSEED2Physical(ctx,bytes.NewReader(src),int64(len(src)),h,int64(len(src)),512,0,1243);must(e);if len(v.Records)!=1243{t.Fatal("records")}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var d [32]byte;copy(d[:],b);return d}
 samples,selected:=0,int64(0)
 for i,q:=range f.Records{r:=v.Records[i];if r.Offset!=q.Offset||r.Size!=512||r.Size!=q.Size||r.PayloadBytes!=q.PayloadBytes||r.DataOffset!=q.DataOffset||r.Samples!=q.Samples||r.RecordSHA!=id(q.RecordSHA)||r.PayloadSHA!=id(q.PayloadSHA)||r.SID!=q.SID||!r.HasBlockette1000||r.Encoding!=11||r.PayloadOrder!=1||!r.HasNominalStart||q.EpochNS==nil||r.StartSeconds*1000000000+int64(r.StartNanoseconds)!=*q.EpochNS{t.Fatal("actual field physical metadata",i)}
  if i%16==0{n:=min(int64(127),r.PayloadBytes);got,e:=ReadMiniSEED2Payload(ctx,bytes.NewReader(src),int64(len(src)),r,r.PayloadBytes-n,n,512,n);must(e);if !bytes.Equal(got,src[r.Offset+r.Size-n:r.Offset+r.Size]){t.Fatal("field range")};selected+=n}
  samples+=int(r.Samples)
 }
 if samples!=288000{t.Fatal(samples)}
 t.Logf("four-hour actual IU.ANMO.00.BHZ field holdout 1243 original records 636416B, 288000 declared samples, exact %d selected original payload B",selected)
}
