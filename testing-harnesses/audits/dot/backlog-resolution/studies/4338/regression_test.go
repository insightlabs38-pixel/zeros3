package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"math";"testing")
func TestBacklogNativeMiniSEED2Physical4338(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type block struct{Type,Offset,Next uint16;Span int64;SHA string}
 type record struct{HeaderOrder,RecordSHA,PayloadSHA,SID,Status string;RecordLen,Encoding,PayloadOrder,FrameCount *int;Offset,Size,PayloadBytes int64;Year,Doy,Fraction,Samples,DataOffset uint16;Hour,Minute,Second,Activity,ClockIO,Quality uint8;Factor,Multiplier int16;Correction int32;Micro int8;Rate float64;EpochNS *int64;Blockettes []block}
 var panel struct{Rows []struct{File,SourceSHA string;Size int64;Records []record}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4337/out/result.json");must(e);must(json.Unmarshal(b,&panel));identity:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 records,legacyCount,leCount,sourceBytes:=0,0,0,int64(0)
 for _,f:=range panel.Rows{
  src,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4336_INPUT"),f.File));must(e);h:=identity(f.SourceSHA);if sha256.Sum256(src)!=h||int64(len(src))!=f.Size{t.Fatal("source")}
  var legacy int64;if f.File=="testdata-no-blockette1000-steim1.mseed2"{legacy=4096}
  v,e:=OpenMiniSEED2Physical(ctx,bytes.NewReader(src),int64(len(src)),h,int64(len(src)),8192,legacy,len(f.Records));must(e)
  if len(v.Records)!=len(f.Records){t.Fatal("count",f.File)}
  for i,q:=range f.Records{
   r:=v.Records[i];get:=func(p *int)int{if p==nil{return -1};return *p}
   if r.Offset!=q.Offset||r.Size!=q.Size||r.PayloadBytes!=q.PayloadBytes||r.RecordSHA!=identity(q.RecordSHA)||r.PayloadSHA!=identity(q.PayloadSHA)||r.HeaderLittle!=(q.HeaderOrder=="<")||r.HasBlockette1000!=(q.RecordLen!=nil)||r.Encoding!=get(q.Encoding)||r.PayloadOrder!=get(q.PayloadOrder)||r.SID!=q.SID||r.Year!=q.Year||r.DayOfYear!=q.Doy||r.Fraction!=q.Fraction||r.Samples!=q.Samples||r.DataOffset!=q.DataOffset||r.Hour!=q.Hour||r.Minute!=q.Minute||r.Second!=q.Second||r.Activity!=q.Activity||r.ClockIO!=q.ClockIO||r.Quality!=q.Quality||r.Factor!=q.Factor||r.Multiplier!=q.Multiplier||r.Correction!=q.Correction||r.Micro!=q.Micro||r.FrameCount!=get(q.FrameCount)||r.RateBits!=math.Float64bits(q.Rate)||r.HasNominalStart!=(q.EpochNS!=nil)||len(r.Blockettes)!=len(q.Blockettes){t.Fatalf("%s/%d original physical mismatch got %+v wanted %+v",f.File,i,r,q)}
   if q.EpochNS!=nil&&r.StartSeconds*1000000000+int64(r.StartNanoseconds)!=*q.EpochNS{t.Fatal("timing correction",f.File,i)}
   for j,x:=range q.Blockettes{if r.Blockettes[j]!=(MiniSEED2Blockette{x.Type,x.Offset,x.Next,x.Span,identity(x.SHA)}){t.Fatal("blockette")}}
   got,e:=ReadMiniSEED2Payload(ctx,bytes.NewReader(src),int64(len(src)),r,0,r.PayloadBytes,8192,r.PayloadBytes);must(e)
   if r.PayloadBytes>0&&!bytes.Equal(got,src[r.Offset+int64(r.DataOffset):r.Offset+r.Size])||sha256.Sum256(got)!=r.PayloadSHA{t.Fatal("physical payload")}
   count:=min(int64(129),r.PayloadBytes);got,e=ReadMiniSEED2Payload(ctx,bytes.NewReader(src),int64(len(src)),r,r.PayloadBytes-count,count,8192,count);must(e);if count>0&&!bytes.Equal(got,src[r.Offset+r.Size-count:r.Offset+r.Size]){t.Fatal("selected bytes")}
   if !r.HasBlockette1000{legacyCount++};if r.HeaderLittle{leCount++};records++
  }
  if legacy!=0{if p,e:=OpenMiniSEED2Physical(ctx,bytes.NewReader(src),int64(len(src)),h,int64(len(src)),8192,0,len(f.Records));e==nil||p!=nil{t.Fatal("inferred missing record extent")}}
  if f.File=="reference-testdata-steim2.mseed2"{
   r:=v.Records[0];z:=bytes.Clone(src);z[r.Offset+r.Size-1]^=1
   if p,e:=ReadMiniSEED2Payload(ctx,bytes.NewReader(z),int64(len(z)),r,0,1,8192,1);e==nil||p!=nil{t.Fatal("unverified mutation")}
   wrong:=h;wrong[0]^=1;if p,e:=OpenMiniSEED2Physical(ctx,bytes.NewReader(src),int64(len(src)),wrong,int64(len(src)),8192,0,len(f.Records));e==nil||p!=nil{t.Fatal("identity")}
   if p,e:=OpenMiniSEED2Physical(ctx,bytes.NewReader(src),int64(len(src)),h,int64(len(src)),64,0,len(f.Records));e==nil||p!=nil{t.Fatal("record budget")}
  }
  sourceBytes+=f.Size
 }
 if len(panel.Rows)!=26||records!=186||sourceBytes!=150912||legacyCount!=2||leCount!=8{t.Fatal(records,sourceBytes,legacyCount,leCount)}
 t.Logf("26 exact original miniSEED2 sources, 186 records, %d bytes, %d explicit legacy and %d little-endian headers",sourceBytes,legacyCount,leCount);fmt.Sprint(records)
}
