package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeDICOMRLE4302(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type frame struct{Frame,WireOffset,WireBytes,RawBytes int;WireSHA,RawSHA string;Stats map[string]int}
 type fixture struct{File,SourceSHA string;Rows,Cols,Samples,Width int;Frames []frame;Dir string}
 var files []fixture
 for _,p:=range []struct{file,dir string}{{"studies/4300/out/result.json",filepath.Join(os.Getenv("ZS4296_INPUT"),"vendor/pydicom/data/test_files")},{"studies/4301/out/result.json",os.Getenv("ZS4301_INPUT")}}{b,e:=os.ReadFile("/tmp/zs-resume/"+p.file);must(e);var x []fixture;must(json.Unmarshal(b,&x));for i:=range x{x[i].Dir=p.dir};files=append(files,x...)}
 var sum DICOMRLEStats;count,rawBytes,wireBytes:=0,0,0
 var control []byte;var f0 fixture;var q0 frame
 for _,f:=range files{src,e:=os.ReadFile(filepath.Join(f.Dir,f.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(src))!=f.SourceSHA{t.Fatal("source")}
  for _,q:=range f.Frames{z:=src[q.WireOffset:q.WireOffset+q.WireBytes];if fmt.Sprintf("%x",sha256.Sum256(z))!=q.WireSHA{t.Fatal("wire")};b,e:=hex.DecodeString(q.RawSHA);must(e);var expected [32]byte;copy(expected[:],b)
   a,st,e:=DecodeExactDICOMRLE(ctx,z,f.Rows,f.Cols,f.Samples,f.Width,expected,int64(q.RawBytes),int64(q.WireBytes));must(e);if sha256.Sum256(a)!=expected||len(a)!=q.RawBytes{t.Fatal("raw output")}
   if q.Stats!=nil&&(st.LiteralRuns!=q.Stats["literal"]||st.RepeatRuns!=q.Stats["repeat"]||st.NoOps!=q.Stats["noop"]||st.OddSegmentOffsets!=q.Stats["oddSegmentOffset"]||st.CrossRowRuns!=q.Stats["crossRow"]||st.PaddingBytes!=q.Stats["pad"]){t.Fatal("compatibility annotations",f.File,q.Frame,st,q.Stats)}
   sum.Segments+=st.Segments;sum.LiteralRuns+=st.LiteralRuns;sum.RepeatRuns+=st.RepeatRuns;sum.NoOps+=st.NoOps;sum.OddSegmentOffsets+=st.OddSegmentOffsets;sum.CrossRowRuns+=st.CrossRowRuns;sum.PaddingBytes+=st.PaddingBytes
   count++;rawBytes+=q.RawBytes;wireBytes+=q.WireBytes
   if f.File=="rle-controlled.dcm"&&q.Frame==0{control=append([]byte(nil),z...);f0=f;q0=q}
  }
 }
 if len(files)!=10||count!=29||rawBytes!=644628||sum.Segments!=132||sum.OddSegmentOffsets!=10||sum.CrossRowRuns!=1||sum.NoOps!=1{t.Fatal("inventory",count,rawBytes,sum)}
 b,e:=hex.DecodeString(q0.RawSHA);must(e);var expected [32]byte;copy(expected[:],b)
 bad:=func(z []byte,rows,cols,samples,width int,d [32]byte,raw,wire int64){a,st,e:=DecodeExactDICOMRLE(ctx,z,rows,cols,samples,width,d,raw,wire);if e==nil||a!=nil||st!=(DICOMRLEStats{}){t.Fatal("invalid accepted")}}
 for i:=0;i<len(control);i++{bad(control[:i],f0.Rows,f0.Cols,f0.Samples,f0.Width,expected,int64(q0.RawBytes),int64(q0.WireBytes))}
 for _,i:=range []int{0,4,8,64}{z:=append([]byte(nil),control...);z[i]^=128;bad(z,f0.Rows,f0.Cols,f0.Samples,f0.Width,expected,int64(q0.RawBytes),int64(q0.WireBytes))}
 bad(control,f0.Rows,f0.Cols,f0.Samples,f0.Width,expected,int64(q0.RawBytes)-1,int64(q0.WireBytes))
 bad(control,f0.Rows,f0.Cols,f0.Samples,f0.Width,expected,int64(q0.RawBytes),int64(q0.WireBytes)-1)
 wrong:=expected;wrong[0]^=1;bad(control,f0.Rows,f0.Cols,f0.Samples,f0.Width,wrong,int64(q0.RawBytes),int64(q0.WireBytes))
 canceled,stop:=context.WithCancel(ctx);stop();if a,st,e:=DecodeExactDICOMRLE(canceled,control,f0.Rows,f0.Cols,f0.Samples,f0.Width,expected,int64(q0.RawBytes),int64(q0.WireBytes));e==nil||a!=nil||st!=(DICOMRLEStats{}){t.Fatal("cancel")}
 t.Logf("actual DICOM RLE sources=%d frames=%d raw=%d wire=%d stats=%+v",len(files),count,rawBytes,wireBytes,sum)
}
