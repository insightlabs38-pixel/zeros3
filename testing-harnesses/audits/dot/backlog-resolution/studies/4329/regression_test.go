package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing";"encoding/binary")
func TestBacklogNativeMiniSEED3Physical4329(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type record struct{Offset,Size,ExtraOffset,ExtraBytes,PayloadOffset,PayloadBytes int64;RecordSHA,ExtraSHA,PayloadSHA,SID,RateBits string;Flags,Hour,Minute,Second,Encoding,Pub uint8;Nanos,Samples,CRC uint32;Year,Doy uint16}
 var panel struct{Rows []struct{File,SourceSHA string;Bytes int64;Records []record}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4326/out/result.json");must(e);must(json.Unmarshal(b,&panel));identity:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var d [32]byte;copy(d[:],b);return d}
 count,total,samples,selected:=0,int64(0),int64(0),int64(0)
 for _,f:=range panel.Rows{
  src,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4325_INPUT"),f.File));must(e);sha:=identity(f.SourceSHA);if sha256.Sum256(src)!=sha||int64(len(src))!=f.Bytes{t.Fatal("source")}
  v,e:=OpenMiniSEED3Physical(ctx,bytes.NewReader(src),int64(len(src)),sha,int64(len(src)),9000,len(f.Records));must(e)
  if len(v.Records)!=len(f.Records)||v.Size!=int64(len(src))||v.SourceSHA!=sha{t.Fatal("view")}
  for i,q:=range f.Records{
   r:=v.Records[i];rb,e:=hex.DecodeString(q.RateBits);must(e);if len(rb)!=8{t.Fatal("rate bits")}
   expected:=MiniSEED3Record{Offset:q.Offset,Size:q.Size,ExtraOffset:q.ExtraOffset,ExtraBytes:q.ExtraBytes,PayloadOffset:q.PayloadOffset,PayloadBytes:q.PayloadBytes,RecordSHA:identity(q.RecordSHA),ExtraSHA:identity(q.ExtraSHA),PayloadSHA:identity(q.PayloadSHA),Flags:q.Flags,Hour:q.Hour,Minute:q.Minute,Second:q.Second,Encoding:q.Encoding,Publication:q.Pub,Nanosecond:q.Nanos,Samples:q.Samples,CRC:q.CRC,Year:q.Year,DayOfYear:q.Doy,RateBits:binary.LittleEndian.Uint64(rb),SID:q.SID}
   if r!=expected{t.Fatalf("record %s/%d got %+v expected %+v",f.File,i,r,expected)}
   for _,span:=range [][2]int64{{0,r.PayloadBytes},{r.PayloadBytes/2,min(r.PayloadBytes-r.PayloadBytes/2,129)},{r.PayloadBytes,0}}{
    got,e:=ReadMiniSEED3Payload(ctx,bytes.NewReader(src),int64(len(src)),r,span[0],span[1],9000,span[1]);must(e);if !bytes.Equal(got,src[r.PayloadOffset+span[0]:r.PayloadOffset+span[0]+span[1]]){t.Fatal("original physical range")};selected+=int64(len(got))
   }
   count++;samples+=int64(r.Samples)
  }
  total+=int64(len(src))
  if f.File=="reference-sinusoid-steim2.mseed3"{
   fail:=func(b []byte,sha [32]byte,mb,mr int64,n int){got,e:=OpenMiniSEED3Physical(ctx,bytes.NewReader(b),int64(len(b)),sha,mb,mr,n);if e==nil||got!=nil{t.Fatal("invalid source admitted")}}
   r:=v.Records[0];wrong:=sha;wrong[0]^=1;fail(src,wrong,int64(len(src)),9000,1)
   fail(src,sha,int64(len(src))-1,9000,1);fail(src,sha,int64(len(src)),int64(len(src))-1,1)
   z:=bytes.Clone(src);z[len(z)-1]^=1;fail(z,sha256.Sum256(z),int64(len(z)),9000,1)
   if out,e:=ReadMiniSEED3Payload(ctx,bytes.NewReader(z),int64(len(z)),r,0,1,9000,1);e==nil||out!=nil{t.Fatal("mutated source released")}
   if out,e:=ReadMiniSEED3Payload(ctx,bytes.NewReader(src),int64(len(src)),r,r.PayloadBytes,1,9000,1);e==nil||out!=nil{t.Fatal("range")}
   c,stop:=context.WithCancel(ctx);stop();if out,e:=ReadMiniSEED3Payload(c,bytes.NewReader(src),int64(len(src)),r,0,1,9000,1);e==nil||out!=nil{t.Fatal("cancel")}
  }
 }
 if len(panel.Rows)!=29||count!=185||total!=129107||samples!=28220{t.Fatal(count,total,samples)}
 t.Logf("actual files=%d records=%d sourceBytes=%d samples=%d selected original payload bytes=%d",len(panel.Rows),count,total,samples,selected)
 fmt.Sprint(count)
}
