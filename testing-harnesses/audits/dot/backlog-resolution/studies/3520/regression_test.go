package main
import("crypto/sha256";"encoding/json";"fmt";"io";"io/fs";"os";"path/filepath";"testing";"time")
func TestBacklogNativeEROFSProjection3494(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Path,Kind,SHA,Target string;Mode uint32;Size int64;Xattrs map[string]string}
 var data struct{Namespace []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3448/out/result.json");must(e);must(json.Unmarshal(b,&data));if len(data.Namespace)!=1212{t.Fatal("actual reference")}
 var logical int64;for _,r:=range data.Namespace{if r.Kind=="file"&&r.Path!="nested/hard.bin"{logical+=r.Size}}
 store:=t.TempDir();s,e:=OpenStore(store);must(e);var results []EROFSProjectionResult
 verify:=func(s *Store,out EROFSProjectionResult){r,e:=s.FileTreeOpenReader(out.Tree,out.Generation);must(e);defer r.Close();var large,hard uint64
  for _,x:=range data.Namespace{p:="/"+x.Path;n,e:=r.Stat(p);must(e);if n.Mode!=x.Mode||n.UID!=0||n.GID!=0||!n.Mtime.Equal(time.Unix(1610000000,0)){t.Fatal("projected mode/mtime",p,n,x)};a,e:=r.Xattrs(p);must(e);if len(a)!=len(x.Xattrs){t.Fatal("xattrs",p,a,x.Xattrs)};for _,z:=range a{if fmt.Sprintf("%x",sha256.Sum256(z.Value))!=x.Xattrs[z.Name]{t.Fatal("xattr",p,z.Name)}}
   switch x.Kind{case "dir":if n.Type!=fs.ModeDir{t.Fatal("dir",p)};case "link":if n.Type!=fs.ModeSymlink||n.Target!=x.Target{t.Fatal("link",p,n)};case "file":if n.Type!=0||n.Size!=x.Size{t.Fatal("file",p,n)};f,e:=r.Open(p);must(e);h:=sha256.New();k,e:=io.Copy(h,io.NewSectionReader(f,0,x.Size));must(e);if k!=x.Size||fmt.Sprintf("%x",h.Sum(nil))!=x.SHA{t.Fatal("exact file",p)}}
   if x.Path=="large.bin"{large=n.Ino};if x.Path=="nested/hard.bin"{hard=n.Ino}
  };if large==0||large!=hard{t.Fatal("hardlink identity")}
 }
 root:="/workspace/scratch/59970b1bf780/zs-erofs3448"
 for _,name:=range []string{"compact-1.img","legacy-1.img","lz4-1.img","chunked-1.img"}{p:=filepath.Join(root,name);vr,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e)
  out,e:=s.ProjectEROFS(vr.Volume,vr.Gen,EROFSProjectionOptions{Verify:true});must(e);if out.LogicalBytes!=logical||out.VerifiedBytes!=logical||out.MappedBytes+out.HoleBytes+out.DecodedBytes!=logical||out.Hardlinks!=1||out.ExternalLinks!=0||((name=="compact-1.img"||name=="chunked-1.img")&&out.NamedBytes==0){t.Fatal("projection receipt",out)};if (name=="legacy-1.img"||name=="lz4-1.img")&&(out.DecodedBytes==0||out.DecodedClusters==0){t.Fatal("compressed geometry not used",out)};if (name=="compact-1.img"||name=="chunked-1.img")&&out.DecodedBytes!=0{t.Fatal("plain source decoded",out)};verify(s,out);results=append(results,out)
  if name=="chunked-1.img"{sub,e:=s.ProjectEROFS(vr.Volume,vr.Gen,EROFSProjectionOptions{Path:"/nested",Verify:true});must(e);if sub.ExternalLinks!=1{t.Fatal("outside subtree link count",sub)};must(s.FileTreeDelete(sub.Tree))
   fork,e:=s.VolumeFork(vr.Volume,vr.Gen);must(e);w,e:=s.VolumeOpenWriter(fork.Volume,fork.Gen);must(e);_,e=w.WriteAt([]byte{0},1024);must(e);bad,e:=w.Commit();must(e);must(w.Close());before,e:=s.FileTrees();must(e);if _,e=s.ProjectEROFS(bad.Volume,bad.Gen,EROFSProjectionOptions{});e==nil{t.Fatal("invalid source projected")};after,e:=s.FileTrees();must(e);if len(before)!=len(after){t.Fatal("partial tree publication")};must(s.VolumeDelete(bad.Volume))}
  must(s.VolumeDelete(vr.Volume));t.Logf("actual %s logical=%d mapped=%d holes=%d decoded=%d clusters=%d named=%d copied=%d verified=%d links=%d xattrs=%d",name,out.LogicalBytes,out.MappedBytes,out.HoleBytes,out.DecodedBytes,out.DecodedClusters,out.NamedBytes,out.CopiedBytes,out.VerifiedBytes,out.Hardlinks,out.Xattrs)
 }
 must(s.Close());s,e=OpenStore(store);must(e);defer s.Close();for _,r:=range results{verify(s,r)};r,e:=s.Verify(true);must(e);if !r.OK(){t.Fatal(r.Issues)}
}
