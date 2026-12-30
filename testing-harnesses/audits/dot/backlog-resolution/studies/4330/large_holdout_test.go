package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeMiniSEED3FieldSamples4355(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type record struct{Record,Encoding,Samples,StoredWordBytes int;StoredWordSHA,PayloadSHA string}
 var panel struct{Rows []struct{File,SourceSHA string;Records []record}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4355/out/samples.json");must(e);must(json.Unmarshal(b,&panel));if len(panel.Rows)!=2{t.Fatal("field variants")}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var d [32]byte;copy(d[:],b);return d}
 count,samples,rawBytes:=0,0,0
 for _,f:=range panel.Rows{src,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4354_INPUT"),f.File));must(e);h:=sha256.Sum256(src);if fmt.Sprintf("%x",h)!=f.SourceSHA{t.Fatal("derived source")}
  v,e:=OpenMiniSEED3Physical(ctx,bytes.NewReader(src),int64(len(src)),h,int64(len(src)),4096,len(f.Records));must(e)
  for i,q:=range f.Records{r:=v.Records[i];if q.Record!=i||int(r.Encoding)!=q.Encoding||int(r.Samples)!=q.Samples||r.PayloadSHA!=id(q.PayloadSHA){t.Fatal("field record")}
   want:=id(q.StoredWordSHA);got,_,e:=ReadMiniSEED3ExactSamples(ctx,bytes.NewReader(src),int64(len(src)),r,want,4096,int64(q.StoredWordBytes));must(e)
   if len(got)!=q.StoredWordBytes||sha256.Sum256(got)!=want{t.Fatal("field exact words")}
   count++;samples+=q.Samples;rawBytes+=len(got)
  }
 }
 if count!=2486||samples!=576000||rawBytes!=2304000{t.Fatal(count,samples,rawBytes)}
 t.Logf("two actual-field derived Steim2/plain variants exact 576000 signed stored words in 2486 records")
}
