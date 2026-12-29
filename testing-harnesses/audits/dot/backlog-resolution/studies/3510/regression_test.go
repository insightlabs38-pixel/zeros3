package main
import("context";"crypto/sha256";"encoding/json";"fmt";"io";"io/fs";"os";"path/filepath";"strings";"testing")
func TestBacklogNativeVerifiedComposeFS3510(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 base:="/workspace/scratch/59970b1bf780";d:=filepath.Join(base,"zs-composefs3503");s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 importDir:=func(path string)*FileTreeRoot{w,e:=s.fileTreeNew();must(e);defer w.Close();_,e=w.SyncDir(path,"/",FileTreeSyncOptions{Checksum:true});must(e);r,e:=w.Commit();must(e);return r}
 objs:=importDir(filepath.Join(d,"objects"));meta:=importDir(filepath.Join(d,"metadata-input"))
 proof:=func(r *FileTreeRoot,p,digest string)ComposeFSFileProof{x,e:=s.FileTreeBuildFSVerity(context.Background(),r.Tree,r.Gen,p,FSVerityOptions{ExpectedDigest:digest});must(e);return ComposeFSFileProof{Tree:r.Tree,Generation:r.Gen,Path:p,HashVolume:x.HashVolume,HashGeneration:x.HashGeneration,Descriptor:x.Descriptor,Digest:x.Digest}}
 type row struct{Profile string;Paths int64;Digest string `json:"fsverity_digest"`;ExternalObjects int64 `json:"external_objects"`};var refs struct{Rows []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3506/out/result.json");must(e);must(json.Unmarshal(b,&refs));bindings:=map[string]ComposeFSFileProof{}
 for _,x:=range refs.Rows{b,e=os.ReadFile(filepath.Join(d,x.Profile+".objects"));must(e);for _,name:=range strings.Fields(string(b)){digest:=strings.ReplaceAll(name,"/","");if _,ok:=bindings[digest];!ok{bindings[digest]=proof(objs,"/"+name,digest)}}}
 if len(bindings)!=6{t.Fatal("actual unique objects",len(bindings))}
 for _,x:=range refs.Rows{source:=filepath.Join(base,"zs-erofs3448/source");if x.Profile=="holdout"{source=filepath.Join(base,"zs-erofs3448/hybrid3495-holdout")};m:=proof(meta,"/"+x.Profile+"-a.cfs",x.Digest);v,e:=s.OpenVerifiedComposeFS(m,bindings);must(e);var count int64
  must(filepath.WalkDir(source,func(p string,z fs.DirEntry,e error)error{if e!=nil{return e};rel,e:=filepath.Rel(source,p);if e!=nil{return e};if rel=="."{return nil};count++;name:="/"+filepath.ToSlash(rel)
   if z.IsDir(){_,e:=v.Lookup(name);return e};if z.Type()&fs.ModeSymlink!=0{a,e:=v.Readlink(name);if e!=nil{return e};b,e:=os.Readlink(p);if e!=nil||a!=b{return fmt.Errorf("symlink %s",name)};return nil}
   f,e:=v.OpenFile(name);if e!=nil{return e};defer f.Close();h:=sha256.New();n,e:=io.Copy(h,io.NewSectionReader(f,0,f.Size()));if e!=nil{return e};src,e:=os.Open(p);if e!=nil{return e};defer src.Close();hh:=sha256.New();k,e:=io.Copy(hh,src);if e!=nil||n!=k||fmt.Sprintf("%x",h.Sum(nil))!=fmt.Sprintf("%x",hh.Sum(nil)){return fmt.Errorf("actual verified bytes %s",name)};return nil}))
  if count!=x.Paths{t.Fatal("actual scope",count,x.Paths)}
  q,e:=v.Lookup("/large.bin");must(e);bad:=m;bad.Digest=strings.Repeat("0",64);if r,e:=s.OpenVerifiedComposeFS(bad,bindings);e==nil{r.Close();t.Fatal("untrusted metadata accepted")}
  missing:=map[string]ComposeFSFileProof{};for k,p:=range bindings{if k!=q.Digest{missing[k]=p}};r,e:=s.OpenVerifiedComposeFS(m,missing);must(e);if f,e:=r.OpenFile("/large.bin");e==nil{f.Close();t.Fatal("missing object proof accepted")};must(r.Close())
  wrong:=bindings[q.Digest];wrong.Generation=0;missing[q.Digest]=wrong;if r,e:=s.OpenVerifiedComposeFS(m,missing);e==nil{r.Close();t.Fatal("implicit latest object accepted")}
  must(v.Close());t.Logf("actual %s verified %d paths through metadata+explicit object proofs, %d distinct image objects",x.Profile,count,x.ExternalObjects)
 }
 z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)}
}
