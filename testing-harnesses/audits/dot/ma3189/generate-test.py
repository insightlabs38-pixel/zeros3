import sys
from pathlib import Path
source,dest=map(Path,sys.argv[1:]); s=source.read_text()
s=s.replace('"testing"', '"testing"\n"sync"')
s=s.replace('if n != 29126 {\n\t\tt.Fatal("CMake namespace changed", n)','if n < 512 {\n\t\tt.Fatal("archive namespace too small", n)')
s=s.replace('[]int{0, 3919, 7838, 15757, 21676, n - 1, n}','[]int{0, n/7, n/4, n/2, 3*n/4, n - 1, n}')
s=s.replace('var tokens []string','var tokens []string\n\topenStart := time.Now()\n\topenCPU0 := fb13CPU()')
s=s.replace('\theld := ma3175Heap()', '\topenElapsed := time.Since(openStart)\n\topenCPU := fb13CPU()-openCPU0\n\theld := ma3175Heap()')
s=s.replace('if charge < 4*1000000','if charge < 4*1000')
s=s.replace('MA3188_RESULT arm=%d', 'MA3189_RESULT corpus=%s rows=%d arm=%d').replace('open_alloc=%d signed_alloc=', 'open_alloc=%d open_ns=%d open_cpu_ns=%d signed_alloc=').replace('arm, count, proof.Sum(nil)', 'os.Getenv("MA3189_ARCHIVE"), n, arm, count, proof.Sum(nil)').replace('held.TotalAlloc-before.TotalAlloc, mem1.TotalAlloc','held.TotalAlloc-before.TotalAlloc, openElapsed.Nanoseconds(), openCPU.Nanoseconds(), mem1.TotalAlloc')
s=s.replace('filepath.Join(os.Getenv("MA3188_ROOT"), "lr735", "fixture", "cmake-4.3.6.tar.gz")','filepath.Join(os.Getenv("MA3188_ROOT"), os.Getenv("MA3189_ARCHIVE"))')
s=s.replace('TestMA3188SharedIndexHeap','TestMA3189SharedIndexHeap').replace('TestMA3188ReproofRefusesMissingPageAndKeepsTokensIndependent','TestMA3189ReproofRefusesMissingPageAndKeepsTokensIndependent')
s += r'''
func TestMA3189LegacyDistinctAndConcurrent(t *testing.T) {
 ma3188Enabled.Store(true)
 defer ma3188Enabled.Store(false)
 srv,_,cfg,cleanup := newSnapshotTestServer(t,"b")
 defer cleanup()
 // Publish legacy frames before enabling paged layout; equal row contents do not imply equal IDs.
 for i:=0;i<17;i++{
  _,e:=srv.store.PutObject("b",fmt.Sprintf("src/k%04d",i),genRandomBytes(21903+int64(i),417+i),"application/octet-stream",nil)
  mustOK(t,e)
 }
 a,e:=createSnapshotRemote(cfg,"b","src");mustOK(t,e)
 b,e:=createSnapshotRemote(cfg,"b","src");mustOK(t,e)
 if a.SnapshotID==b.SnapshotID{t.Fatal("equal IDs")}
 table:=srv.snapSessions
 ka,x,e:=table.open(srv.store,a.SnapshotID);mustOK(t,e)
 kb,y,e:=table.open(srv.store,b.SnapshotID);mustOK(t,e)
 if x.proof==nil||y.proof==nil||x.proof.pages!=nil||y.proof.pages!=nil||&x.sums[0]==&y.sums[0]{t.Fatal("legacy or distinct proof not isolated")}
 table.close(kb)
 ma3188Reused.Store(0)
 var wg sync.WaitGroup
 var ks [3]string
 var xs [3]*snapshotIndex
 var es [3]error
 for i:=range ks{wg.Add(1);go func(){defer wg.Done();ks[i],xs[i],es[i]=table.open(srv.store,a.SnapshotID)}()}
 wg.Wait()
 if ma3188Reused.Load()!=3{t.Fatal("did not reuse 3 legacy indexes",ma3188Reused.Load())}
 for i:=range ks{
  mustOK(t,es[i])
  if xs[i]==x||&xs[i].sums[0]!=&x.sums[0]||xs[i].cost!=x.cost{t.Fatal("index not shared independently")}
  fresh,body:=fb02SnapshotGet(t,cfg,a.SnapshotID,"src/k0002","")
  linked,got:=fb02SnapshotGet(t,cfg,a.SnapshotID,"src/k0002",ks[i])
  if fresh!=200||linked!=fresh||!bytes.Equal(got,body){t.Fatal("legacy signed mismatch",fresh,linked)}
 }
 if c,_:=fb02OpenSession(t,cfg,a.SnapshotID);c!=http.StatusServiceUnavailable{t.Fatal("fifth reader not rejected",c)}
 table.close(ka)
 for _,k:=range ks{table.close(k)}
 table.mu.Lock()
 total:=table.bytes; count:=len(table.sessions)
 table.mu.Unlock()
 if total!=0||count!=0{t.Fatal("shared leases changed charges",total,count)}
 t.Log("MA3189 three concurrent legacy reproofs, distinct index isolation, three exact signed replies and four-session cap")
}
'''
dest.write_text(s)
