package main
import("bytes";"context";"encoding/hex";"encoding/json";"io";"os";"path/filepath";"testing")
func TestLevelDBLegacyVisible4710(t *testing.T){
 type source struct{Name,SHA string;Bytes int64}
 type sources struct{Rows []struct{Profile string;Files []source}}
 var oracle struct{Rows []struct{Study,Profile,SemanticSHA string;VisibleRows int;LogicalBytes int64}}
 read:=func(path string,v any){b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,v);e!=nil{t.Fatal(e)}};read("/tmp/zs-resume/studies/4710/out/reference.json",&oracle)
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("SHA")};return [32]byte(b)}
 ctx:=context.Background();var profiles,versions,blocks,visible int
 for _,lane:=range []struct{study,root string}{{"4703",os.Getenv("ZS4703_ROOT")},{"4707",os.Getenv("ZS4707_ROOT")}}{var src sources;read("/tmp/zs-resume/studies/"+lane.study+"/out/source.json",&src)
 for _,f:=range src.Rows{root:=filepath.Join(lane.root,f.Profile);cur,e:=os.ReadFile(filepath.Join(root,"CURRENT"));if e!=nil{t.Fatal(e)};manifest:=string(cur[:len(cur)-1]);body,e:=os.ReadFile(filepath.Join(root,manifest));if e!=nil{t.Fatal(e)};files:=[]LevelDBLegacySourceIdentity{};var mh [32]byte
 for _,x:=range f.Files{h:=id(x.SHA);files=append(files,LevelDBLegacySourceIdentity{x.Name,x.Bytes,h});if x.Name==manifest{mh=h}}
 d,e:=ReadLevelDBLegacyCatalog(ctx,bytes.NewReader(body),int64(len(body)),mh,true,1<<20,1<<20,1024,1000,1000,10000);if e!=nil{t.Fatal(e)};state,e:=ResolveLevelDBLegacyManifest(cur,manifest,d,files,1000);if e!=nil{t.Fatal(e)}
 open:=func(s LevelDBLegacySourceIdentity)(io.ReaderAt,func()error,error){r,e:=os.Open(filepath.Join(root,s.Name));if e!=nil{return nil,nil,e};return r,r.Close,nil}
 a,e:=ReadLevelDBLegacyVisible(ctx,state,open,8<<20,2<<20,1024,100,10000,50000,2000);q:=oracle.Rows[profiles];if e!=nil||q.Study!=lane.study||q.Profile!=f.Profile||a.VisibleRows!=q.VisibleRows||a.LogicalBytes!=q.LogicalBytes||a.SemanticSHA!=id(q.SemanticSHA){t.Fatal(f.Profile,a,e)};profiles++;versions+=a.PhysicalVersions;blocks+=a.DataBlocks;visible+=a.VisibleRows
 if x,e:=ReadLevelDBLegacyVisible(ctx,state,open,0,2<<20,1024,100,10000,50000,2000);e==nil||x.VisibleRows!=0{t.Fatal("aggregate source budget")}
 }}
 if profiles!=9||blocks!=972||visible!=4830{t.Fatal("oracle totals",profiles,blocks,visible,versions)};t.Logf("actual source states=%d data blocks=%d physical versions=%d visible rows=%d",profiles,blocks,versions,visible)
}
