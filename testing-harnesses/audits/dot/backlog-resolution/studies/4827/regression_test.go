package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestPostgresRelationMap4827(t *testing.T){
 var m []struct{Stage,Scope,SourceSHA string;SourceBytes int64;Database,CRC uint32;Entries []PostgresMappedRelation};p,e:=os.ReadFile("/tmp/zs-resume/studies/4826/out/reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(p,&m);e!=nil{t.Fatal(e)};entries:=0
 for _,a:=range m{p,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4825_ROOT"),a.Stage,a.Scope+".bin"));if e!=nil{t.Fatal(e)};h:=sha256.Sum256(p);if hex.EncodeToString(h[:])!=a.SourceSHA{t.Fatal("original source")};d,e:=ReadPostgresRelationMap(context.Background(),bytes.NewReader(p),a.SourceBytes,h,a.Database,a.SourceBytes);if e!=nil||d.CRC!=a.CRC||len(d.Entries)!=len(a.Entries){t.Fatal(a.Stage,e)};for j,x:=range a.Entries{if d.Entries[j]!=x{t.Fatal("wire order")};got,ok:=ResolvePostgresMappedRelation(d,a.Database,x.OID);if !ok||got!=x{t.Fatal("lookup")};if _,ok=ResolvePostgresMappedRelation(d,a.Database+1,x.OID);ok{t.Fatal("scope")};entries++}}
 if len(m)!=6||entries!=201{t.Fatal(len(m),entries)};t.Logf("actual original relmap files=%d mappings=%d local and shared remaps",len(m),entries)
}
