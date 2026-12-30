package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestLMDB09PointView4693(t *testing.T){
 var m struct{Rows []struct{Profile,SourceSHA string;DBs []struct{Name string;Points []struct{Key,ValueDigest string;Found bool;ValueCount int;Values []struct{Index,Bytes int;SHA string;Ranges []struct{Offset,Bytes int;SHA string}}}}}}
 var archives []struct{Profile,Path string;SourceBytes int64}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/4692/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(p,&m);e!=nil{t.Fatal(e)};p,e=os.ReadFile("/tmp/zs-resume/studies/4689/out/archives.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(p,&archives);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{z,e:=hex.DecodeString(s);if e!=nil||len(z)!=32{t.Fatal("digest")};return [32]byte(z)}
 ctx:=context.Background();var queried,found,values,selected int;var physical,logical int64
 for i,q:=range m.Rows{if q.Profile!=archives[i].Profile{t.Fatal("source ordering")};z,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4689_BASE"),archives[i].Path));if e!=nil{t.Fatal(e)};v,e:=OpenLMDB09LookupView(ctx,bytes.NewReader(z),archives[i].SourceBytes,id(q.SourceSHA),archives[i].SourceBytes,16<<20,2<<20,5000,50000,32);if e!=nil{t.Fatal(e)}
 for _,d:=range q.DBs{for _,p:=range d.Points{k,e:=hex.DecodeString(p.Key);if e!=nil{t.Fatal(e)};a,e:=v.ReadPoint(ctx,d.Name,k,2<<20,1<<20,1000,32);if e!=nil||a.Found!=p.Found||a.Count!=p.ValueCount||a.SHA!=id(p.ValueDigest){t.Fatal(q.Profile,d.Name,p.Key,e)};queried++;if a.Found{found++};values+=a.Count;physical+=a.PhysicalBytes;logical+=a.LogicalBytes
 for _,x:=range p.Values{data:=a.Values[x.Index];if len(data)!=x.Bytes||sha256.Sum256(data)!=id(x.SHA){t.Fatal("selected duplicate value")};selected++;for _,r:=range x.Ranges{if sha256.Sum256(data[r.Offset:r.Offset+r.Bytes])!=id(r.SHA){t.Fatal("selected range")}}}
 }}
 if a,e:=v.ReadPoint(ctx,"objects",[]byte("obj/000001"),1,1<<20,1000,32);e==nil||a.Found{t.Fatal("physical budget")}
 };if queried!=592||found!=552||values!=11676||selected!=872{t.Fatal("oracle counts")};t.Logf("actual LMDB point queries=%d found=%d duplicate and normal values=%d selected=%d logical bytes=%d verified source bytes=%d",queried,found,values,selected,logical,physical)
}
