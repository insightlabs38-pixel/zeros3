package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestPostgresPageProfiles4851(t *testing.T){
 var m []struct{Stage,ControlSHA string;Checksums uint32;Files []struct{Name,SourceSHA string;SourceBytes int64;Pages []struct{Block uint32;SHA string;Checksum,Computed uint16};Ranges []struct{Offset,Count int64;SHA string}}};p,e:=os.ReadFile("/tmp/zs-resume/studies/4850/out/reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(p,&m);e!=nil{t.Fatal(e)};ctx:=context.Background();pages,ranges:=0,0
 for _,a:=range m{for _,x:=range a.Files{p,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4849_ROOT"),a.Stage,x.Name+".bin"));if e!=nil{t.Fatal(e)};h:=sha256.Sum256(p);if hex.EncodeToString(h[:])!=x.SourceSHA{t.Fatal("original source")};r:=bytes.NewReader(p);d,e:=BuildPostgresPageDirectoryProfile(ctx,r,x.SourceBytes,h,0,a.Checksums,x.SourceBytes,100);if e!=nil||d.ChecksumVersion!=a.Checksums||len(d.Pages)!=len(x.Pages){t.Fatal(a.Stage,e)}
 for i,q:=range x.Pages{v:=d.Pages[i];if v.Block!=q.Block||v.Checksum!=q.Checksum||hex.EncodeToString(v.SHA[:])!=q.SHA{t.Fatal("physical receipt")};c,ok:=postgresPageChecksum(p[i*8192:(i+1)*8192],q.Block);if !ok||c!=q.Computed{t.Fatal("checksum oracle")};pages++}
 for _,q:=range x.Ranges{v,e:=ReadPostgresPageRange(ctx,r,d,q.Offset,q.Count,x.SourceBytes,q.Count);if e!=nil||hex.EncodeToString(v.SHA[:])!=q.SHA{t.Fatal(a.Stage,q,e)};ranges++}
 old,e:=BuildPostgresPageDirectory(ctx,r,x.SourceBytes,h,0,x.SourceBytes,100);if a.Checksums==1{if e!=nil||old.ChecksumVersion!=1{t.Fatal("legacy enabled",e)}}else if e==nil{t.Fatal("legacy must not silently accept no-checksum pages")}
 }};if pages!=176||ranges!=32{t.Fatal(pages,ranges)};t.Logf("actual checked/unchecked profile pages=%d selected ranges=%d",pages,ranges)
}
