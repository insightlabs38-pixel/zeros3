package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing";"strings")
func TestBacklogNativeMiniSEED2Samples4343(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type stats struct{Frames,AvailableDiffs int64;FirstDifference,X0,Xn int32;Forms map[string]int64}
 type row struct{Record,Encoding,Samples,RawBytes int;RawSHA,Mode string;Stats *stats}
 var panel struct{Rows []struct{File,SourceSHA string;Records []row}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4339/out/result.json");must(e);must(json.Unmarshal(b,&panel))
 identity:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 forms:=[9]string{"1x30","2x15","3x10","5x6","6x5","7x4","1x32","2x16","4x8"}
 var count,samples,rawBytes,steimRecords,steimSamples,frames,little,opaque int;var aggregate [9]int64
 for _,f:=range panel.Rows{
  src,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4336_INPUT"),f.File));must(e);h:=identity(f.SourceSHA);if sha256.Sum256(src)!=h{t.Fatal("source")}
  var legacy int64;if f.File=="testdata-no-blockette1000-steim1.mseed2"{legacy=4096}
  v,e:=OpenMiniSEED2Physical(ctx,bytes.NewReader(src),int64(len(src)),h,int64(len(src)),8192,legacy,len(f.Records));must(e)
  for i,q:=range f.Records{r:=v.Records[i]
   if strings.HasPrefix(q.Mode,"external"){
    if r.HasBlockette1000&&r.Encoding!=q.Encoding{t.Fatal("opaque record metadata")};opaque++;continue
   }
   want:=identity(q.RawSHA);raw,s,e:=ReadMiniSEED2ExactSamples(ctx,bytes.NewReader(src),int64(len(src)),r,want,8192,int64(q.RawBytes));must(e)
   if sha256.Sum256(raw)!=want||len(raw)!=q.RawBytes{t.Fatal("exact samples",f.File,i)}
   if q.Stats!=nil{
    z:=q.Stats;expected:=MiniSEED2SampleStats{Frames:z.Frames,AvailableDifferences:z.AvailableDiffs,FirstDifference:z.FirstDifference,X0:z.X0,Xn:z.Xn}
    for j,name:=range forms{expected.Forms[j]=z.Forms[name];aggregate[j]+=s.Forms[j]}
    if s!=expected{t.Fatal("exact grouping",f.File,i,s,expected)}
    steimRecords++;steimSamples+=q.Samples;frames+=int(s.Frames);if r.PayloadOrder==0{little++}
   }else if s!=(MiniSEED2SampleStats{}){t.Fatal("plain stats")}
   count++;samples+=q.Samples;rawBytes+=q.RawBytes
   if f.File=="reference-testdata-steim1-LE.mseed2"&&i==0{
    p:=src[r.Offset+int64(r.DataOffset):r.Offset+r.Size]
    bad:=func(p []byte,order int,n uint16,h [32]byte,mb int64){if out,s,e:=DecodeMiniSEED2ExactSamples(ctx,p,r.Encoding,order,n,h,mb);e==nil||out!=nil||s!=(MiniSEED2SampleStats{}){t.Fatal("invalid accepted")}}
    bad(p,1,r.Samples,want,int64(q.RawBytes));bad(p,0,r.Samples,want,int64(q.RawBytes)-1);bad(p[:len(p)-1],0,r.Samples,want,int64(q.RawBytes))
    wrong:=want;wrong[0]^=1;bad(p,0,r.Samples,wrong,int64(q.RawBytes))
   }
  }
 }
 if count!=180||samples!=30483||rawBytes!=123227||steimRecords!=135||steimSamples!=23076||frames!=1168||little!=8||opaque!=6||aggregate!=([9]int64{9797,2151,57,35,493,435,1270,405,137}){t.Fatal(count,samples,rawBytes,steimRecords,steimSamples,frames,little,opaque,aggregate)}
 t.Logf("180 exact v2 stored-word records, 135 Steim, 23076 exact integers including 8 little-endian records; 6 opaque/legacy separate")
}
