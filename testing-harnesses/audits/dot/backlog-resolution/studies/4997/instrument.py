import pathlib,sys,hashlib
p=pathlib.Path(sys.argv[1]);b=p.read_bytes()
assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='c0f4c38374ab1800639b49e71c5d56c8a20fa333'
s=b.decode()
a=s.index('func (a *SparseTriangleTileArchive) eachTile(')
z=s.index('\n\tmode := p[0]',a)
old=s[a:z]
assert 'wire, e := sparseFloatArchiveRead' in old
oldbody=old[old.index('\n\twire, e :='):]
# Errors must return nil,error in the raw-frame fetch helper.
raw=oldbody.replace('return e','return nil, e').replace('return fmt.Errorf','return nil, fmt.Errorf')
s=s[:a]+'''func (a *SparseTriangleTileArchive) rawTile4986(f sparseTriangleTileFrame)([]byte,error){'''+raw+'''
 return p,nil
}
func (a *SparseTriangleTileArchive) eachTile(ctx context.Context,f sparseTriangleTileFrame,fn func(row,c,v uint64)error)error{
 p,e:=a.rawTile4986(f);if e!=nil{return e}
 return a.parseTile4986(ctx,f,p,fn)
}
func (a *SparseTriangleTileArchive) parseTile4986(ctx context.Context,f sparseTriangleTileFrame,p []byte,fn func(row,c,v uint64)error)error{'''+s[z:]
a=s.index('func (a *SparseTriangleTileArchive) ReadRows(')
z=s.index('\n\tbad :=',a)
sig=s[a:z]
s=s[:z]+'''
 return a.readRows4986(ctx,requested,maxRows,maxTileSelections,maxEntries,maxPhysical,nil,0)
}
func (a *SparseTriangleTileArchive) readRows4986(ctx context.Context, requested []uint64, maxRows,maxTileSelections int,maxEntries uint64,maxPhysical int64,cache *triangleProofCache4986,block uint64)(SparseFloatArchiveBatch,error){'''+s[z:]
a=s.index('func (a *SparseTriangleTileArchive) readRows4986(')
z=s.index('// VerifyExpanded',a)
part=s[a:z]
needle='''\t\tif f.wire > maxPhysical-out.PhysicalBytes {
\t\t\treturn bad("physical budget")
\t\t}
\t\tif e := a.eachTile(ctx, f, func(r, c, v uint64) error {'''
assert part.count(needle)==1
part=part.replace(needle,'''  var raw []byte
  if cache!=nil{raw=cache.take(j)}
  miss:=raw==nil
  if miss{
   if f.wire>maxPhysical-out.PhysicalBytes{return bad("physical budget")}
   var e error;raw,e=a.rawTile4986(f);if e!=nil{return SparseFloatArchiveBatch{},e}
  }
  if e:=a.parseTile4986(ctx,f,raw,func(r,c,v uint64)error{''')
part=part.replace('\t\tout.PhysicalBytes += f.wire','''  if miss{
   out.PhysicalBytes+=f.wire
   if cache!=nil&&f.tr>block{cache.put(a,j,raw)}
  }''')
s=s[:a]+part+s[z:]
a=s.index('func (a *SparseTriangleTileArchive) VerifyExpanded(')
z=s.index('// VerifiedSparseTriangleTileView',a)
f=s[a:z]
f=f.replace('VerifyExpanded(ctx context.Context, expected *[32]byte, maxTileSelections int, maxBatchEntries uint64, maxPhysical int64)','verifyCached4986(ctx context.Context, expected *[32]byte, maxTileSelections int, maxBatchEntries uint64, maxPhysical int64, cache *triangleProofCache4986)')
f=f.replace('a.ReadRows(ctx, rows, int(s.Span), maxTileSelections, maxBatchEntries, maxPhysical-physical)','a.readRows4986(ctx, rows, int(s.Span), maxTileSelections, maxBatchEntries, maxPhysical-physical,cache,b)')
s+=f+'''
// Test-only private proof-local cache. Cache charges actual retained backing
// capacity plus fixed per-entry allowance, not a heap/RSS guarantee.
type triangleProofCache4986 struct{max,used,peak int64;hits int;m map[int][]byte;trim bool;copied int64}
func(c *triangleProofCache4986)take(j int)[]byte{
 p:=c.m[j];if p!=nil{delete(c.m,j);c.used-=int64(cap(p))+64;c.hits++};return p
}
func(c *triangleProofCache4986)put(a *SparseTriangleTileArchive,j int,p []byte){
 retained:=cap(p)
 if c.trim && cap(p)>len(p){retained=len(p)}
 charge:=int64(retained)+64
 if charge>c.max{return}
 if c.m==nil{c.m=map[int][]byte{}}
 need:=c.used+charge-c.max
 if need>0{
  // Only evict tiles whose second consumer is farther away; choose largest
  // consumers first, stable full ordering for equal destinations.
  ids:=make([]int,0,len(c.m));for i:=range c.m{if a.frames[i].tr>a.frames[j].tr{ids=append(ids,i)}}
  sort.Slice(ids,func(i,k int)bool{x,y:=ids[i],ids[k];if a.frames[x].tr!=a.frames[y].tr{return a.frames[x].tr>a.frames[y].tr};return x>y})
  var gain int64;count:=0
  for _,i:=range ids{gain+=int64(cap(c.m[i]))+64;count++;if gain>=need{break}}
  if gain<need{return}
  for _,i:=range ids[:count]{c.used-=int64(cap(c.m[i]))+64;delete(c.m,i)}
 }
 if retained<cap(p){q:=make([]byte,len(p));copy(q,p);p=q;c.copied+=int64(len(p))}
 c.m[j]=p;c.used+=charge;c.peak=max(c.peak,c.used)
}
'''
p.write_text(s)
