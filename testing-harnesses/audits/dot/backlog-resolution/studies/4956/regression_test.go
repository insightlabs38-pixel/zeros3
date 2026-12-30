package main
import("bytes";"context";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestDuckDBRLE4956(t *testing.T){
 var m struct{Rows []struct{Lane,Profile,File,SourceSHA string;BlockSize int64;Rows []struct{Column,SourceSHA,DecodedSHA,RunsSHA string;Count,PhysicalWidth,RunCount,MaxRun,ZeroRuns int;Block,Offset,Bytes,CountOffset int64;Ranges []struct{Offset,Count int;SHA string}}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4735/out/reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&m);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 ctx:=context.Background();var segments,rows,runs,queries,maxRun int
 for _,q:=range m.Rows{root:=os.Getenv("ZS4717_ROOT");if q.Lane=="forced"{root=os.Getenv("ZS4734_ROOT")};z,e:=os.ReadFile(filepath.Join(root,q.File));if e!=nil{t.Fatal(e)}
 for _,a:=range q.Rows{at:=12288+a.Block*q.BlockSize+8+a.Offset;p:=z[at:at+a.Bytes];r:=bytes.NewReader(p);d,e:=BuildDuckDBRLEDirectory(ctx,r,a.Bytes,id(a.SourceSHA),a.Count,a.PhysicalWidth,1<<20,1000000,1000000);if e!=nil{t.Fatal(e)};receipt:=d.Receipt();if receipt.RunSHA!=id(a.RunsSHA)||receipt.RunCount!=a.RunCount||receipt.MaxRun!=a.MaxRun||receipt.ZeroRuns!=a.ZeroRuns||receipt.CountOffset!=a.CountOffset||receipt.UsedBytes!=a.Bytes{t.Fatal(q.Profile,a.Column,e)};v,e:=ReadDuckDBRLERange(ctx,d,0,a.Count,32<<20);if e!=nil||v.SHA!=id(a.DecodedSHA){t.Fatal("full original bits",q.Profile,a.Column,e)};for _,q:=range a.Ranges{v,e:=ReadDuckDBRLERange(ctx,d,q.Offset,q.Count,int64(q.Count*a.PhysicalWidth));if e!=nil||v.SHA!=id(q.SHA){t.Fatal("selected raw",q.Offset,e)};queries++};if segments==0{
 receipt.Rows=0;receipt.RunSHA=[32]byte{};v.Data[0]^=0xff;original:=bytes.Clone(p);p[8]^=0xff;again,e:=ReadDuckDBRLERange(ctx,d,0,a.Count,32<<20);copy(p,original);if e!=nil||again.SHA!=id(a.DecodedSHA)||d.Receipt().Rows!=a.Count||d.Receipt().RunSHA!=id(a.RunsSHA){t.Fatal("source and receipt ownership",e)}
 };if v,e:=ReadDuckDBRLERange(ctx,d,a.Count+1,0,0);e==nil||v.Data!=nil{t.Fatal("past end")};segments++;rows+=a.Count;runs+=receipt.RunCount;if receipt.MaxRun>maxRun{maxRun=receipt.MaxRun}
 }}
 if segments!=65||rows!=1696653||runs!=203117||queries!=585||maxRun!=65535{t.Fatal("actual totals",segments,rows,runs,queries,maxRun)};t.Logf("actual segments=%d physical rows=%d runs=%d max run=%d selected queries=%d",segments,rows,runs,maxRun,queries)
}
