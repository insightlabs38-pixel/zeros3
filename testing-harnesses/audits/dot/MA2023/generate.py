from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def swap(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
def region(a,b,x,y):
 global s
 i=s.index(a);j=s.index(b,i)
 assert s[i:j].count(x)==1,(x,s[i:j].count(x))
 s=s[:i]+s[i:j].replace(x,y,1)+s[j:]

swap('return verifyPackFileSeed(path, accept, damaged, false)','return verifyPackFileSeed(path, accept, damaged, false)')
a='func verifyPackFileSeed(path string, accept func(packEntry, []byte, []byte) bool, damaged func(string, int, packEntry, error), seed bool) (packInfo, []packEntry, error) {'
swap(a,a+'''
 return verifyPackFileSeedPolicy(path,accept,damaged,seed,false)
}
'''+a.replace('verifyPackFileSeed(', 'verifyPackFileSeedPolicy(').replace('seed bool','seed,noEvict bool'))
swap('f.seed = seed','f.seed, f.ma2023NoEvict = seed,noEvict')
swap('type reachOpts struct {','type reachOpts struct {\n ma2023NoEvict bool')
swap('bad, remote := s.checkChunksProven(tbl, deep)','bad, remote := s.checkChunksProvenPolicy(tbl, deep,o.ma2023NoEvict)')
a='func (s *Store) checkChunksProven(tbl *digestTable, deep bool) ([]chunkFailure, map[string]error) {'
swap(a,a+'''
 return s.checkChunksProvenPolicy(tbl,deep,false)
}
'''+a.replace('checkChunksProven(', 'checkChunksProvenPolicy(').replace('deep bool','deep,noEvict bool'))
swap('proven, remote = s.proveRemotePacks(tbl)','proven, remote = s.proveRemotePacksPolicy(tbl,noEvict)')
region('func (s *Store) checkChunksProvenPolicy','func (s *Store) proveRemotePacks','return &packHandles{}','return &packHandles{ma2023NoEvict:noEvict}')
a='func (s *Store) proveRemotePacks(tbl *digestTable) ([]bool, map[string]error) {'
swap(a,a+'''
 return s.proveRemotePacksPolicy(tbl,false)
}
'''+a.replace('proveRemotePacks(tbl *digestTable)', 'proveRemotePacksPolicy(tbl *digestTable,noEvict bool)'))
swap('verifyPackFileSeed(st.packs[packs[k]].path, nil, nil, true)','verifyPackFileSeedPolicy(st.packs[packs[k]].path,nil,nil,true,noEvict)')
a='func (s *Store) Verify(deep bool) (VerifyResult, error) {'
swap(a,a+'''
 return s.ma2023Verify(deep,false)
}
'''+a.replace('Verify(deep bool)', 'ma2023Verify(deep,noEvict bool)'))
swap('reachOpts{deep: deep, keepManifests: deep}','reachOpts{deep:deep,keepManifests:deep,ma2023NoEvict:noEvict}')
swap('s.verifyWholeObjects(&rr, &res)','s.verifyWholeObjectsPolicy(&rr,&res,noEvict)')
a='func (s *Store) verifyWholeObjects(rr *reachabilityResult, res *VerifyResult) {'
swap(a,a+'''
 s.verifyWholeObjectsPolicy(rr,res,false)
}
'''+a.replace('verifyWholeObjects(rr *reachabilityResult, res *VerifyResult)','verifyWholeObjectsPolicy(rr *reachabilityResult,res *VerifyResult,noEvict bool)'))
region('func (s *Store) verifyWholeObjectsPolicy','// 13b. Store locking','return &packHandles{}','return &packHandles{ma2023NoEvict:noEvict}')

swap("type packHandles struct {","type packHandles struct {\n ma2023NoEvict bool")
swap("type packFile struct {","type packFile struct {\n ma2023NoEvict bool")
region("func (h *packHandles) open(","// readPackedH","h.st = st","f.ma2023NoEvict = h.ma2023NoEvict\n h.st = st")
swap("func (f *packFile) ReadAt(p []byte, off int64) (int, error) {",'''type ma2023NoEvictKey struct{}
var ma2023DemandContext=context.WithValue(context.Background(),ma2023NoEvictKey{},true)
var ma2023BackgroundContext=context.WithValue(remoteBackgroundCtx,ma2023NoEvictKey{},true)
func (f *packFile) ReadAt(p []byte, off int64) (int, error) {''')
region("func (f *packFile) ReadAt","// refetch handles","return f.body.readAt(f.File, p, off, f.cached)",'''if f.ma2023NoEvict{return f.body.readAtCtx(ma2023DemandContext,f.File,p,off,f.cached)}
return f.body.readAt(f.File,p,off,f.cached)''')
swap('ctx, cancel := context.WithCancel(remoteBackgroundCtx)','''scanCtx:=remoteBackgroundCtx
 if f.ma2023NoEvict{scanCtx=ma2023BackgroundContext}
 ctx, cancel := context.WithCancel(scanCtx)''')
swap('st.seed(b.side.Key, b.side.ObjectSize, b.side.Offset+at, seg[:k])','st.seedPolicy(b.side.Key,b.side.ObjectSize,b.side.Offset+at,seg[:k],ctx.Value(ma2023NoEvictKey{})!=nil)')
a='func (r *remoteStore) seed(key string, size, off int64, data []byte) {'
swap(a,a+'''
 r.seedPolicy(key,size,off,data,false)
}
'''+a.replace('seed(', 'seedPolicy(').replace('data []byte)', 'data []byte,noEvict bool)'))
region('func (r *remoteStore) seedPolicy','// settle publishes','r.disk.put(name, idx, p.data)','r.disk.putPolicy(name,idx,p.data,noEvict)')
swap('r.disk.put(name, run[i].k.idx, run[i].data)','r.disk.putPolicy(name,run[i].k.idx,run[i].data,ctx.Value(ma2023NoEvictKey{})!=nil)')
swap('r.readahead(key, size, off, off+int64(len(p)), len(owned) > 0)','r.readaheadPolicy(key,size,off,off+int64(len(p)),len(owned)>0,noEvict)')
swap('if remoteReadahead {\n\t\tr.readaheadPolicy','noEvict:=ctx.Value(ma2023NoEvictKey{})!=nil\n if remoteReadahead {\n\t\tr.readaheadPolicy')
swap('r.fill(context.Background(), key, size, pages, owned, first)','''fillCtx:=context.Background()
  if noEvict{fillCtx=ma2023DemandContext}
  r.fill(fillCtx,key,size,pages,owned,first)''')
a='func (r *remoteStore) readahead(key string, size, off, end int64, miss bool) {'
swap(a,a+'''
 r.readaheadPolicy(key,size,off,end,miss,false)
}
'''+a.replace('readahead(', 'readaheadPolicy(').replace('miss bool','miss,noEvict bool'))
swap('r.prefetch(key, size, [][2]int64{{lo, hi}})','r.prefetchPolicy(key,size,[][2]int64{{lo,hi}},noEvict)')
a='func (r *remoteStore) prefetch(key string, size int64, ranges [][2]int64) {'
swap(a,a+'''
 r.prefetchPolicy(key,size,ranges,false)
}
'''+a.replace('prefetch(', 'prefetchPolicy(').replace('ranges [][2]int64)', 'ranges [][2]int64,noEvict bool)'))
swap('r.fill(remoteBackgroundCtx, key, size, pages, owned, first)','''fillCtx:=remoteBackgroundCtx
 if noEvict{fillCtx=ma2023BackgroundContext}
 r.fill(fillCtx,key,size,pages,owned,first)''')
a='func (c *remoteDiskCache) put(name string, idx int64, data []byte) {'
swap(a,a+'''
 c.putPolicy(name,idx,data,false)
}

func (c *remoteDiskCache) putPolicy(name string,idx int64,data []byte,noEvict bool){
 if noEvict{
  if !cacheSpare(c.dir,c.slot()){return}
  c.mu.Lock()
  room:=c.used+c.slot()<=c.limit
  c.mu.Unlock()
  if !room{return}
 }
''')
region('func (c *remoteDiskCache) putPolicy','// drop clears page','c.evictTo(name, c.limit*9/10)','if !noEvict {c.evictTo(name,c.limit*9/10)}')
region('func (c *remoteDiskCache) putPolicy','// drop clears page','if !cacheSpare(c.dir, c.slot()) {\n\t\t// The filesystem','if !cacheSpare(c.dir,c.slot()){\n if noEvict{return}\n // The filesystem')
p.write_text(s)

t=Path("ma2018/src/ma2018_test.go").read_text().replace("ma2018","ma2023").replace("MA2018","MA2023")
t=t.replace('defer func() { remoteCacheBytes = oldMem; ma2023Admission.Store(0) }()', 'defer func() {remoteCacheBytes=oldMem}()')
t=t.replace('step := range 3','step := range 2').replace('[]int{0, 2, 3}[(rep+step)%3]','[]int{0, 3}[(rep+step)%2]')
t=t.replace('ma2023Admission.Store(int64(mode))','').replace('ma2023Admission.Store(0)','')
t=t.replace('vr, e := s.Verify(true)','vr, e := s.ma2023Verify(true,mode==3)')
Path("ma2023/ma2023_test.go").write_text(t)
