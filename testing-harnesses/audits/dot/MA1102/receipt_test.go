package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "runtime"
 "testing"
 "time"
)

func TestMA1102ServingAdmission(t *testing.T){
 l:=newAuthLab(t)
 var wants [][]byte
 ids:=map[[32]byte]bool{}
 for j:=0;j<12;j++{
  b,e:=os.ReadFile(fmt.Sprintf("../cold/wide-%02d.parquet",j));mustOK(t,e)
  want:=sha256.Sum256(b)
  k:=fmt.Sprintf("p%d.parquet",j);l.put(k,b)
  root,_,e:=l.s.repConstructAt(l.man(k),nil,nil,0,true);mustOK(t,e)
  if ids[root.Rep]{t.Fatal("fixture must create a different metadata root",j)}
  ids[root.Rep]=true
  mustOK(t,l.s.authPublish(&authRecord{SHA:want,Size:int64(len(b)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
  wants=append(wants,b)
 }
 l.reclaim()
 rd:=gf2SignedReader(t,l)
 _=rd("p0.parquet",0,16)
 rc:=l.s.repCache()
 rc.mu.Lock();prior:=rc.max;rc.max=4<<20;rc.mu.Unlock()
 defer func(){rc.purge();rc.mu.Lock();rc.max=prior;rc.mu.Unlock();ma1102ResetObs()}()
 for _,shape:=range []string{"cold","hot-pair","scan-return","mixed"}{
  var keys []int
  switch shape{
  case "cold":for i:=0;i<12;i++{keys=append(keys,i)}
  case "hot-pair":for i:=0;i<36;i++{keys=append(keys,i%2)}
  case "scan-return":
   for i:=0;i<24;i++{keys=append(keys,i%2)}
   for i:=2;i<12;i++{keys=append(keys,i)}
   for i:=0;i<24;i++{keys=append(keys,i%2)}
  case "mixed":for i:=0;i<48;i++{key:=i%2;if i%4==0{key=(i/4)%12};keys=append(keys,key)}
  }
  for r,order:=range [][]int64{{0,3,4,0},{4,0,3,0},{0,4,3,0}}{
   for _,m:=range order{
    rc.purge();ma1102ResetObs()
    ma1102Mode.Store(m);ma1102Hits.Store(0);ma1102Misses.Store(0);ma1102Admitted.Store(0);ma1102Deferred.Store(0);ma1102Rejects.Store(0)
    runtime.GC()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now();c0:=ma1102CPU()
    for j,i:=range keys{
     raw:=wants[i]
     off:=(j*93843+r*31)%(len(raw)-4096)
     if got:=rd(fmt.Sprintf("p%d.parquet",i),off,4096);!bytes.Equal(got,raw[off:off+4096]){t.Fatal("signed bytes changed",shape,j,i)}
    }
    ns,cpu:=time.Since(st).Nanoseconds(),ma1102CPU()-c0;runtime.ReadMemStats(&b)
    if m==4&&shape=="cold"&&ma1102Admitted.Load()!=0{t.Fatal("admitted a one-off root")}
    rc.mu.Lock()
    n,typed:=0,int64(0)
    for _,e:=range rc.derived {if d,ok:=e.v.(*ma1102Derived);ok{n++;typed+=d.charge}}
    cost:=rc.cost;rc.mu.Unlock()
    if cost>4<<20||typed>cost{t.Fatal("budget")}
    t.Logf("shape=%s r=%d m=%d n=%d hit=%d miss=%d admitted=%d deferred=%d rejected=%d typed=%d charge=%d total=%d cpu=%d ns=%d alloc=%d",shape,r,m,len(keys),ma1102Hits.Load(),ma1102Misses.Load(),ma1102Admitted.Load(),ma1102Deferred.Load(),ma1102Rejects.Load(),n,typed,cost,cpu,ns,b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
 l.verifyOK("delayed admission")
 l.close()
}
