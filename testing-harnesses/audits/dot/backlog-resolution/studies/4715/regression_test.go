package main
import("bytes";"context";"encoding/hex";"encoding/json";"io";"os";"path/filepath";"testing")
func TestLevelDBLegacyPoint4715(t *testing.T){
 var m struct{Rows []struct{Profile string;Queries,Found int;RankBytes int64;RankBlocks int;Points []struct{Key,SHA string;Found bool;Bytes,SelectedBytes int64;Sequence *uint64;Type *byte;SelectedBlocks int}}}
 type source struct{Name,SHA string;Bytes int64};var src struct{Rows []struct{Profile string;Files []source}}
 read:=func(path string,v any){b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,v);e!=nil{t.Fatal(e)}};read("/tmp/zs-resume/studies/4711/out/reference.json",&m);read("/tmp/zs-resume/studies/4707/out/source.json",&src)
 id:=func(s string)[32]byte{if s==""{return [32]byte{}};b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("SHA")};return [32]byte(b)}
 ctx:=context.Background();var queries,found,blocks int;var physical int64
 for i,q:=range m.Rows{f:=src.Rows[i];root:=filepath.Join(os.Getenv("ZS4707_ROOT"),f.Profile);cur,e:=os.ReadFile(filepath.Join(root,"CURRENT"));if e!=nil{t.Fatal(e)};mf:=string(cur[:len(cur)-1]);body,e:=os.ReadFile(filepath.Join(root,mf));if e!=nil{t.Fatal(e)};var mh [32]byte;files:=[]LevelDBLegacySourceIdentity{};for _,x:=range f.Files{h:=id(x.SHA);files=append(files,LevelDBLegacySourceIdentity{x.Name,x.Bytes,h});if x.Name==mf{mh=h}}
 d,e:=ReadLevelDBLegacyCatalog(ctx,bytes.NewReader(body),int64(len(body)),mh,true,1<<20,1<<20,1024,1000,1000,10000);if e!=nil{t.Fatal(e)};state,e:=ResolveLevelDBLegacyManifest(cur,mf,d,files,1000);if e!=nil{t.Fatal(e)};open:=func(s LevelDBLegacySourceIdentity)(io.ReaderAt,func()error,error){r,e:=os.Open(filepath.Join(root,s.Name));if e!=nil{return nil,nil,e};return r,r.Close,nil};v,e:=OpenLevelDBLegacyPointView(ctx,state,open,8<<20,2<<20,1024,100,10000,50000,2000);if e!=nil{t.Fatal(e)}
 for _,p:=range q.Points{k,e:=hex.DecodeString(p.Key);if e!=nil{t.Fatal(e)};a,e:=v.ReadPoint(ctx,k,p.SelectedBytes,p.SelectedBlocks);if e!=nil||a.Found!=p.Found||a.ValueBytes!=p.Bytes||a.ValueSHA!=id(p.SHA)||a.PhysicalBytes!=p.SelectedBytes||a.Blocks!=p.SelectedBlocks||a.HasVersion!=(p.Sequence!=nil){t.Fatal(f.Profile,p.Key,a,e)};if p.Sequence!=nil&&(a.Sequence!=*p.Sequence||a.Type!=*p.Type){t.Fatal("selected version")};queries++;if a.Found{found++};blocks+=a.Blocks;physical+=a.PhysicalBytes}
 }
 if queries!=1290||found!=1193||blocks!=1194||physical!=5845212{t.Fatal("oracle totals",queries,found,blocks,physical)};t.Logf("actual source point queries=%d found=%d selected blocks=%d physical=%d",queries,found,blocks,physical)
}
