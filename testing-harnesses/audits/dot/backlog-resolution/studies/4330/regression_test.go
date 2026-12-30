package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeMiniSEED3Samples4330(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type steim struct{Forms map[string]int64;FirstDifference,X0,Xn int32;AvailableDiffs,Frames int64}
 type row struct{Record int;Encoding uint8;Samples uint32;StoredWordSHA string;StoredWordBytes int64;Stats *steim}
 var panel struct{Rows []struct{File,SourceSHA string;Records []row}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4328/out/result.json");must(e);must(json.Unmarshal(b,&panel))
 identity:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var d [32]byte;copy(d[:],b);return d}
 total,samples,steimRecords,steimSamples,frames:=0,int64(0),0,int64(0),int64(0)
 forms:=[9]string{"1x30","2x15","3x10","5x6","6x5","7x4","1x32","2x16","4x8"};var aggregate [9]int64
 for _,f:=range panel.Rows{
  src,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4325_INPUT"),f.File));must(e);sha:=identity(f.SourceSHA);if sha256.Sum256(src)!=sha{t.Fatal("source")}
  v,e:=OpenMiniSEED3Physical(ctx,bytes.NewReader(src),int64(len(src)),sha,int64(len(src)),9000,len(f.Records));must(e)
  for i,q:=range f.Records{
   r:=v.Records[i];if q.Record!=i||q.Encoding!=r.Encoding||q.Samples!=r.Samples{t.Fatal("record")}
   want:=identity(q.StoredWordSHA);raw,st,e:=ReadMiniSEED3ExactSamples(ctx,bytes.NewReader(src),int64(len(src)),r,want,9000,q.StoredWordBytes);must(e)
   if int64(len(raw))!=q.StoredWordBytes||sha256.Sum256(raw)!=want{t.Fatal("stored sample identity")}
   if q.Stats!=nil{
    s:=q.Stats;expected:=MiniSEED3SampleStats{Frames:s.Frames,AvailableDifferences:s.AvailableDiffs,FirstDifference:s.FirstDifference,X0:s.X0,Xn:s.Xn}
    for j,name:=range forms{expected.Forms[j]=s.Forms[name];aggregate[j]+=st.Forms[j]}
    if st!=expected{t.Fatalf("%s/%d got %+v want %+v",f.File,i,st,expected)}
    steimRecords++;steimSamples+=int64(q.Samples);frames+=st.Frames
   }else if st!=(MiniSEED3SampleStats{}){t.Fatal("plain stats")}
   total++;samples+=int64(q.Samples)
   if f.File=="reference-sinusoid-steim2.mseed3"{
    z:=src[r.PayloadOffset:r.PayloadOffset+r.PayloadBytes]
    bad:=func(b []byte,encoding uint8,n uint32,h [32]byte,max int64){p,s,e:=DecodeMiniSEED3ExactSamples(ctx,b,encoding,n,h,max);if e==nil||p!=nil||s!=(MiniSEED3SampleStats{}){t.Fatal("invalid admitted")}}
    bad(z[:len(z)-1],r.Encoding,r.Samples,want,q.StoredWordBytes)
    wrong:=want;wrong[0]^=1;bad(z,r.Encoding,r.Samples,wrong,q.StoredWordBytes)
    bad(z,r.Encoding,r.Samples,want,q.StoredWordBytes-1);bad(z,255,r.Samples,want,q.StoredWordBytes)
    b:=bytes.Clone(z);b[8]^=0x80;bad(b,r.Encoding,r.Samples,want,q.StoredWordBytes)
    canceled,stop:=context.WithCancel(ctx);stop();if p,s,e:=DecodeMiniSEED3ExactSamples(canceled,z,r.Encoding,r.Samples,want,q.StoredWordBytes);e==nil||p!=nil||s!=(MiniSEED3SampleStats{}){t.Fatal("cancel")}
   }
  }
 }
 if total!=185||samples!=28220||steimRecords!=132||steimSamples!=19093||frames!=1042||aggregate!=([9]int64{10608,2307,99,35,21,7,1524,486,182}){t.Fatal(total,samples,steimRecords,steimSamples,frames,aggregate)}
 t.Logf("185 actual source records; 132 Steim records, 19093 exact signed words, 1042 frames, all nine word forms %v",aggregate)
 fmt.Sprint(total)
}
