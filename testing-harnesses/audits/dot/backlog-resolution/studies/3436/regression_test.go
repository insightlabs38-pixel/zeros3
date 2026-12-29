package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"io";"io/fs";"os";"path/filepath";"testing";"time")
func TestBacklogNativeFATProjection3436(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Path,SHA string;Size int64;Directory bool;Attr byte}
 type receipt struct{File string;Records []row}
 var data struct{Receipts []receipt};b,e:=os.ReadFile("/tmp/zs-resume/studies/3433/out/result.json");must(e);must(json.Unmarshal(b,&data))
 store:=t.TempDir();s,e:=OpenStore(store);must(e)
 type kept struct{res FATProjectionResult;m receipt;attrs map[string][]byte};var all []kept
 verify:=func(k kept){r,e:=s.FileTreeOpenReader(k.res.Tree,k.res.Generation);must(e);defer r.Close();for _,x:=range k.m.Records{
  p:="/"+x.Path;n,e:=r.Stat(p);must(e);if (n.Type==fs.ModeDir)!=x.Directory||!x.Directory&&n.Size!=x.Size||n.UID!=0||n.GID!=0||!n.Mtime.Equal(time.Unix(0,0)){t.Fatal("projected namespace/attribute",p,n)}
  a,e:=r.Xattrs(p);must(e);if len(a)!=1||a[0].Name!="user.zeros3.fat.entry.v1"||!bytes.Equal(a[0].Value,k.attrs[p]){t.Fatal("raw FAT metadata",p,a)}
  if x.Directory{continue};f,e:=r.Open(p);must(e);h:=sha256.New();got,e:=io.Copy(h,io.NewSectionReader(f,0,x.Size));must(e);if got!=x.Size||fmt.Sprintf("%x",h.Sum(nil))!=x.SHA{t.Fatal("exact file",p)}
 }}
 for _,m:=range data.Receipts{
  p:=filepath.Join("/workspace/scratch/59970b1bf780/zs-fat3433",m.File)
  vr,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);v,e:=s.VolumeOpenFAT(vr.Volume,vr.Gen,0,0);must(e)
  attrs:=map[string][]byte{};var logical int64;for _,r:=range m.Records{n,e:=v.Lookup(r.Path);must(e);attrs["/"+r.Path]=fatProjectionMetadata(n);if !r.Directory{logical+=r.Size}}
  out,e:=s.ProjectFAT(vr.Volume,vr.Gen,FATProjectionOptions{Verify:true});must(e);if out.LogicalBytes!=logical||out.VerifiedBytes!=logical||out.Generation!=1||out.SourceGeneration!=vr.Gen{t.Fatal("receipt",out)}
  k:=kept{out,m,attrs};verify(k);all=append(all,k)
  if m.File=="fat12.img"{
   sub,e:=s.ProjectFAT(vr.Volume,vr.Gen,FATProjectionOptions{Path:"/Nested Dir",Verify:true});must(e);if sub.Files!=1||sub.VerifiedBytes!=36864{t.Fatal("subtree",sub)};must(s.FileTreeDelete(sub.Tree))
   // Local owned generation with invalid root boot marker must not publish.
   fork,e:=s.VolumeFork(vr.Volume,vr.Gen);must(e);w,e:=s.VolumeOpenWriter(fork.Volume,fork.Gen);must(e);_,e=w.WriteAt([]byte{0},510);must(e);bad,e:=w.Commit();must(e);must(w.Close());before,e:=s.FileTrees();must(e);if _,e=s.ProjectFAT(bad.Volume,bad.Gen,FATProjectionOptions{});e==nil{t.Fatal("invalid source")};after,e:=s.FileTrees();must(e);if len(before)!=len(after){t.Fatal("partial projection")};must(s.VolumeDelete(bad.Volume))
  }
  must(v.Close());must(s.VolumeDelete(vr.Volume));t.Logf("actual %s files=%d directories=%d bytes=%d named=%d copied=%d verified=%d",m.File,out.Files,out.Directories,out.LogicalBytes,out.NamedBytes,out.CopiedBytes,out.VerifiedBytes)
 }
 must(s.Close());s,e=OpenStore(store);must(e);defer s.Close();for _,x:=range all{verify(x)};r,e:=s.Verify(true);must(e);if !r.OK(){t.Fatal(r.Issues)}
}
