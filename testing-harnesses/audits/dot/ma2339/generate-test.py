from pathlib import Path
import subprocess,sys
d=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2330'/'generate-test.py'),sys.argv[1],str(d)],check=True)
s=d.read_text().replace('MA2330SignedSidecarLayouts','MA2339ResidentIndexConcurrency').replace('MA2330 row','MA2339 row')
def repl(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
repl('defer ma2328Layout.Store(0)','''oldIndexBudget:=remoteReadIndexCacheBytes
 remoteReadIndexCacheBytes=64<<20
 defer func(){ma2331Ordering.Store(0);remoteReadIndexCacheBytes=oldIndexBudget;ma2339Clear()}()''')
repl('ma2328Layout.Store(uint32(mode))','ma2331Ordering.Store(uint32(mode))')
repl('temp := df23Offload(t, dir, r, remote.URL)','temp := df23Offload(t,dir,r,remote.URL)\n seed,names:=ma2339Alias(t,temp)')
a=s.index('for _, totalBudget');z=s.index('for _, rate',a)
s=s[:a]+'''for _,resident:=range []int{0,2048}{
                                  totalBudget:=int64(8<<20)
                                  chunkCacheDefaultBytes=totalBudget
                               '''+s[z:]
repl('ma2318Purge(ss)','''ma2318Purge(ss)
 ma2339Clear()
 for _,path:=range names[:resident]{
  if seed.readIndex(path)==nil{t.Fatal("valid seed directory absent")}
 }
 if len(remoteReadIndexes.m)!=resident{t.Fatal("metadata cache priming evicted a seed",resident)}
''')
repl('old := rs.snapshot()','old := rs.snapshot()\n indexStart:=ma2339IndexHits.Load()')
a=s.index('idxSlots:=ma2330LayoutCheck');z=s.index('t.Logf(',a)
s=s[:a]+'''indexHits:=ma2339IndexHits.Load()-indexStart
                                                idxSlots:=len(remoteReadIndexes.m)
                                                if idxSlots<resident{t.Fatal("timed run evicted the resident set")}
                                                '''+s[z:]
repl('index_slots=%d alloc=', 'index_slots=%d resident=%d index_hits=%d alloc=')
repl('pendingAtEnd,idxSlots,m1.TotalAlloc', 'pendingAtEnd,idxSlots,resident,indexHits,m1.TotalAlloc')
a=s.index('func ma2330LayoutCheck(')
s=s[:a]+'''
func ma2339Clear(){
 c:=&remoteReadIndexes
 c.Lock()
 c.m,c.order,c.head,c.tail,c.used=map[remoteReadIndexKey]*remoteReadIndex{},nil,nil,nil,0
 c.Unlock()
}
func ma2339Alias(t *testing.T,s *Store)(*remoteBody,[]string){
 var best *remoteBody
 var stub string
 for _,p:=range s.packSnap().packs{
  b:=remoteBodyAt(p.path)
  if b!=nil&&b.side.ReadIndexBytes>0&&(best==nil||b.side.ReadIndexBytes<best.side.ReadIndexBytes){
   best,stub=b,p.path
  }
 }
 if best==nil||best.side.ReadIndexBytes*2048>48<<20{t.Fatal("no seed stub can fit the resident-set control")}
 names:=make([]string,2048);tmp:=t.TempDir()
 for i:=range names{
  names[i]=filepath.Join(tmp,fmt.Sprintf("seed-%05d",i))
  mustOK(t,os.Link(stub,names[i]))
 }
 return best,names
}
'''
d.write_text(s)
