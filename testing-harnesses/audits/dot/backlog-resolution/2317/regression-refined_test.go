package main
import(
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "testing"
 "time"
)
type groupReceipt2317 struct{ID int;Patch,Test [32]byte}
func TestBacklogActualArtifactGroup2317(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type group struct{patch,test,receipt []byte;id int}
 var groups []group
 for _,id:=range []int{2273,2279,2287,2288,2293,2308,2311,2312}{
  dir:=fmt.Sprintf("/tmp/zs-resume/studies/%d",id)
  p,e:=os.ReadFile(filepath.Join(dir,"native.patch"));must(e);q,e:=os.ReadFile(filepath.Join(dir,"regression_test.go"));must(e)
  receipt,e:=json.Marshal(groupReceipt2317{id,sha256.Sum256(p),sha256.Sum256(q)});must(e)
  groups=append(groups,group{p,q,receipt,id})
 }
 for _,arm:=range []int{0,1}{
  dir:=t.TempDir();s,e:=OpenStore(dir);must(e)
  root,e:=s.FileTreeCreate();must(e);tree:=root.Tree
  apply:=func(id string,head *FileTreeRoot,ops []FileTreeOp)(*FileTreeRoot,error){
   a,e:=s.FileTreeApply(id,FileTreeApplyOptions{Expect:head.Gen,Commitment:head.commit},func(fn func(int,*FileTreeOp)error)error{
     for i:=range ops{if e:=fn(i+1,&ops[i]);e!=nil{return e}};return nil
   });return a.Root,e
  }
  get:=func(r *FileTreeReader,key string)([]byte,error){f,e:=r.Open(key);if e!=nil{return nil,e};return io.ReadAll(io.NewSectionReader(f,0,f.Info.Size))}
  check:=func(id string,gen uint64)(int,bool){
   r,e:=s.FileTreeOpenReader(id,gen);must(e);defer r.Close()
   a,e:=get(r,"native.patch");if e!=nil{return 0,false};b,e:=get(r,"regression_test.go");if e!=nil{return 0,false};c,e:=get(r,"receipt.json");if e!=nil{return 0,false}
   var m groupReceipt2317;must(json.Unmarshal(c,&m));return m.ID,sha256.Sum256(a)==m.Patch&&sha256.Sum256(b)==m.Test
  }
  var complete []uint64;invalid:=0;count:=0;start:=time.Now()
  for _,g:=range groups{
   ops:=[]FileTreeOp{{Op:"put",Path:"native.patch",Data:g.patch},{Op:"put",Path:"regression_test.go",Data:g.test},{Op:"put",Path:"receipt.json",Data:g.receipt}}
   if arm==0{
    for _,op:=range ops{root,e=apply(tree,root,[]FileTreeOp{op});must(e);count++;if _,ok:=check(tree,root.Gen);!ok{invalid++}}
   }else{root,e=apply(tree,root,ops);must(e);count++;if _,ok:=check(tree,root.Gen);!ok{invalid++}}
   actual,ok:=check(tree,root.Gen);if !ok||actual!=g.id{t.Fatal("logical final group",g.id,actual,ok)}
   complete=append(complete,root.Gen)
  }
  dur:=time.Since(start);if arm==1&&invalid!=0||arm==0&&invalid==0{t.Fatal("semantic grouping control",arm,invalid)}
  headBefore:=root.Gen
  // Callback failure is a normal local application abort, not a power-cut simulation.
  stop:=errors.New("fixture intentional transaction abort")
  calls:=0
  _,e=s.FileTreeApply(tree,FileTreeApplyOptions{Expect:root.Gen,Commitment:root.commit},func(fn func(int,*FileTreeOp)error)error{
   calls++
   op:=FileTreeOp{Op:"put",Path:"native.patch",Data:groups[0].patch};if e:=fn(1,&op);e!=nil{return e}
   if calls==1{return nil} // pass native chunk preflight
   return stop // second callback has staged the real change, before commit
  });if !errors.Is(e,stop)||calls!=2{t.Fatal("did not abort after staging",calls,e)}
  stale,e:=s.FileTreeRootAt(tree,complete[0]);must(e)
  if _,e=apply(tree,stale,[]FileTreeOp{{Op:"put",Path:"native.patch",Data:groups[0].patch}});e==nil{t.Fatal("stale expected root accepted")}
  current,e:=s.FileTreeRootAt(tree,0);must(e);if current.Gen!=headBefore{t.Fatal("aborted publication advanced head")}
  _,ok:=check(tree,headBefore);if !ok{t.Fatal("aborted artifact group visible")}
  branch,e:=s.FileTreeFork(tree,complete[1]);must(e)
  if branchID,ok:=check(branch.Tree,branch.Gen);!ok||branchID!=groups[1].id{t.Fatal("exact historical branch",branchID)}
  g:=groups[3];branch,e=apply(branch.Tree,branch,[]FileTreeOp{{Op:"put",Path:"native.patch",Data:g.patch},{Op:"put",Path:"regression_test.go",Data:g.test},{Op:"put",Path:"receipt.json",Data:g.receipt}});must(e)
  if actual,ok:=check(tree,headBefore);!ok||actual!=groups[len(groups)-1].id{t.Fatal("original head changed",actual)}
  s.sealSegments();must(s.Close());s,e=OpenStore(dir);must(e)
  for i,gen:=range complete{actual,ok:=check(tree,gen);if actual!=groups[i].id||!ok{t.Fatal("reopened logical group",i,actual)}}
  if actual,ok:=check(branch.Tree,branch.Gen);!ok||actual!=g.id{t.Fatal("reopened branch",actual)}
  r,e:=s.FileTreeOpenReader(tree,complete[0]);must(e);p,e:=get(r,"native.patch");must(e);if !bytes.Equal(p,groups[0].patch){t.Fatal("reopened exact bytes")};must(r.Close())
  v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
  t.Logf("arm=%d groups=%d committed_generations=%d semantically_incomplete=%d allocated=%d elapsed=%s",arm,len(groups),count,invalid,s.allocatedBytes(),dur)
  must(s.Close())
 }
}
