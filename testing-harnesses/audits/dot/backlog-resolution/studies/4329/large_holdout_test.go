package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeMiniSEED3Field4355(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type record struct{Offset,Size,PayloadOffset,PayloadBytes int64;RecordSHA,PayloadSHA,SID string;Samples uint32;Encoding uint8;CRC uint32}
 var panel struct{Rows []struct{File,SourceSHA string;Records []record}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4355/out/physical.json");must(e);must(json.Unmarshal(b,&panel));if len(panel.Rows)!=2{t.Fatal("field variants")}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var d [32]byte;copy(d[:],b);return d}
 count,samples,sourceBytes:=0,int64(0),int64(0)
 for _,f:=range panel.Rows{src,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4354_INPUT"),f.File));must(e);h:=sha256.Sum256(src);if fmt.Sprintf("%x",h)!=f.SourceSHA{t.Fatal("derived field source")}
  v,e:=OpenMiniSEED3Physical(ctx,bytes.NewReader(src),int64(len(src)),h,int64(len(src)),4096,len(f.Records));must(e);if len(v.Records)!=1243{t.Fatal("field inventory")}
  for i,q:=range f.Records{r:=v.Records[i];if r.Offset!=q.Offset||r.Size!=q.Size||r.PayloadOffset!=q.PayloadOffset||r.PayloadBytes!=q.PayloadBytes||r.RecordSHA!=id(q.RecordSHA)||r.PayloadSHA!=id(q.PayloadSHA)||r.SID!=q.SID||r.Encoding!=q.Encoding||r.Samples!=q.Samples||r.CRC!=q.CRC{t.Fatal("physical field",f.File,i)}
   if i%16==0{n:=min(int64(127),r.PayloadBytes);got,e:=ReadMiniSEED3Payload(ctx,bytes.NewReader(src),int64(len(src)),r,r.PayloadBytes-n,n,4096,n);must(e);if !bytes.Equal(got,src[r.PayloadOffset+r.PayloadBytes-n:r.PayloadOffset+r.PayloadBytes]){t.Fatal("field selected range")}}
   count++;samples+=int64(r.Samples)
  };sourceBytes+=int64(len(src))
 }
 if count!=2486||samples!=576000||sourceBytes!=1942114{t.Fatal(count,samples,sourceBytes)}
 t.Logf("real-source external two v3 field variants exact 2486 records 1942114 original B 576000 declared samples")
}
