package main
import("bytes";"context";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestDuckDBRLE4736(t *testing.T){
 var m struct{Rows []struct{Lane,Profile,File,SourceSHA string;BlockSize int64;Rows []struct{Column,SourceSHA,DecodedSHA,RunsSHA string;Count,PhysicalWidth,RunCount,MaxRun,ZeroRuns int;Block,Offset,Bytes,CountOffset int64;Ranges []struct{Offset,Count int;SHA string}}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4735/out/reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&m);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 ctx:=context.Background();var segments,rows,runs,queries,maxRun int
 for _,q:=range m.Rows{root:=os.Getenv("ZS4717_ROOT");if q.Lane=="forced"{root=os.Getenv("ZS4734_ROOT")};z,e:=os.ReadFile(filepath.Join(root,q.File));if e!=nil{t.Fatal(e)}
 for _,a:=range q.Rows{at:=12288+a.Block*q.BlockSize+8+a.Offset;p:=z[at:at+a.Bytes];r:=bytes.NewReader(p);d,e:=BuildDuckDBRLEDirectory(ctx,r,a.Bytes,id(a.SourceSHA),a.Count,a.PhysicalWidth,1<<20,1000000,1000000);if e!=nil||d.RunSHA!=id(a.RunsSHA)||len(d.Ends)!=a.RunCount||d.MaxRun!=a.MaxRun||d.ZeroRuns!=a.ZeroRuns||d.CountOffset!=a.CountOffset||d.UsedBytes!=a.Bytes{t.Fatal(q.Profile,a.Column,e)};v,e:=ReadDuckDBRLERange(ctx,d,0,a.Count,32<<20);if e!=nil||v.SHA!=id(a.DecodedSHA){t.Fatal("full original bits",q.Profile,a.Column,e)};for _,q:=range a.Ranges{v,e:=ReadDuckDBRLERange(ctx,d,q.Offset,q.Count,int64(q.Count*a.PhysicalWidth));if e!=nil||v.SHA!=id(q.SHA){t.Fatal("selected raw",q.Offset,e)};queries++};if v,e:=ReadDuckDBRLERange(ctx,d,a.Count+1,0,0);e==nil||v.Data!=nil{t.Fatal("past end")};segments++;rows+=a.Count;runs+=len(d.Ends);if d.MaxRun>maxRun{maxRun=d.MaxRun}
 }}
 if segments!=65||rows!=1696653||runs!=203117||queries!=585||maxRun!=65535{t.Fatal("actual totals",segments,rows,runs,queries,maxRun)};t.Logf("actual segments=%d physical rows=%d runs=%d max run=%d selected queries=%d",segments,rows,runs,maxRun,queries)
}
