package main
import("crypto/sha256";"encoding/json";"fmt";"io";"io/fs";"os";"path/filepath";"testing";"time")
func TestBacklogNativeEROFSDeviceProjection3487(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Path,Kind,SHA,Target string;Mode uint32;Size int64;Xattrs map[string]string}
 var data struct{Namespace []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3448/out/result.json");must(e);must(json.Unmarshal(b,&data));for _,r:=range data.Namespace{delete(r.Xattrs,"user.unique")}
 store:=t.TempDir();s,e:=OpenStore(store);must(e);root:="/workspace/scratch/59970b1bf780/zs-erofs3448"
 build:=func(d,idx,tar string)(out EROFSProjectionResult){a,e:=s.VolumeImportFile(filepath.Join(root,d,idx),VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);b,e:=s.VolumeImportFile(filepath.Join(root,d,tar),VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);out,e=s.ProjectEROFSDevices(a.Volume,a.Gen,EROFSProjectionOptions{Verify:true},[]EROFSVolumeDevice{{Volume:b.Volume,Generation:b.Gen}});must(e);if len(out.Sources)!=2||out.Sources[0].Volume!=a.Volume||out.Sources[1].Volume!=b.Volume||out.Sources[1].Generation!=b.Gen||out.Sources[1].Commitment!=fmt.Sprintf("%x",b.Commitment()){t.Fatal("exact explicit source receipt",out)};must(s.VolumeDelete(a.Volume));must(s.VolumeDelete(b.Volume));return out}
 ordinary:=build("split3453","index-1.img","source.tar");if ordinary.LogicalBytes!=3189832||ordinary.VerifiedBytes!=ordinary.LogicalBytes||ordinary.Hardlinks!=1{t.Fatal("actual ordinary receipt",ordinary)}
 type sparseRef struct{LogicalSHA string `json:"logical_sha"`;LogicalSize int64 `json:"logical_size"`};var sparse []EROFSProjectionResult;var refs []sparseRef
 for i,id:=range []string{"3471","3472"}{var ref sparseRef;b,e:=os.ReadFile("/tmp/zs-resume/studies/"+id+"/out/result.json");must(e);must(json.Unmarshal(b,&ref));folder:="sparse3467";if i==1{folder="sparse3472"};x:=build(folder,"custom-a.idx","normalized-a.tar");if x.LogicalBytes!=ref.LogicalSize+42||x.MappedBytes!=24576+42||x.HoleBytes!=ref.LogicalSize-24576||x.VerifiedBytes!=x.LogicalBytes{t.Fatal("actual sparse projection receipt",id,x)};sparse=append(sparse,x);refs=append(refs,ref);t.Logf("actual %s logical=%d mapped=%d holes=%d named=%d copied=%d verified=%d",id,x.LogicalBytes,x.MappedBytes,x.HoleBytes,x.NamedBytes,x.CopiedBytes,x.VerifiedBytes)}
 must(s.Close());s,e=OpenStore(store);must(e);defer s.Close()
 r,e:=s.FileTreeOpenReader(ordinary.Tree,ordinary.Generation);must(e);defer r.Close();var a,bid uint64
 for _,x:=range data.Namespace{p:="/"+x.Path;n,e:=r.Stat(p);must(e);if n.Mode!=x.Mode||n.UID!=0||n.GID!=0||!n.Mtime.Equal(time.Unix(1610000000,0)){t.Fatal("ordinary metadata",p,n)};a0,e:=r.Xattrs(p);must(e);if len(a0)!=len(x.Xattrs){t.Fatal("ordinary xattrs",p)};for _,z:=range a0{if fmt.Sprintf("%x",sha256.Sum256(z.Value))!=x.Xattrs[z.Name]{t.Fatal("ordinary xattr",p)}}
  switch x.Kind{case "dir":if n.Type!=fs.ModeDir{t.Fatal("dir",p)};case "link":if n.Type!=fs.ModeSymlink||n.Target!=x.Target{t.Fatal("symlink",p)};case "file":f,e:=r.Open(p);must(e);h:=sha256.New();z,e:=io.Copy(h,io.NewSectionReader(f,0,x.Size));must(e);if z!=x.Size||fmt.Sprintf("%x",h.Sum(nil))!=x.SHA{t.Fatal("exact file after both source roots retired",p)}}
  if x.Path=="large.bin"{a=n.Ino};if x.Path=="nested/hard.bin"{bid=n.Ino}
 };if a==0||a!=bid{t.Fatal("hardlink identity")}
 for i,x:=range sparse{r,e:=s.FileTreeOpenReader(x.Tree,x.Generation);must(e);f,e:=r.Open("/sparse.bin");must(e);h:=sha256.New();n,e:=io.Copy(h,io.NewSectionReader(f,0,refs[i].LogicalSize));must(e);if n!=refs[i].LogicalSize||fmt.Sprintf("%x",h.Sum(nil))!=refs[i].LogicalSHA{t.Fatal("exact sparse after both sources retired")}
  var stored int64;must(f.Extents(func(e FileTreeExtent)error{stored+=e.Len;return nil}));if stored>24576{t.Fatal("sparse logical holes materialized",stored)};must(r.Close())
 }
 z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)}
 t.Logf("actual ordinary split projected %d paths, mapped=%d named=%d copied=%d exact after both sources retired",len(data.Namespace),ordinary.MappedBytes,ordinary.NamedBytes,ordinary.CopiedBytes)
}
