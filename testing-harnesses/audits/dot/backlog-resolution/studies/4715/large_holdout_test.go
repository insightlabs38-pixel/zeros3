package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"os";"path/filepath";"testing")
func TestLevelDBLegacyLog4705(t *testing.T){
 type frag struct{Offset,Bytes int64;Type byte;SHA string}
 var m struct{Rows []struct{Profile,Manifest string;ManifestFrames []frag;ManifestEdits []json.RawMessage;WAL []struct{Number int;Frames []frag;Batches []struct{SHA string}}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4704/out/reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&m);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{x,e:=hex.DecodeString(s);if e!=nil{t.Fatal(e)};return [32]byte(x)}
 ctx:=context.Background();var fragments,records,files int;var logical int64
 for _,r:=range m.Rows{check:=func(name string,fr []frag,n int,recordsSHA []string){b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4703_ROOT"),r.Profile,name));if e!=nil{t.Fatal(e)};d,e:=ReadLevelDBLegacyLog(ctx,bytes.NewReader(b),int64(len(b)),sha256.Sum256(b),2<<20,2<<20,1000,1000);if e!=nil||len(d.Fragments)!=len(fr)||len(d.Records)!=n{t.Fatal(r.Profile,name,e)};for i,x:=range fr{a:=d.Fragments[i];if a.Offset!=x.Offset||a.Bytes!=x.Bytes||a.Type!=x.Type||a.SHA!=id(x.SHA){t.Fatal("fragment receipt")}};for i,s:=range recordsSHA{if d.Records[i].SHA!=id(s){t.Fatal("record digest")}};for _,a:=range d.Records{logical+=a.Bytes};files++;fragments+=len(fr);records+=n
 if len(b)>7{if d,e:=ReadLevelDBLegacyLog(ctx,bytes.NewReader(b),int64(len(b)),sha256.Sum256(b),2<<20,0,1000,1000);e==nil||d!=nil{t.Fatal("record budget")}}
 }
 check(r.Manifest,r.ManifestFrames,len(r.ManifestEdits),nil);for _,w:=range r.WAL{hs:=[]string{};for _,a:=range w.Batches{hs=append(hs,a.SHA)};check(fmt.Sprintf("%06d.log",w.Number),w.Frames,len(w.Batches),hs)}
 };if files!=8||fragments!=35||records!=14{t.Fatal("oracle counts",files,fragments,records)};t.Logf("actual LevelDB source files=%d fragments=%d complete records=%d payload bytes=%d",files,fragments,records,logical)
}
func TestLevelDBLegacyCatalog4706(t *testing.T){
 var m struct{Rows []struct{Profile,Manifest string;Edits [][][]json.RawMessage;WALs []struct{Name string;Batches []struct{Sequence uint64;Count uint32;SHA string;Entries []struct{Sequence uint64;Type byte;Key,ValueSHA string;ValueBytes int64}}}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4706/out/reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&m);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{if s==""{return [32]byte{}};v,e:=hex.DecodeString(s);if e!=nil{t.Fatal(e)};return [32]byte(v)};str:=func(p json.RawMessage)string{var v string;if e=json.Unmarshal(p,&v);e!=nil{t.Fatal(e)};return v};num:=func(p json.RawMessage)uint64{var v uint64;if e=json.Unmarshal(p,&v);e!=nil{t.Fatal(e)};return v}
 ctx:=context.Background();var edits,entries int;var values int64
 for _,r:=range m.Rows{open:=func(name string,manifest bool)*LevelDBLegacyCatalog{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4703_ROOT"),r.Profile,name));if e!=nil{t.Fatal(e)};d,e:=ReadLevelDBLegacyCatalog(ctx,bytes.NewReader(b),int64(len(b)),sha256.Sum256(b),manifest,2<<20,2<<20,1024,1000,1000,10000);if e!=nil{t.Fatal(r.Profile,name,e)};return d}
 d:=open(r.Manifest,true);if len(d.Edits)!=len(r.Edits){t.Fatal("edit records")};for i,rec:=range r.Edits{if len(d.Edits[i])!=len(rec){t.Fatal("edit count")};for j,x:=range rec{a:=d.Edits[i][j];tag:=num(x[0]);if a.Tag!=tag{t.Fatal("edit tag")};switch tag{case 1:if a.Text!=str(x[1]){t.Fatal("comparator")};case 2,3,4,9:if a.Number!=num(x[1]){t.Fatal("number")};case 5:if a.Level!=num(x[1])||hex.EncodeToString(a.Smallest)!=str(x[2]){t.Fatal("compact pointer")};case 6:if a.Level!=num(x[1])||a.Number!=num(x[2]){t.Fatal("delete file")};case 7:if a.Level!=num(x[1])||a.Number!=num(x[2])||a.Size!=num(x[3])||hex.EncodeToString(a.Smallest)!=str(x[4])||hex.EncodeToString(a.Largest)!=str(x[5]){t.Fatal("add file")}};edits++}}
 for _,w:=range r.WALs{d:=open(w.Name,false);if len(d.Batches)!=len(w.Batches){t.Fatal("batch count")};for i,x:=range w.Batches{a:=d.Batches[i];if a.Sequence!=x.Sequence||a.Count!=x.Count||a.SHA!=id(x.SHA)||len(a.Entries)!=len(x.Entries){t.Fatal("batch receipt")};for j,v:=range x.Entries{y:=a.Entries[j];if y.Sequence!=v.Sequence||y.Type!=v.Type||hex.EncodeToString(y.Key)!=v.Key||y.ValueBytes!=v.ValueBytes||y.ValueSHA!=id(v.ValueSHA){t.Fatal("entry receipt")};entries++;values+=y.ValueBytes}}}
 };if entries!=836{t.Fatal("entry count",entries)};t.Logf("actual original edit fields=%d WAL entries=%d hashed value bytes=%d",edits,entries,values)
}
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
