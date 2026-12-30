package main
import("bytes";"context";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestLMDB09NamedReverse4699(t *testing.T){
 var m struct{SourceSHA string;SourceBytes int64;Rows []struct{Name,OrderedSHA string;Entries uint64;Points []struct{Key,SHA string;Found bool;Count int}}};b,e:=os.ReadFile("/tmp/zs-resume/studies/4698/out/reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&m);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{x,e:=hex.DecodeString(s);if e!=nil{t.Fatal(e)};return [32]byte(x)}
 z,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4698_ROOT"),"data.mdb"));if e!=nil{t.Fatal(e)};ctx:=context.Background();v,e:=OpenLMDB09LookupView(ctx,bytes.NewReader(z),m.SourceBytes,id(m.SourceSHA),m.SourceBytes,1<<20,1<<20,1000,10000,32);if e!=nil{t.Fatal(e)}
 var queries,found,values int
 for _,r:=range m.Rows{matched:=false;for _,d:=range v.directory.DBs{if d.Primary!=(r.Name==""){continue};if !d.Primary&&d.Name!=r.Name{continue};if matched||d.Count!=r.Entries||d.SHA!=id(r.OrderedSHA){t.Fatal("ordered database",r.Name)};matched=true};if !matched{t.Fatal("missing database",r.Name)}
 for _,p:=range r.Points{k,e:=hex.DecodeString(p.Key);if e!=nil{t.Fatal(e)};var a LMDB09PointReceipt;if r.Name==""{a,e=v.ReadPoint(ctx,"main",k,1<<20,1<<20,1000,32)}else{a,e=v.ReadNamedPoint(ctx,r.Name,k,1<<20,1<<20,1000,32)};if e!=nil||a.Found!=p.Found||a.Count!=p.Count||a.SHA!=id(p.SHA){t.Fatal(r.Name,p.Key,e)};queries++;if a.Found{found++};values+=a.Count}}
 if a,e:=v.ReadNamedPoint(ctx,"main",[]byte("primary"),1<<20,1<<20,1000,32);e!=nil||a.Found{t.Fatal("primary alias leaked")};if a,e:=v.ReadPoint(ctx,"main",[]byte("named/1"),1<<20,1<<20,1000,32);e!=nil||a.Found{t.Fatal("named alias leaked")};if queries!=372{t.Fatal("oracle total",queries)};t.Logf("actual reverse and distinct namespace queries=%d found=%d values=%d",queries,found,values)
}
