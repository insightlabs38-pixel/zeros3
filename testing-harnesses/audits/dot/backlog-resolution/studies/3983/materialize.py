from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text()
anchor='// ftNeedsOf is ftNeeds in the order of the map\'s keys, by file and offset, with repeats. The map nodes among them are noted in inner.'
assert old.count(anchor)==1
part=r'''
// FileTreePlanRoot names an explicit immutable local generation. The
// commitment is mandatory; a physical pack layout is not a root identity.
type FileTreePlanRoot struct{
 Tree string
 Generation uint64
 Commitment [32]byte
}
type FileTreeNamedChunk struct{
 SHA [32]byte
 Length uint32
}

// FileTreeHeldRootsPlan is an exact named requirement difference, not a
// transfer, availability certificate, or authorization to remove data.
type FileTreeHeldRootsPlan struct{
 Target FileTreePlanRoot
 Held []FileTreePlanRoot
 NamedChunks,NamedBytes,MissingBytes int64
 Missing []FileTreeNamedChunk
}

// FileTreePlanHeldRoots computes the target's complete ordinary named closure
// minus the union of supplied local immutable root closures. The current
// single-base bundle wire format remains unchanged; the result does not
// imply a receiver actually holds these bytes. Exact full closure traversals
// are required, including when shared map nodes contain aliased chunk names.
// maxOutputChunks optionally bounds returned names, after traversal. The
// context is checked between root traversals and while constructing output.
func (s *Store) FileTreePlanHeldRoots(ctx context.Context,target FileTreePlanRoot,held []FileTreePlanRoot,maxOutputChunks int)(out FileTreeHeldRootsPlan,err error){
 fail:=func(e error)(FileTreeHeldRootsPlan,error){return FileTreeHeldRootsPlan{},e}
 if maxOutputChunks<0{return fail(fmt.Errorf("negative held-root plan budget"))}
 if e:=ctx.Err();e!=nil{return fail(e)}
 var readers []*FileTreeReader
 defer func(){for _,r:=range readers{r.Close()}}()
 open:=func(id FileTreePlanRoot)(*FileTreeRoot,error){
  if id.Tree==""||id.Generation==0||id.Commitment==([32]byte{}){return nil,fmt.Errorf("held-root plan needs explicit identity")}
  r,e:=s.FileTreeOpenReader(id.Tree,id.Generation);if e!=nil{return nil,e}
  readers=append(readers,r)
  if r.root.Commitment()!=id.Commitment{return nil,fmt.Errorf("held-root plan commitment mismatch")}
  return r.root,nil
 }
 r,e:=open(target);if e!=nil{return fail(e)}
 need,e:=s.ftNeeds(r,nil);if e!=nil{return fail(e)}
 out.Target=target;out.Held=slices.Clone(held);out.NamedChunks=int64(len(need))
 for _,n:=range need{
  if out.NamedBytes>math.MaxInt64-int64(n.length){return fail(fmt.Errorf("held-root plan overflow"))}
  out.NamedBytes+=int64(n.length)
 }
 done:=map[FileTreePlanRoot]bool{}
 for _,id:=range held{
  if e:=ctx.Err();e!=nil{return fail(e)}
  if done[id]{continue}
  other,e:=open(id);if e!=nil{return fail(e)};done[id]=true
  have,e:=s.ftNeeds(other,nil);if e!=nil{return fail(e)}
  j,k:=0,0
  for _,n:=range need{
   for j<len(have)&&bytes.Compare(have[j].sha[:],n.sha[:])<0{j++}
   if j<len(have)&&have[j].sha==n.sha{
    if have[j].length!=n.length{return fail(fmt.Errorf("held-root plan name length mismatch"))};continue
   }
   need[k]=n;k++
  }
  need=need[:k]
 }
 if maxOutputChunks>0&&len(need)>maxOutputChunks{return fail(fmt.Errorf("held-root plan output budget"))}
 out.Missing=make([]FileTreeNamedChunk,0,len(need))
 for _,n:=range need{
  if e:=ctx.Err();e!=nil{return fail(e)}
  if out.MissingBytes>math.MaxInt64-int64(n.length){return fail(fmt.Errorf("held-root plan overflow"))}
  out.MissingBytes+=int64(n.length)
  out.Missing=append(out.Missing,FileTreeNamedChunk{SHA:n.sha,Length:n.length})
 }
 if e:=ctx.Err();e!=nil{return fail(e)}
 return out,nil
}

'''
part=subprocess.check_output(['gofmt'],input=('package main\n'+part).encode()).decode().split('package main\n',1)[1].strip('\n')+'\n\n'
new=old.replace(anchor,part+anchor)
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
