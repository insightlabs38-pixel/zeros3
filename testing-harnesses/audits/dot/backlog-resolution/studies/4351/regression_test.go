package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeMiniSEED3CompactDirectory4351(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var physical struct{Rows []struct{File,SourceSHA string;Records []struct{SID string}}}
 var reference struct{Rows []struct{File,RecordOnlySHA,TripleSHA string;RecordOnly,Triple int}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4326/out/result.json");must(e);must(json.Unmarshal(b,&physical));b,e=os.ReadFile("/tmp/zs-resume/studies/4350/out/result.json");must(e);must(json.Unmarshal(b,&reference))
 if len(physical.Rows)!=29||len(reference.Rows)!=29{t.Fatal("inventory")}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 compact,complete,records:=0,0,0
 for i,f:=range physical.Rows{
  q:=reference.Rows[i];if q.File!=f.File{t.Fatal("order")}
  src,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4325_INPUT"),f.File));must(e);h:=id(f.SourceSHA);if sha256.Sum256(src)!=h{t.Fatal("source")}
  v,e:=OpenMiniSEED3Physical(ctx,bytes.NewReader(src),int64(len(src)),h,int64(len(src)),9000,len(f.Records));must(e);records+=len(v.Records)
  for _,triple:=range []bool{false,true}{
   budget,want:=q.RecordOnly,id(q.RecordOnlySHA);if triple{budget,want=q.Triple,id(q.TripleSHA)}
   dir,e:=EncodeMiniSEED3Directory(ctx,v,triple,int64(budget),len(v.Records));must(e);if len(dir)!=budget||sha256.Sum256(dir)!=want{t.Fatal("independent exact wire",f.File,triple,len(dir),budget)}
   decoded,e:=OpenMiniSEED3Directory(ctx,dir,want,h,int64(len(dir)),int64(len(src)),len(v.Records));must(e)
   if decoded.Subdigests!=triple||decoded.Size!=v.Size||decoded.SourceSHA!=h||len(decoded.Records)!=len(v.Records){t.Fatal("directory")}
   for j,r:=range v.Records{
    expected:=r;if !triple{expected.ExtraSHA=[32]byte{};expected.PayloadSHA=[32]byte{}}
    if decoded.Records[j]!=expected{t.Fatal("geometry")}
    for _,span:=range [][2]int64{{0,r.PayloadBytes},{r.PayloadBytes/2,min(r.PayloadBytes-r.PayloadBytes/2,128)}}{
     got,e:=ReadMiniSEED3DirectoryPayload(ctx,bytes.NewReader(src),int64(len(src)),decoded,j,span[0],span[1],9000,span[1]);must(e)
     if !bytes.Equal(got,src[r.PayloadOffset+span[0]:r.PayloadOffset+span[0]+span[1]]){t.Fatal("exact original selected bytes")}
    }
   }
   if triple{complete+=len(dir)}else{compact+=len(dir)}
   if f.File=="reference-sinusoid-steim2.mseed3"&&!triple{
    bad:=func(d []byte,dh,sh [32]byte,md,ms int64,n int){if p,e:=OpenMiniSEED3Directory(ctx,d,dh,sh,md,ms,n);e==nil||p!=nil{t.Fatal("invalid accepted")}}
    wrong:=want;wrong[0]^=1;bad(dir,wrong,h,int64(len(dir)),int64(len(src)),len(v.Records));bad(dir,want,h,int64(len(dir))-1,int64(len(src)),len(v.Records))
    d:=bytes.Clone(dir);d=append(d,0);bad(d,sha256.Sum256(d),h,int64(len(d)),int64(len(src)),len(v.Records))
    s:=bytes.Clone(src);s[len(s)-1]^=1;if p,e:=ReadMiniSEED3DirectoryPayload(ctx,bytes.NewReader(s),int64(len(s)),decoded,0,0,1,9000,1);e==nil||p!=nil{t.Fatal("mutation released")}
    if p,e:=EncodeMiniSEED3Directory(ctx,v,false,int64(len(dir))-1,len(v.Records));e==nil||p!=nil{t.Fatal("output budget")}
   }
  }
 }
 if records!=185||compact!=12555||complete!=24395{t.Fatal(records,compact,complete)}
 t.Logf("185 actual source records, compact record-only=%dB triple-identity=%dB, selected bytes exact without cached subdigests",compact,complete);fmt.Sprint(records)
}
