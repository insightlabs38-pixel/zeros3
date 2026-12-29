from pathlib import Path
import sys,difflib,subprocess
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text()
a=old.index('// get shares in-flight builds. Only completed, retained entries join the eviction list.')
b=old.index('// AuthorityMigrate admits',a)
before=old[a:b]
assert 'e.cost = int64(cap(x.table)+cap(x.bloom))*8 + int64(cap(b))' in before
part=r'''
// detachSource releases only the cache's reference to a completed stepped
// index's immutable source backing. Existing users keep their original index
// and source; never mutate an index that a matcher can still hold. Under
// pressure a later caller can bind a freshly verified identical source.
func (e *authIdxEnt) detachSource()int64{
 if e.x==nil||e.x.step==0||len(e.x.bases)!=1{return 0}
 n:=int64(cap(e.x.bases[0]))
 if n==0{return 0}
 x:=*e.x;x.bases=nil;e.x=&x;e.cost-=n
 return n
}

// get shares in-flight builds. Only completed, retained entries join the eviction list.
// Retain the source in the ordinary low-pressure case; on pressure, before
// evicting a completed stepped table release retained source references. The
// charged budget covers cache-owned backing, not already-issued readers.
func (c *authIdxCache) get(sha [32]byte,b []byte,p dwDcoreParams)(*dwDcoreIndex,error){
 c.gets.Add(1)
 c.mu.Lock()
 e:=c.m[sha]
 if e==nil{e=&authIdxEnt{};c.m[sha]=e}else if i:=slices.Index(c.order,sha);i>=0{c.order=append(slices.Delete(c.order,i,i+1),sha)}
 c.mu.Unlock()
 verified:=false
 e.once.Do(func(){
  // A stepped table can later outlive its source. Validate the named
  // source before its first build, outside the cache lock.
  var x *dwDcoreIndex
  var err error
  if p.Step>0{
   if sha256.Sum256(b)!=sha{err=errAuthMismatch}else{verified=true}
  }
  if err==nil{x,err=dwDcoreBuildIndex([][]byte{b},p)}
  c.mu.Lock();defer c.mu.Unlock()
  e.x,e.err=x,err
  if err!=nil{delete(c.m,sha);return}
  e.cost=int64(cap(x.table)+cap(x.bloom))*8+int64(cap(b))
  // A large full index may fit after detaching its source backing. Avoid
  // perturbing the ordinary cache if even its table cannot be admitted.
  if e.cost>c.budget{e.detachSource()}
  if e.cost>c.budget{delete(c.m,sha);return}
  if c.used+e.cost>c.budget{
   for _,old:=range c.order{
    c.used-=c.m[old].detachSource()
    if c.used+e.cost<=c.budget{break}
   }
   if c.used+e.cost>c.budget{e.detachSource()}
  }
  for c.used+e.cost>c.budget{
   old:=c.order[0];c.order=c.order[1:];c.used-=c.m[old].cost;delete(c.m,old)
  }
  c.order=append(c.order,sha);c.used+=e.cost
 })
 c.mu.Lock();x,err:=e.x,e.err;c.mu.Unlock()
 if err!=nil{return nil,err}
 if len(x.bases)!=0{return x,nil}
 // The detached table describes immutable contents, not an arbitrary slice.
 // Full verification is required on the new binding even on a table hit.
 if x.p!=p||int64(len(b))!=x.total||!verified&&sha256.Sum256(b)!=sha{return nil,errAuthMismatch}
 view:=*x;view.bases=[][]byte{b};return &view,nil
}

'''
part=subprocess.check_output(['gofmt'],input=('package main\n'+part).encode()).decode().split('package main\n',1)[1].strip('\n')+'\n\n'
new=old[:a]+part+old[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
