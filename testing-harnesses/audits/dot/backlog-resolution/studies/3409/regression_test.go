package main
import("crypto/sha256";"encoding/json";"fmt";"io/fs";"os";"path/filepath";"testing";"time")
func TestBacklogNativeExtProjection3409(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Path,SHA string;Inode uint32;Kind uint16;Size int64;Links uint16}
 type receipt struct{File string;Records []row}
 var data struct{Receipts []receipt};b,e:=os.ReadFile("/tmp/zs-resume/studies/3386/out/result.json");must(e);must(json.Unmarshal(b,&data))
 type attrRow struct{Path,Name,SHA string;Length int}
 var xa struct{Receipts []struct{File string;Rows []attrRow}}
 b,e=os.ReadFile("/tmp/zs-resume/studies/3404/out/result.json");must(e);must(json.Unmarshal(b,&xa))
 root:="/workspace/scratch/59970b1bf780";store:=t.TempDir();s,e:=OpenStore(store);must(e)
 var trees []ExtFSProjectionResult
 type meta struct{Mode,UID,GID uint32;Mtime time.Time}
 var metadatas []map[string]meta
 cases:=[]struct{source,data,attrs string}{{"zs-vhd3360/ext2.raw","ext2.raw","ext2.raw"},{"zs-ext-xattr3403/xattrs.img","ext4.img","xattrs.img"}}
 verify:=func(s *Store,res ExtFSProjectionResult,dc,ac string,metadata map[string]meta){
  var m receipt;for _,x:=range data.Receipts{if x.File==dc{m=x}};var attrs []attrRow;for _,x:=range xa.Receipts{if x.File==ac{attrs=x.Rows}}
  r,e:=s.FileTreeOpenReader(res.Tree,res.Generation);must(e);defer r.Close();ids:=map[uint32]uint64{}
  for _,x:=range m.Records{i,e:=r.Stat(x.Path);must(e);z:=metadata[x.Path];if i.Mode!=z.Mode||i.UID!=z.UID||i.GID!=z.GID||!i.Mtime.Equal(z.Mtime){t.Fatal("projection attributes",x.Path,i,z)}
   kind:=uint16(0x8000);if i.Type==fs.ModeDir{kind=0x4000}else if i.Type==fs.ModeSymlink{kind=0xa000}
   if kind!=x.Kind||kind!=0x4000&&i.Size!=x.Size||kind!=0x4000&&i.Nlink!=uint32(x.Links){t.Fatal("projection namespace",x.Path,i,x)}
   if old,ok:=ids[x.Inode];ok&&old!=i.Ino{t.Fatal("hardlink was duplicated",x.Path)};ids[x.Inode]=i.Ino
   if kind==0xa000{if fmt.Sprintf("%x",sha256.Sum256([]byte(i.Target)))!=x.SHA{t.Fatal("exact symlink target",x.Path)}}
   if kind==0x8000{f,e:=r.Open(x.Path);must(e);h:=sha256.New();buf:=make([]byte,1<<20);for at:=int64(0);at<i.Size;{n:=min(int64(len(buf)),i.Size-at);k,e:=f.ReadAt(buf[:n],at);must(e);if int64(k)!=n{t.Fatal("short projected read")};h.Write(buf[:n]);at+=n};if fmt.Sprintf("%x",h.Sum(nil))!=x.SHA{t.Fatal("exact projected file",x.Path)}}
  }
  for _,x:=range attrs{got,e:=r.Xattrs(x.Path);must(e);found:=false;for _,a:=range got{if a.Name==x.Name{found=true;if len(a.Value)!=x.Length||fmt.Sprintf("%x",sha256.Sum256(a.Value))!=x.SHA{t.Fatal("exact xattr",x.Path)}}};if !found{t.Fatal("missing projected xattr",x.Path)}}
  if dc=="ext4.img"{f,e:=r.Open("/alpha/sparse.bin");must(e);var stored int64;must(f.Extents(func(x FileTreeExtent)error{stored+=x.Len;return nil}));if stored>8192{t.Fatal("sparse file materialized",stored)}}
 }
 for _,c:=range cases{
  p:=filepath.Join(root,c.source);vr,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e)
  v,e:=s.VolumeOpenExtFS(vr.Volume,vr.Gen,0,0);must(e)
  metadata:=map[string]meta{};for _,m:=range data.Receipts{if m.File==c.data{for _,y:=range m.Records{x,e:=v.Lookup(y.Path);must(e);tm,e:=x.ModTime();must(e);metadata[y.Path]=meta{uint32(x.Mode)&0o7777,x.UID,x.GID,tm}}}};metadatas=append(metadatas,metadata)
  res,e:=s.ProjectExtFS(vr.Volume,vr.Gen,ExtFSProjectionOptions{Verify:true});must(e);if res.Tree==""||res.Generation!=1||res.SourceGeneration!=vr.Gen||res.ExternalLinks!=0||res.VerifiedBytes!=res.LogicalBytes||res.NamedBytes==0&&c.data=="ext4.img"{t.Fatal("projection receipt",res)}
  verify(s,res,c.data,c.attrs,metadata);trees=append(trees,res)
  if c.data=="ext4.img"{
   z,e:=s.ProjectExtFS(vr.Volume,vr.Gen,ExtFSProjectionOptions{Path:"/alpha"});must(e);if z.ExternalLinks!=1{t.Fatal("subtree external link count",z.ExternalLinks)};must(s.FileTreeDelete(z.Tree))
   // A failed source metadata proof cannot publish a partially projected tree.
   inode,e:=v.Lookup("/alpha/sparse.bin");must(e);acl:=int64(extLE32(inode.raw,104));var old [1]byte;_,e=v.owner.ReadAt(old[:],acl*v.block+16);must(e)
   fork,e:=s.VolumeFork(vr.Volume,vr.Gen);must(e);w,e:=s.VolumeOpenWriter(fork.Volume,fork.Gen);must(e);old[0]^=1;_,e=w.WriteAt(old[:],acl*v.block+16);must(e);bad,e:=w.Commit();must(e);must(w.Close())
   before,e:=s.FileTrees();must(e);if _,e=s.ProjectExtFS(bad.Volume,bad.Gen,ExtFSProjectionOptions{});e==nil{t.Fatal("bad source projection published")};after,e:=s.FileTrees();must(e);if len(before)!=len(after){t.Fatal("partial tree publication")};must(s.VolumeDelete(bad.Volume))
  }
  must(v.Close());must(s.VolumeDelete(vr.Volume))
  t.Logf("actual %s projected logical=%d mapped=%d holes=%d named=%d copied=%d verified=%d xattrs=%d links=%d",c.data,res.LogicalBytes,res.DataMapped,res.HoleBytes,res.NamedBytes,res.CopiedBytes,res.VerifiedBytes,res.Xattrs,res.Hardlinks)
 }
 must(s.Close());s,e=OpenStore(store);must(e);defer s.Close()
 for i,r:=range trees{verify(s,r,cases[i].data,cases[i].attrs,metadatas[i])}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
