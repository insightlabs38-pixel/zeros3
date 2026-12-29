package main
import("crypto/sha256";"encoding/json";"fmt";"io";"os";"os/exec";"path/filepath";"testing")
func TestBacklogNativeCheckpointClosure3782(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3781/out/result.json");must(e)
 type file struct{Path,SHA string;Size int64;Cut,Shard int}
 var rows []struct{Seed int;Selected []file;SelectedCut int `json:"selected_cut"`;ManifestSHA string `json:"manifest_sha"`;ManifestSize int64 `json:"manifest_size"`;Records []struct{Target int;SHA string}}
 must(json.Unmarshal(b,&rows))
 for _,x:=range rows{t.Run(fmt.Sprint(x.Seed),func(t *testing.T){
  expected:="";for _,r:=range x.Records{if r.Target==x.SelectedCut{expected=r.SHA}};if expected==""{t.Fatal("producer target")}
  dir:=t.TempDir();s,e:=OpenStore(dir);must(e)
  w,e:=s.fileTreeNew();must(e)
  base:=filepath.Join("/workspace/scratch/59970b1bf780/zs-checkpoint3781-a",fmt.Sprint(x.Seed))
  _,e=w.SyncDir(base,"/",FileTreeSyncOptions{Checksum:true});must(e)
  root,e:=w.Commit();must(e);must(w.Close())
  if root.Counts.Files!=int64(len(x.Selected)+1){t.Fatal("exact dependency files")}
  q,e:=s.FileTreeOpenReader(root.Tree,root.Gen);must(e);digest,e:=q.Digest();must(e);must(q.Close())
  bundle:=filepath.Join(t.TempDir(),"closure.zstree");f,e:=os.Create(bundle);must(e)
  r,e:=s.FileTreeBundleExport(root.Tree,root.Gen,0,f);must(e);must(f.Sync());must(f.Close())
  z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)};must(s.Close())
  // Retire only this private native source store, not the producer fixtures.
  must(os.RemoveAll(dir))
  target,e:=OpenStore(t.TempDir());must(e)
  f,e=os.Open(bundle);must(e);receipt,e:=target.FileTreeBundleImport(f,false);must(e);must(f.Close())
  if receipt.Root.Tree!=root.Tree||receipt.Root.Gen!=root.Gen||receipt.Root.commit!=root.commit||receipt.BundleBytes!=r.BundleBytes{t.Fatal("bundle identity")}
  dest:=t.TempDir()
  verify:=func(){
   q,e:=target.FileTreeOpenReader(receipt.Root.Tree,receipt.Root.Gen);must(e);h,e:=q.Digest();must(e);if h!=digest{t.Fatal("native tree identity")}
   actual:=0;must(q.Walk("/",func(x FileTreeInfo)error{if x.Type==0{actual++};return nil}));if actual!=len(x.Selected)+1{t.Fatal("extra dependency files")}
   files:=append(append([]file(nil),x.Selected...),file{Path:"manifest.json",SHA:x.ManifestSHA,Size:x.ManifestSize})
   for _,p:=range files{
    f,e:=q.Open("/"+p.Path);must(e);o,e:=os.Create(filepath.Join(dest,p.Path));must(e);h:=sha256.New()
    n,e:=io.Copy(io.MultiWriter(o,h),io.NewSectionReader(f,0,f.Info.Size));must(e);must(o.Close());if n!=p.Size||fmt.Sprintf("%x",h.Sum(nil))!=p.SHA{t.Fatal("exact portable body",p.Path)}
   }
   must(q.Close());output,e:=exec.Command("python","/tmp/zs-resume/studies/3782/restore.py",dest,expected).CombinedOutput();if e!=nil{t.Fatal(e,string(output))}
   t.Logf("portable %d actual bundle=%d independent restore=%s",x.Seed,r.BundleBytes,output)
   // Removing a selected predecessor only from the temporary extracted
   // private directory must make external semantic recovery fail.
   var old string;for _,p:=range x.Selected{if p.Cut<x.SelectedCut{old=p.Path;break}}
   if old==""{t.Fatal("missing predecessor fixture")};must(os.Remove(filepath.Join(dest,old)))
   if _,e=exec.Command("python","/tmp/zs-resume/studies/3782/restore.py",dest,expected).CombinedOutput();e==nil{t.Fatal("incomplete closure accepted")}
  }
  verify();z,e=target.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)}
  tr:=target.root;must(target.Close());target,e=OpenStore(tr);must(e);verify();must(target.Close())
 })}
}
