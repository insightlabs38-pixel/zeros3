package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestPostgresFreeSpaceRange4819(t *testing.T){
 var m []struct{Stage,SourceSHA string;SourceBytes,HeapPages int64;ZeroSlots int;Ranges []struct{Offset,Count,Physical int64;SHA string}}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/4818/out/reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(p,&m);e!=nil{t.Fatal(e)}
 ctx:=context.Background();var pages,physical int64;queries:=0;for _,a:=range m{p,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4817_ROOT"),a.Stage,"fsm.bin"));if e!=nil{t.Fatal(e)};h:=sha256.Sum256(p);if hex.EncodeToString(h[:])!=a.SourceSHA{t.Fatal("original source")};r:=bytes.NewReader(p);d,e:=BuildPostgresPageDirectory(ctx,r,a.SourceBytes,h,0,a.SourceBytes,100);if e!=nil{t.Fatal(a.Stage,e)}
 for _,q:=range a.Ranges{x,e:=ReadPostgresFreeSpaceRange(ctx,r,d,a.HeapPages,q.Offset,q.Count,q.Physical,q.Count*2);if e!=nil||hex.EncodeToString(x.SHA[:])!=q.SHA||x.PhysicalBytes!=q.Physical{t.Fatal(a.Stage,q,x.SHA,x.PhysicalBytes,e)};if q.Count==a.HeapPages&&x.ZeroSlots!=a.ZeroSlots{t.Fatal("zero hints")};queries++;physical+=x.PhysicalBytes};pages+=a.HeapPages};if pages!=66578||queries!=29{t.Fatal(pages,queries)};t.Logf("actual SQL FSM slots=%d ranges=%d selected physical=%d",pages,queries,physical)
}
