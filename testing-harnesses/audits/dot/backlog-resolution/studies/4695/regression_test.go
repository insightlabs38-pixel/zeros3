package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestLMDB09ValueRange4695(t *testing.T){
 var m struct{Rows []struct{Profile,SourceSHA string;Queries,LogicalBytes,WholeExtentInput,SelectedPageInput int64;Ranges []struct{Key,SHA string;Offset,Bytes,Page,Span,First,Last,LookupBytes,SelectedBytes int64}}}
 var archives []struct{Profile,Path string;SourceBytes int64}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4694/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&m);e!=nil{t.Fatal(e)};b,e=os.ReadFile("/tmp/zs-resume/studies/4689/out/archives.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&archives);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{v,e:=hex.DecodeString(s);if e!=nil||len(v)!=32{t.Fatal("digest")};return [32]byte(v)}
 ctx:=context.Background();var queries,physical,logical,baseline int64
 for i,q:=range m.Rows{if q.Profile!=archives[i].Profile{t.Fatal("source order")};z,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4689_BASE"),archives[i].Path));if e!=nil{t.Fatal(e)};v,e:=OpenLMDB09LookupView(ctx,bytes.NewReader(z),archives[i].SourceBytes,id(q.SourceSHA),archives[i].SourceBytes,16<<20,2<<20,5000,50000,32);if e!=nil{t.Fatal(e)}
 var gotBytes int64
 for _,p:=range q.Ranges{k,e:=hex.DecodeString(p.Key);if e!=nil{t.Fatal(e)};a,e:=v.ReadValueRange(ctx,"objects",k,p.Offset,p.Bytes,p.LookupBytes+p.SelectedBytes,p.Bytes,32);if e!=nil||!a.Found||a.Count!=1||a.LogicalBytes!=p.Bytes||a.PhysicalBytes!=p.LookupBytes+p.SelectedBytes||sha256.Sum256(a.Values[0])!=id(p.SHA){t.Fatal(q.Profile,p.Key,p.Offset,a.PhysicalBytes,e)};queries++;logical+=a.LogicalBytes;physical+=a.PhysicalBytes;gotBytes+=a.PhysicalBytes}
 if gotBytes!=q.SelectedPageInput{t.Fatal("range byte total")};baseline+=q.WholeExtentInput
 p:=q.Ranges[0];k,_:=hex.DecodeString(p.Key);ix:=p.Page*4096+16;z[ix]^=1;if a,e:=v.ReadValueRange(ctx,"objects",k,p.Offset,p.Bytes,1<<20,1<<20,32);e==nil||a.Found{t.Fatal("selected page mutation")};z[ix]^=1
 if a,e:=v.ReadValueRange(ctx,"objects",k,-1,0,1<<20,1<<20,32);e==nil||a.Found{t.Fatal("negative range")};if a,e:=v.ReadValueRange(ctx,"objects",k,1<<40,0,1<<20,1<<20,32);e==nil||a.Found{t.Fatal("past EOF")};if a,e:=v.ReadValueRange(ctx,"objects",k,p.Offset,p.Bytes,p.LookupBytes+p.SelectedBytes-1,p.Bytes,32);e==nil||a.Found{t.Fatal("physical budget")}
 }
 if queries!=2560||logical!=149504||physical!=31490048||baseline!=52428800{t.Fatal("range oracle totals",queries,logical,physical,baseline)};t.Logf("actual ranges=%d logical=%d selected source bytes=%d previous full extent=%d",queries,logical,physical,baseline)
}
