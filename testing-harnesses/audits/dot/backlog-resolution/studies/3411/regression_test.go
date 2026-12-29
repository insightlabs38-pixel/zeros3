package main
import("encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeExtDelta3411(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var ref struct{BaseSHA string `json:"base_sha"`;UpdatedSHA string `json:"updated_sha"`;ChangedBytes int64 `json:"changed_bytes"`;ProvenBytes int64 `json:"proven_unchanged_bytes"`;Runs [][]int64 `json:"changed_runs"`}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3410/out/result.json");must(e);must(json.Unmarshal(b,&ref));if len(ref.Runs)==0{t.Fatal("actual changed run panel")}
 root:="/workspace/scratch/59970b1bf780";a:=filepath.Join(root,"zs-ext-xattr3403/xattrs.img");z:=filepath.Join(root,"zs-ext-update3408/updated.img")
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();old,e:=s.VolumeImportFile(a,VolumeGeometry{4096,volDefaultFanout});must(e)
 sum,_,e:=s.VolumeDigest(old.Volume,old.Gen);must(e);if fmt.Sprintf("%x",sum)!=ref.BaseSHA{t.Fatal("actual old volume pin")}
 f,e:=os.Open(z);must(e);defer f.Close();w,e:=s.VolumeOpenWriter(old.Volume,old.Gen);must(e);defer w.Close()
 for _,r:=range ref.Runs{if len(r)!=2{t.Fatal("reference physical range")};off,n:=r[0]*4096,r[1]*4096;p:=make([]byte,n);_,e=f.ReadAt(p,off);must(e);got,e:=w.WriteAt(p,off);must(e);if int64(got)!=n{t.Fatal("short native generation edit")}}
 next,e:=w.Commit();must(e);sum,_,e=s.VolumeDigest(next.Volume,next.Gen);must(e);if fmt.Sprintf("%x",sum)!=ref.UpdatedSHA{t.Fatal("actual new volume pin")}
 rows:=map[string]ExtFSChange{}
 r,e:=s.ExtFSChangesFrom(old.Volume,old.Gen,next.Volume,next.Gen,ExtFSDeltaOptions{},func(x ExtFSChange)error{rows[x.Path]=x;return nil});must(e)
 if !r.PhysicalProof||r.PhysicalChangedBytes!=ref.ChangedBytes||r.ProvenBytes!=ref.ProvenBytes||r.Added!=3||r.Removed!=2{t.Fatal("actual delta receipt",r)}
 if !rows["/beta/go"].ContentProven||rows["/beta/go"].ContentChanged||!rows["/beta/go"].MetadataChanged||!rows["/beta/renamed"].ContentProven||rows["/beta/renamed"].Kind!="added"||!rows["/alpha/sparse.bin"].ContentChanged||rows["/alpha/sparse.bin"].ContentProven||rows["/alpha/source.raw"].Kind!="removed"{t.Fatal("exact path/inode changes",rows)}
 t.Logf("actual native generation changes bytes=%d exact physical=%d candidate, data proven=%d unique bytes, compared=%d, added=%d removed=%d",r.PhysicalChangedBytes,r.PhysicalCandidateBytes,r.ProvenBytes,r.ComparedBytes,r.Added,r.Removed)
 // Different native volume geometry cannot authorize a physical-map proof,
 // but the exact streaming fallback must preserve matched file semantics.
 other,e:=s.VolumeImportFile(z,VolumeGeometry{8192,volDefaultFanout});must(e)
 rows2:=map[string]ExtFSChange{};r2,e:=s.ExtFSChangesFrom(old.Volume,old.Gen,other.Volume,other.Gen,ExtFSDeltaOptions{},func(x ExtFSChange)error{rows2[x.Path]=x;return nil});must(e)
 if r2.PhysicalProof||r2.ProvenBytes!=0||r2.Added!=r.Added||r2.Removed!=r.Removed||rows2["/beta/go"].ContentChanged||!rows2["/alpha/sparse.bin"].ContentChanged{t.Fatal("exact different-geometry fallback",r2,rows2)}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
