package main
import("crypto/sha256";"encoding/json";"fmt";"io";"os";"os/exec";"path/filepath";"testing")
func TestBacklogNativeSelectedDescendants3786(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var rows []struct{Mode string;Files []struct{Path,SHA string;Size int64};Wire int64;Unknown int}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3786/out/producer.json");must(e);must(json.Unmarshal(b,&rows));if len(rows)!=2{t.Fatal("two possession modes")}
 dir:=t.TempDir();s,e:=OpenStore(dir);must(e)
 type output struct{mode,path string;root *FileTreeRoot;digest [32]byte;bytes int64};var bundles []output
 for _,x:=range rows{
  w,e:=s.fileTreeNew();must(e)
  _,e=w.SyncDir(filepath.Join("/workspace/scratch/59970b1bf780/zs-redacted3786-a",x.Mode),"/",FileTreeSyncOptions{Checksum:true});must(e)
  root,e:=w.Commit();must(e);must(w.Close());if root.Counts.Files!=int64(len(x.Files)){t.Fatal("file count")}
  q,e:=s.FileTreeOpenReader(root.Tree,root.Gen);must(e);h,e:=q.Digest();must(e);must(q.Close())
  p:=filepath.Join(t.TempDir(),x.Mode+".zstree");f,e:=os.Create(p);must(e)
  r,e:=s.FileTreeBundleExport(root.Tree,root.Gen,0,f);must(e);must(f.Sync());must(f.Close())
  bundles=append(bundles,output{x.Mode,p,root,h,r.BundleBytes})
  t.Logf("native mode=%s envelope files=%d source wire=%d complete bundle=%d",x.Mode,len(x.Files),x.Wire,r.BundleBytes)
 }
 z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)};must(s.Close());must(os.RemoveAll(dir))
 target,e:=OpenStore(t.TempDir());must(e);dest:=t.TempDir()
 for _,o:=range bundles{
  f,e:=os.Open(o.path);must(e);r,e:=target.FileTreeBundleImport(f,false);must(e);must(f.Close())
  if r.Root.Tree!=o.root.Tree||r.Root.Gen!=o.root.Gen||r.Root.commit!=o.root.commit||r.BundleBytes!=o.bytes{t.Fatal("receipt")}
 }
 verify:=func(){
  for i,o:=range bundles{
   x:=rows[i];p:=filepath.Join(dest,o.mode);must(os.MkdirAll(p,0700))
   q,e:=target.FileTreeOpenReader(o.root.Tree,o.root.Gen);must(e);h,e:=q.Digest();must(e);if h!=o.digest{t.Fatal("root identity")}
   actual:=0;must(q.Walk("/",func(f FileTreeInfo)error{if f.Type==0{actual++};return nil}));if actual!=len(x.Files){t.Fatal("recipient membership")}
   for _,f:=range x.Files{
    r,e:=q.Open("/"+f.Path);must(e);out,e:=os.Create(filepath.Join(p,f.Path));must(e)
    h:=sha256.New();n,e:=io.Copy(io.MultiWriter(out,h),io.NewSectionReader(r,0,r.Info.Size));must(e);must(out.Close())
    if n!=f.Size||fmt.Sprintf("%x",h.Sum(nil))!=f.SHA{t.Fatal("exact recipient body",f.Path)}
   }
   must(q.Close())
  }
  cmd:=exec.Command("python","studies/3786/preflight.py",dest);cmd.Dir="/tmp/zs-resume";q,e:=cmd.CombinedOutput()
  if e!=nil{t.Fatal(e,string(q))};t.Logf("actual independent physical/SQLite proof: %s",q)
 }
 verify();z,e=target.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)}
 p:=target.root;must(target.Close());target,e=OpenStore(p);must(e);verify();must(target.Close())
}
