package main
import("fmt";"os";"path/filepath";"testing";"io/fs";"encoding/json";"crypto/sha256";"bytes")
func TestBacklogNativeExtRefresh3423(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 base:="/workspace/scratch/59970b1bf780";store:=t.TempDir();s,e:=OpenStore(store);must(e);defer s.Close()
 old,e:=s.VolumeImportFile(filepath.Join(base,"zs-ext-xattr3403/xattrs.img"),VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e)
 next,e:=s.VolumeImportFile(filepath.Join(base,"zs-ext-update3408/updated.img"),VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e)
 first,e:=s.ProjectExtFS(old.Volume,old.Gen,ExtFSProjectionOptions{Verify:true});must(e)
 previous,e:=s.FileTreeOpenReader(first.Tree,first.Generation);must(e);defer previous.Close();oldGo,e:=previous.Stat("/beta/go");must(e)
 refresh,e:=s.RefreshExtFSProjection(first.Tree,first.Generation,next.Volume,next.Gen,ExtFSProjectionOptions{Verify:true});must(e)
 if refresh.Tree!=first.Tree||refresh.PreviousGeneration!=first.Generation||refresh.Generation!=first.Generation+1||refresh.ReusedBytes!=17142188||refresh.ReusedFiles!=2||refresh.RemappedFiles!=2||refresh.VerifiedRemappedBytes!=7344128||refresh.NamedProofBytes<17000000{t.Fatal("actual refresh receipt",refresh)}
 updated,e:=s.FileTreeOpenReader(refresh.Tree,refresh.Generation);must(e);defer updated.Close();goNow,e:=updated.Stat("/beta/go");must(e);renamed,e:=updated.Stat("/beta/renamed");must(e)
 if goNow.Ino!=oldGo.Ino||renamed.Ino!=goNow.Ino||goNow.Nlink!=2{t.Fatal("native retained hardlink identity")}
 if _,e=updated.Stat("/alpha/hardlink");e==nil{t.Fatal("removed hardlink path persisted")};if _,e=updated.Stat("/alpha/source.raw");e==nil{t.Fatal("removed file path persisted")}
 if _,e=previous.Stat("/alpha/hardlink");e!=nil{t.Fatal("prior immutable tree changed")};if _,e=previous.Stat("/beta/renamed");e==nil{t.Fatal("prior tree acquired new path")}
 // Independent external actual updated source rows + full new logical tree comparison.
 var ref struct{Rows []struct{Path,SHA string;Size int64}}
 data,e:=os.ReadFile("/tmp/zs-resume/studies/3408/out/result.json");must(e);must(json.Unmarshal(data,&ref));for _,x:=range ref.Rows{f,e:=updated.Open(x.Path);must(e);h:=sha256.New();buf:=make([]byte,1<<20);for at:=int64(0);at<x.Size;{n:=min(int64(len(buf)),x.Size-at);_,e=f.ReadAt(buf[:n],at);must(e);h.Write(buf[:n]);at+=n};if fmt.Sprintf("%x",h.Sum(nil))!=x.SHA{t.Fatal("actual updated source SHA mismatch",x.Path)}}
 source,e:=s.VolumeOpenExtFS(next.Volume,next.Gen,0,0);must(e);defer source.Close()
 var walk func(string,ExtFSNode)
 walk=func(path string,n ExtFSNode){info,e:=updated.Stat(path);must(e);mtime,e:=n.ModTime();must(e);if info.Mode!=uint32(n.Mode)&0o7777||info.UID!=n.UID||info.GID!=n.GID||!info.Mtime.Equal(mtime){t.Fatal("updated metadata",path)}
  xa,e:=source.Xattrs(n.Inode);must(e);ya,e:=updated.Xattrs(path);must(e);if len(xa)!=len(ya){t.Fatal("updated xattr count",path)};for i:=range xa{if xa[i].Name!=ya[i].Name||!bytes.Equal(xa[i].Value,ya[i].Value){t.Fatal("updated xattr bytes",path)}}
  switch n.Mode&0xf000{case 0x4000:if info.Type!=fs.ModeDir{t.Fatal("directory kind")};must(source.ListDir(n.Inode,func(x ExtFSEntry)error{p:=path;if p!="/"{p+="/"};walk(p+string(x.Name),x.Node);return nil}))
  case 0x8000:f,e:=updated.Open(path);must(e);proof,e:=source.CompareTreeFile(n.Inode,f);must(e);if !proof.Equal{t.Fatal("updated full exact file proof",path)}
  case 0xa000:p:=make([]byte,n.Size);_,e=source.ReadInodeAt(n.Inode,p,0);must(e);if info.Target!=string(p){t.Fatal("updated symlink")}}
 };n,e:=source.Inode(2);must(e);walk("/",n)
 noop,e:=s.RefreshExtFSProjection(refresh.Tree,refresh.Generation,next.Volume,next.Gen,ExtFSProjectionOptions{Verify:true});must(e);if noop.Generation!=refresh.Generation||noop.RemappedFiles!=0{t.Fatal("no-op created generation or rewrote data",noop)}
 // A failed metadata proof after staged namespace changes must never
 // advance the previous exact Tree generation.
 v,e:=s.VolumeOpenExtFS(old.Volume,old.Gen,0,0);must(e);defer v.Close();n,e=v.Lookup("/alpha/sparse.bin");must(e);acl:=int64(extLE32(n.raw,104));var one [1]byte;_,e=v.owner.ReadAt(one[:],acl*v.block+16);must(e)
 fork,e:=s.VolumeFork(old.Volume,old.Gen);must(e);w,e:=s.VolumeOpenWriter(fork.Volume,fork.Gen);must(e);defer w.Close();one[0]^=1;_,e=w.WriteAt(one[:],acl*v.block+16);must(e);bad,e:=w.Commit();must(e);must(w.Close())
 if _,e=s.RefreshExtFSProjection(refresh.Tree,refresh.Generation,bad.Volume,bad.Gen,ExtFSProjectionOptions{});e==nil{t.Fatal("bad source refresh published")}
 current,e:=s.FileTreeRootAt(refresh.Tree,0);must(e);if current.Gen!=refresh.Generation{t.Fatal("atomic refresh failed",current.Gen)}
 vr,e:=s.Verify(true);must(e);if !vr.OK(){t.Fatal(vr.Issues)}
 t.Logf("actual incremental refresh reused=%d remapped=%d named proof=%d zero=%d direct compared=%d remapped verified=%d old/new hardlink inode=%d no-op generation=%d",refresh.ReusedBytes,refresh.RemappedBytes,refresh.NamedProofBytes,refresh.ZeroProofBytes,refresh.ComparedProofBytes,refresh.VerifiedRemappedBytes,goNow.Ino,noop.Generation)
}
