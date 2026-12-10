package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "runtime"
 "sync/atomic"
 "syscall"
 "testing"
 "time"
)
var ma1114Mode,ma1114Hit,ma1114Miss,ma1114Reject,ma1114NoCache atomic.Int64
type ma1114Plan struct{
 rec *repSSRecipe
 index *lr416Index
 charge int64
}
func ma1114Prepared(c *repCall)(*ma1114Plan,error){
 mode:=ma1114Mode.Load()
 rc:=c.env.Cache
 if rc==nil{ma1114NoCache.Add(1)}
 if mode!=0&&rc!=nil{
  if v,ok:=rc.getDerived(c.ID).(*ma1114Plan);ok{ma1114Hit.Add(1);return v,nil}
 }
 _,r,e:=repSCparseSSTRecipe(c)
 if e!=nil{return nil,e}
 p:=&ma1114Plan{rec:r}
 if mode==0||rc==nil{return p,nil}
 ma1114Miss.Add(1)
 p.index=lr416New(r,32)
 if mode==2{
   q,e:=ma1114Slim(r);if e!=nil{return nil,e}
   p.rec=&repSSRecipe{Form:q.form,Size:q.size,TailLen:q.tail,RestartInterval:q.restart,
      Groups:q.groups,Trailers:q.trailers,Digests:q.digests,ma1114Rows:q.blocks,ma1114Extras:q.extras}
 }
 p.charge=ma1114Charge(p,nil)+4096
 if p.charge>rc.max/4{ma1114Reject.Add(1);return p,nil}
 rc.putDerived(c.ID,p,p.charge)
 return p,nil
}
func ma1114CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1114SSTSignedPrepared(t *testing.T){
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
 var want [][]byte
 for i,name:=range []string{"wide_plain","wide_snappy","rocksdb_lz4hc_small"}{
  b,e:=os.ReadFile("../../ma866/data/"+name+".sst");mustOK(t,e)
  k:=fmt.Sprintf("s%d.sst",i);l.put(k,b)
  r,_,e:=l.s.repConstructAt(l.man(k),nil,nil,0,true);mustOK(t,e)
  src:=l.s.newRepSource(r.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(r.Rep);mustOK(t,e)
  if c.Rep.Kind!=repKindSST{t.Fatal("not actual SST")}
  src.close()
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(b),Size:int64(len(b)),Gen:1,Form:authFormRep,Root:r,Sketch:make([]uint64,16)}))
  want=append(want,b)
 }
 l.reclaim()
 rd:=gf2SignedReader(t,l)
 _=rd("s0.sst",0,16)
 rc:=l.s.repCache();rc.mu.Lock();prior:=rc.max;rc.max=4<<20;rc.mu.Unlock()
 defer func(){rc.purge();rc.mu.Lock();rc.max=prior;rc.mu.Unlock()}()
 for r,order:=range [][]int64{{0,1,2,0},{2,0,1,0},{0,2,1,0}}{
  for _,m:=range order{
   for _,keys:=range []int{1,3}{
    rc.purge();ma1114Mode.Store(m)
    ma1114Hit.Store(0);ma1114Miss.Store(0);ma1114Reject.Store(0);ma1114NoCache.Store(0)
    runtime.GC()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a);now:=time.Now();cc:=ma1114CPU()
    for j:=0;j<36;j++{
     i:=j%keys;d:=want[i];off:=(j*82997+r*17)%(len(d)-4096)
     if b:=rd(fmt.Sprintf("s%d.sst",i),off,4096);!bytes.Equal(b,d[off:off+4096]){t.Fatalf("SST signed mismatch %d/%d",i,j)}
    }
    ns,cpu:=time.Since(now).Nanoseconds(),ma1114CPU()-cc;runtime.ReadMemStats(&b)
    rc.mu.Lock();n:=0;var charge int64
    for _,e:=range rc.derived{if p,ok:=e.v.(*ma1114Plan);ok{n++;charge+=p.charge}}
    total:=rc.cost;rc.mu.Unlock()
    if total>4<<20||charge>total{t.Fatal("budget")}
    t.Logf("keys=%d r=%d m=%d hit=%d miss=%d reject=%d no_cache=%d n=%d charge=%d total=%d cpu=%d ns=%d alloc=%d",keys,r,m,ma1114Hit.Load(),ma1114Miss.Load(),ma1114Reject.Load(),ma1114NoCache.Load(),n,charge,total,cpu,ns,b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
 cached:=ma1114Hit.Load()
 l.verifyOK("SST typed serving")
 if ma1114Hit.Load()!=cached{t.Fatal("Verify used the serving cache")}
 l.close()
}
