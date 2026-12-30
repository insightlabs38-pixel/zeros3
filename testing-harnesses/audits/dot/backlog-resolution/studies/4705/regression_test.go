package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing")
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
