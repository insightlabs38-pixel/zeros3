package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestLMDB09StreamDirectory4697(t *testing.T){
 type db struct{Pad uint32;Flags,Depth uint16;Branch,Leaf,Overflow,Entries,Root uint64}
 var m struct{Rows []struct{Profile,SourceSHA string;SourceBytes int64;PageBytes uint32;Metas []struct{Page,Mapsize,Last,Txnid uint64;SHA string;Free,Main db};Current,ReachablePages,FreePages,InlineDupSubpages uint64;Named map[string]db;DBs []struct{Name,SHA string;Count,LogicalBytes uint64};Pages []struct{Pg,Span,Logical uint64;Kind,SHA string;Items int}}}
 var archives []struct{Profile,Path string}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4690/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&m);e!=nil{t.Fatal(e)};b,e=os.ReadFile("/tmp/zs-resume/studies/4689/out/archives.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&archives);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{z,e:=hex.DecodeString(s);if e!=nil||len(z)!=32{t.Fatal("digest")};return [32]byte(z)}
 cv:=func(a db)LMDB09DB{return LMDB09DB{a.Pad,a.Flags,a.Depth,a.Branch,a.Leaf,a.Overflow,a.Entries,a.Root}}
 ctx:=context.Background();var pages,free,dup uint64;for i,q:=range m.Rows{if archives[i].Profile!=q.Profile{t.Fatal("source ordering")};z,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4689_BASE"),archives[i].Path));if e!=nil{t.Fatal(e)};v,e:=BuildLMDB09Directory(ctx,bytes.NewReader(z),q.SourceBytes,id(q.SourceSHA),q.SourceBytes,16<<20,2<<20,5000,50000,32);if e!=nil||v.SourceSHA!=id(q.SourceSHA)||v.PageBytes!=q.PageBytes||v.Current!=q.Current||v.ReachablePages!=q.ReachablePages||v.FreePages!=q.FreePages||v.InlineDupSubpages!=q.InlineDupSubpages||len(v.Pages)!=len(q.Pages)||len(v.Metas)!=len(q.Metas)||len(v.Named)!=len(q.Named)||len(v.DBs)!=len(q.DBs){t.Fatal(q.Profile,e)}
 for j,a:=range q.Metas{b:=v.Metas[j];if b.Page!=a.Page||b.MapSize!=a.Mapsize||b.Last!=a.Last||b.TxnID!=a.Txnid||b.SHA!=id(a.SHA)||b.Free!=cv(a.Free)||b.Main!=cv(a.Main){t.Fatal("meta receipt")}}
 for _,a:=range v.Named{b,ok:=q.Named[a.Name];if !ok||a.DB!=cv(b){t.Fatal("named DB receipt")}}
 for _,a:=range q.DBs{found:=false;for _,b:=range v.DBs{if b.Name==a.Name{found=true;if b.Count!=a.Count||b.LogicalBytes!=a.LogicalBytes||b.SHA!=id(a.SHA){t.Fatal("logical ordered DB",a.Name)}}};if !found{t.Fatal("missing DB")}}
 pmap:=map[uint64]LMDB09Page{};for _,a:=range v.Pages{pmap[a.Page]=a};for _,a:=range q.Pages{b,ok:=pmap[a.Pg];if !ok||b.Kind!=a.Kind||b.Span!=a.Span||b.Logical!=a.Logical||b.Items!=a.Items||b.SHA!=id(a.SHA){t.Fatal("page receipt",a.Pg)}}
 if p,e:=BuildLMDB09Directory(ctx,bytes.NewReader(z),q.SourceBytes,id(q.SourceSHA),q.SourceBytes,16<<20,2<<20,2,50000,32);e==nil||p!=nil{t.Fatal("page budget")};changed:=append([]byte(nil),z...);changed[int(q.Current)*4096+20]^=1;if p,e:=BuildLMDB09Directory(ctx,bytes.NewReader(changed),q.SourceBytes,sha256.Sum256(changed),q.SourceBytes,16<<20,2<<20,5000,50000,32);e==nil||p!=nil{t.Fatal("meta version profile")}
 pages+=v.ReachablePages;free+=v.FreePages;dup+=v.InlineDupSubpages
 };t.Logf("actual LMDB original/copy profiles=%d exact reachable pages=%d free=%d inline duplicate subpages=%d current ordered DB logical hashes exact",len(m.Rows),pages,free,dup)
}
func TestLMDB09ReceiptOrder4697(t *testing.T){
 var archives []struct{Profile,Path,SourceSHA string;SourceBytes int64};b,e:=os.ReadFile("/tmp/zs-resume/studies/4689/out/archives.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&archives);e!=nil{t.Fatal(e)}
 type row struct{Profile string;Pages []uint64};out:=[]row{}
 for _,q:=range archives{id,e:=hex.DecodeString(q.SourceSHA);if e!=nil{t.Fatal(e)};f,e:=os.Open(filepath.Join(os.Getenv("ZS4689_BASE"),q.Path));if e!=nil{t.Fatal(e)};d,e:=BuildLMDB09Directory(context.Background(),f,q.SourceBytes,[32]byte(id),q.SourceBytes,16<<20,2<<20,5000,50000,32);f.Close();if e!=nil{t.Fatal(e)};r:=row{Profile:q.Profile};for _,p:=range d.Pages{r.Pages=append(r.Pages,p.Page)};out=append(out,r)}
 b,e=json.Marshal(out);if e!=nil{t.Fatal(e)};if os.Getenv("ZS4697_RECORD")=="1"{if e=os.WriteFile("/tmp/zs-resume/studies/4697/out/incumbent-order.json",b,0644);e!=nil{t.Fatal(e)};return};want,e:=os.ReadFile("/tmp/zs-resume/studies/4697/out/incumbent-order.json");if e!=nil||string(b)!=string(want){t.Fatal("incumbent receipt order differs",e)}
}
