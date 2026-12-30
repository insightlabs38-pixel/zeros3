package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"testing")
func TestPgvectorZarrNative4906(t *testing.T){
 var m struct{SourceSHA string;Arrays []struct{Name,DType,SHA string;Shape []int64;Bytes int64;Queries []struct{Offset,Count int64;SHA string}};Files []struct{File,SourceSHA string;SourceBytes int64}}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/4905/out/source.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(p,&m);e!=nil{t.Fatal(e)};root:=os.Getenv("ZS4905_ROOT");s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();ctx:=context.Background();c,e:=s.ArrayImportDir(ctx,root,"","");if e!=nil{t.Fatal(e)};if c.Tree==""||c.Generation==0{t.Fatal(c)}
 check,e:=s.ArrayCheck(c.Tree,c.Generation,"",true);if e!=nil||check.Damaged!=0{t.Fatal(check,e)};digests:=map[string]string{};for _,x:=range check.Arrays{if x.Opaque!=""||len(x.Problems)>0{t.Fatal(x)};digests[x.Path]=x.Digest};queries:=0;var logical int64
 for _,a:=range m.Arrays{if digests[a.Name]!=a.SHA&&digests["/"+a.Name]!=a.SHA{t.Fatal("native complete array digest",a.Name,digests[a.Name])};for _,q:=range a.Queries{region:=fmt.Sprintf("%d:%d",q.Offset,q.Offset+q.Count);v,_,e:=s.ArrayRead(c.Tree,c.Generation,a.Name,region,false);h:=sha256.Sum256(v);if e!=nil||hex.EncodeToString(h[:])!=q.SHA{t.Fatal(a.Name,region,e,hex.EncodeToString(h[:]))};queries++};logical+=a.Bytes}
 t.Logf("actual pgvector-derived Zarr v3 arrays=%d selections=%d original element bytes=%d stored files=%d generation=%d",len(m.Arrays),queries,logical,len(m.Files),c.Generation)
}
