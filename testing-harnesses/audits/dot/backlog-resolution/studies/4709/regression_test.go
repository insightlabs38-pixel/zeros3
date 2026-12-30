package main
import("bytes";"context";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestLevelDBLegacyManifestState4709(t *testing.T){
 type source struct{Name,SHA string;Bytes int64}
 type refs struct{Rows []struct{Profile,Manifest string;Settings map[string]json.RawMessage;Tables []struct{Level,Number,Bytes uint64;SHA string};WAL []struct{Number uint64}}}
 type sources struct{Rows []struct{Profile string;Files []source}}
 read:=func(path string,v any){b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,v);e!=nil{t.Fatal(e)}}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("source SHA")};return [32]byte(b)}
 ctx:=context.Background();var profiles,tables,logs int
 for _,lane:=range []struct{reference,source,root string}{{"4704","4703",os.Getenv("ZS4703_ROOT")},{"4708","4707",os.Getenv("ZS4707_ROOT")}}{var rr refs;var src sources;read("/tmp/zs-resume/studies/"+lane.reference+"/out/reference.json",&rr);read("/tmp/zs-resume/studies/"+lane.source+"/out/source.json",&src)
 for i,q:=range rr.Rows{f:=src.Rows[i];if q.Profile!=f.Profile{t.Fatal("source order")};root:=filepath.Join(lane.root,q.Profile);cur,e:=os.ReadFile(filepath.Join(root,"CURRENT"));if e!=nil{t.Fatal(e)};body,e:=os.ReadFile(filepath.Join(root,q.Manifest));if e!=nil{t.Fatal(e)};files:=[]LevelDBLegacySourceIdentity{};var mh [32]byte
 for _,x:=range f.Files{h:=id(x.SHA);files=append(files,LevelDBLegacySourceIdentity{x.Name,x.Bytes,h});if x.Name==q.Manifest{mh=h}}
 d,e:=ReadLevelDBLegacyCatalog(ctx,bytes.NewReader(body),int64(len(body)),mh,true,1<<20,1<<20,1024,1000,1000,10000);if e!=nil{t.Fatal(e)};state,e:=ResolveLevelDBLegacyManifest(cur,q.Manifest,d,files,1000);if e!=nil||len(state.Tables)!=len(q.Tables)||len(state.Logs)!=len(q.WAL)||len(state.Obsolete)!=0{t.Fatal(q.Profile,e)}
 value:=func(k string)uint64{var v uint64;if e:=json.Unmarshal(q.Settings[k],&v);e!=nil{t.Fatal(e)};return v};if state.LogNumber!=value("2")||state.NextNumber!=value("3")||state.LastSequence!=value("4")||state.PrevLogNumber!=value("9"){t.Fatal("version fields")};for j,a:=range state.Tables{x:=q.Tables[j];if a.Level!=x.Level||a.Number!=x.Number||a.Bytes!=x.Bytes||a.Source.SHA!=id(x.SHA){t.Fatal("selected table")}};for j,a:=range state.Logs{n,ok:=levelDBLegacyFileNum(a.Name,"",".log");if !ok||n!=q.WAL[j].Number{t.Fatal("selected WAL")}}
 // Wrong or incomplete declared current set must not resolve.
 if x,e:=ResolveLevelDBLegacyManifest([]byte("MANIFEST-999999\n"),q.Manifest,d,files,1000);e==nil||x!=nil{t.Fatal("CURRENT binding")};if len(state.Tables)>0{missing:=[]LevelDBLegacySourceIdentity{};for _,f:=range files{if f.Name!=state.Tables[0].Source.Name{missing=append(missing,f)}};if x,e:=ResolveLevelDBLegacyManifest(cur,q.Manifest,d,missing,1000);e==nil||x!=nil{t.Fatal("missing table")}}
 profiles++;tables+=len(state.Tables);logs+=len(state.Logs)
 }}
 if profiles!=9||tables!=20||logs!=9{t.Fatal("oracle totals",profiles,tables,logs)};t.Logf("actual current sets=%d live table identities=%d selected WAL identities=%d",profiles,tables,logs)
}
