package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeGRIBProduct4394(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{if s==""{return [32]byte{}};b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 type surf struct{Type int;Scale,Value *int64}
 type item struct{Edition,Centre,SubCentre,Table,LocalTable,Discipline,Category,Parameter,Template,TimeUnit,LevelType,LevelRaw,P1,P2,TimeRange,GeneratingProcess,GridDefinition,ReferenceSignificance,ProductionStatus,ProcessedDataType int;Reference,IntervalEnd [6]int;Forecast int64;Surfaces []surf;Ensemble []int;MissingStatistical uint64;Ranges []GRIBStatisticalRange;GridSHA,MetadataSHA,WireSHA string}
 var panel struct{Rows []struct{File,SourceSHA string;Fields []item}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4393/out/result.json");must(e);must(json.Unmarshal(b,&panel))
 lim:=GRIBPhysicalLimits{SourceBytes:32<<20,MessageBytes:32<<20,ReadBytes:32<<20,VerifyBytes:32<<20,Messages:2048,Sections:20000,Fields:2048}
 n,ed1,ed2,ensembles,ranges:=0,0,0,0,0
 for _,r:=range panel.Rows{
  b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4374_INPUT"),r.File));must(e);if sha256.Sum256(b)!=id(r.SourceSHA){t.Fatal("source")}
  v,e:=OpenGRIBPhysical(ctx,bytes.NewReader(b),int64(len(b)),id(r.SourceSHA),lim);must(e)
  for i,w:=range r.Fields{
   q,e:=v.ProductMetadata(ctx,i,0,100);must(e);if !q.Supported||q.Edition!=w.Edition||q.Centre!=w.Centre||q.SubCentre!=w.SubCentre||q.Table!=w.Table||q.Parameter!=w.Parameter||q.Reference!=w.Reference||q.TimeUnit!=w.TimeUnit||q.GeneratingProcess!=w.GeneratingProcess||q.GridSHA!=id(w.GridSHA)||q.ProductSHA!=id(w.MetadataSHA)||q.MessageSHA!=id(w.WireSHA){t.Fatal("identity",r.File,i,q,w)}
   if q.Edition==1{
    if q.LevelType!=w.LevelType||q.LevelRaw!=w.LevelRaw||q.P1!=w.P1||q.P2!=w.P2||q.TimeRange!=w.TimeRange||q.GridDefinition!=w.GridDefinition||q.Template!=-1{t.Fatal("legacy raw metadata",r.File,i)};ed1++
   }else{
    if q.LocalTable!=w.LocalTable||q.Discipline!=w.Discipline||q.Category!=w.Category||q.Template!=w.Template||q.Forecast!=w.Forecast||q.ReferenceSignificance!=w.ReferenceSignificance||q.ProductionStatus!=w.ProductionStatus||q.ProcessedDataType!=w.ProcessedDataType||len(q.Surfaces)!=len(w.Surfaces)||len(q.Ensemble)!=len(w.Ensemble)||q.IntervalEnd!=w.IntervalEnd||q.MissingStatistical!=w.MissingStatistical||len(q.Ranges)!=len(w.Ranges){t.Fatal("product",r.File,i,q,w)}
    for j,a:=range q.Surfaces{b:=w.Surfaces[j];if a.Type!=b.Type||a.ScalePresent!=(b.Scale!=nil)||a.ValuePresent!=(b.Value!=nil)||b.Scale!=nil&&a.Scale!=*b.Scale||b.Value!=nil&&a.Value!=*b.Value{t.Fatal("surface",r.File,i,j)}}
    for j,x:=range q.Ensemble{if x!=w.Ensemble[j]{t.Fatal("ensemble")}};if len(q.Ensemble)>0{ensembles++}
    for j,x:=range q.Ranges{if x!=w.Ranges[j]{t.Fatal("range",x,w.Ranges[j])};ranges++};if len(q.Ranges)>0{if a,e:=v.ProductMetadata(ctx,i,0,0);e==nil||a.Supported{t.Fatal("range budget")}}
    ed2++
   }
   n++
  }
  must(v.Close());if a,e:=v.ProductMetadata(ctx,0,0,100);e==nil||a.Supported{t.Fatal("closed")}
 }
 if n!=732||ed1!=638||ed2!=94||ensembles!=1||ranges<4{t.Fatal("coverage",n,ed1,ed2,ensembles,ranges)}
 // Unknown product template remains physically exact but no invented semantics.
 raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4374_INPUT"),"alternate-scanning.grib"));must(e);v,e:=OpenGRIBPhysical(ctx,bytes.NewReader(raw),int64(len(raw)),sha256.Sum256(raw),lim);must(e)
 m:=v.Messages()[0];off:=m.Fields[0].Product;raw[off+7]=0xff;raw[off+8]=0xfe
 u,e:=OpenGRIBPhysical(ctx,bytes.NewReader(raw),int64(len(raw)),sha256.Sum256(raw),lim);must(e);q,e:=u.ProductMetadata(ctx,0,0,0);must(e);if q.Supported||q.Template!=65534||q.ProductSHA==([32]byte{}){t.Fatal("unknown template identity")}
 t.Logf("actual typed GRIB product metadata fields=%d edition1=%d edition2=%d ensemble=%d statistical ranges=%d",n,ed1,ed2,ensembles,ranges)
}
