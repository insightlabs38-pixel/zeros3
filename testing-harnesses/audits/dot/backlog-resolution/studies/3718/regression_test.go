package main
import("crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"os";"path/filepath";"sort";"testing")
func TestBacklogNativeWorkspacePhysicalClosure3718(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 base:="/workspace/scratch/59970b1bf780/zs-workset3718"
 type row struct{Path,SHA string;Size int64}
 var files []row;raw,e:=os.ReadFile(filepath.Join(base,"manifest.json"));must(e);must(json.Unmarshal(raw,&files));if len(files)!=1050{t.Fatal("actual stdlib manifest",len(files))}
 s,e:=OpenStore(t.TempDir());must(e);defer func(){if s!=nil{s.Close()}}();w,e:=s.fileTreeNew();must(e);_,e=w.SyncDir(filepath.Join(base,"source"),"/",FileTreeSyncOptions{Checksum:true});must(e);root,e:=w.Commit();must(e);must(w.Close())
 r,e:=s.FileTreeOpenReader(root.Tree,root.Gen);must(e)
 type physicalFile struct{Path string;SHA string;Logical,Inline,Holes int64;Chunks []string}
 type physicalChunk struct{SHA string;Raw,Stored int64;Codec byte}
 var paths []physicalFile
 sets:=map[string]physicalFile{};lengths:=map[[32]byte]int64{}
 for _,x:=range files{
  f,e:=r.Open("/"+x.Path);must(e);h:=sha256.New();n,e:=io.Copy(h,io.NewSectionReader(f,0,f.Info.Size));must(e)
  if n!=x.Size||hex.EncodeToString(h.Sum(nil))!=x.SHA{t.Fatal("actual full file",x.Path)}
  ext,e:=r.st.view.extents(f.Info.Ino,0,f.Info.Size);must(e);z:=physicalFile{Path:x.Path,SHA:x.SHA,Logical:n};var covered int64;unique:=map[[32]byte]bool{}
  for _,q:=range ext{covered+=q.n;if q.flags==ftInline{z.Inline+=q.n};q.chunks(func(h [32]byte,n int64){if old,ok:=lengths[h];ok&&old!=n{t.Fatal("native chunk geometry")};lengths[h]=n;if !unique[h]{z.Chunks=append(z.Chunks,fmt.Sprintf("%x",h));unique[h]=true}})}
  if covered>n{t.Fatal("extent geometry")};z.Holes=n-covered;sort.Strings(z.Chunks);paths=append(paths,z);sets[x.Path]=z
 }
 must(r.Close());s.sealSegments()
 var chunks []physicalChunk;by:=map[string]physicalChunk{}
 for h,n:=range lengths{loc,ok:=s.packLookup(h);var raw []byte;var stored int64;codec:=byte(255);if ok{raw,e=s.readPacked(h,loc);codec=loc.codec;stored=int64(loc.stored)}else{raw,e=s.readLoose(h);stored=int64(len(raw))};must(e);if int64(len(raw))!=n||sha256.Sum256(raw)!=h{t.Fatal("verified native physical chunk")}
  q:=physicalChunk{fmt.Sprintf("%x",h),n,stored,codec};chunks=append(chunks,q);by[q.SHA]=q
 };sort.Slice(chunks,func(i,j int)bool{return chunks[i].SHA<chunks[j].SHA})
 var task struct{Tasks []struct{Task string;Paths []row}}
 data,e:=os.ReadFile("/tmp/zs-resume/studies/3716/out/result.json");must(e);must(json.Unmarshal(data,&task));if len(task.Tasks)!=18{t.Fatal("actual task traces")}
 for _,t0:=range task.Tasks{u:=map[string]bool{};var logical,inline,holes,stored,raw int64;for _,x:=range t0.Paths{f,ok:=sets[x.Path];if !ok||f.SHA!=x.SHA||f.Logical!=x.Size{t.Fatal("task exact source bind",t0.Task,x.Path)};logical+=f.Logical;inline+=f.Inline;holes+=f.Holes;for _,h:=range f.Chunks{u[h]=true}}
  for h:=range u{q:=by[h];stored+=q.Stored;raw+=q.Raw};t.Logf("actual native task=%s paths=%d logical=%d inline=%d holes=%d uniqueChunk=%d raw=%d stored=%d",t0.Task,len(t0.Paths),logical,inline,holes,len(u),raw,stored)}
 z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)}
 out,e:=json.Marshal(struct{Files []physicalFile;Chunks []physicalChunk}{paths,chunks});must(e);must(os.WriteFile("/tmp/zs-resume/studies/3718/out/native-closure.json",out,0600))
 // Verify all selected bytes after ordinary native reopen through the exact pinned root.
 storePath:=s.root;must(s.Close());s=nil;s,e=OpenStore(storePath);must(e);r,e=s.FileTreeOpenReader(root.Tree,root.Gen);must(e);defer r.Close()
 for _,t0:=range task.Tasks{for _,x:=range t0.Paths{f,e:=r.Open("/"+x.Path);must(e);h:=sha256.New();n,e:=io.Copy(h,io.NewSectionReader(f,0,f.Info.Size));must(e);if n!=x.Size||hex.EncodeToString(h.Sum(nil))!=x.SHA{t.Fatal("reopen exact selected",t0.Task,x.Path)}}}
}
