package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "reflect"
 "runtime"
 "sync/atomic"
 "syscall"
 "testing"
 "time"
)

var ma1098Mode,ma1098Hits,ma1098Misses,ma1098Uncached,ma1098Rejects atomic.Int64
type ma1098Derived struct{r *repPQRecipe; charge int64}
func ma1098Typed(c *repCall)(*repPQRecipe,error){
 bc:=c.env.Cache
 if bc==nil{
  ma1098Uncached.Add(1)
  _,p,e:=repSCparseParquetRecipe(c);return p,e
 }
 if ma1098Mode.Load()==0{_,p,e:=repSCparseParquetRecipe(c);return p,e}
 if hit,ok:=bc.getDerived(c.ID).(*ma1098Derived);ok {
  ma1098Hits.Add(1);return hit.r,nil
 }
 ma1098Misses.Add(1)
 raw,r,e:=repSCparseParquetRecipe(c)
 if e!=nil{return nil,e}
 mode:=ma1098Mode.Load()
 charge:=ma1098StaticCharge(r,raw)+4096
 if mode==2{
  if v,e:=ma1098View(r);e==nil{
   // Use the candidate's smaller retained charge, not the temporary parent.
   charge=ma1098StaticCharge(v,raw)+4096
   if charge>bc.max/4{ma1098Rejects.Add(1);return r,nil}
   bc.putDerived(c.ID,&ma1098Derived{r:v,charge:charge},charge)
   return r,nil // the expensive miss need not inflate its newly cached copy
  }
 }
 if charge>bc.max/4{ma1098Rejects.Add(1);return r,nil}
 bc.putDerived(c.ID,&ma1098Derived{r:r,charge:charge},charge)
 return r,nil
}
func ma1098CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1098SignedSharedCache(t *testing.T){
 l:=newAuthLab(t)
 var want [][]byte
 for i,f:=range []string{"ma863/data/wide_plain.parquet","ma863/data/wide_snappy.parquet","ma863/data/pa_rg500.parquet","ma1089/fixtures/wide-v2-snappy.parquet"}{
  b,e:=os.ReadFile("../../"+f);mustOK(t,e)
  want=append(want,b);k:=fmt.Sprintf("x%d.parquet",i);l.put(k,b)
  root,_,e:=l.s.repConstructAt(l.man(k),nil,nil,0,true);mustOK(t,e)
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(b),Size:int64(len(b)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
 }
 l.reclaim()
 signed:=gf2SignedReader(t,l)
 _=signed("x0.parquet",0,16)
 rc:=l.s.repCache()
 bc:=rc.max
 defer func(){rc.purge();rc.mu.Lock();rc.max=bc;rc.mu.Unlock()}()
 for round,modes:=range [][]int64{{0,1,2,0},{2,0,0,1},{0,2,1,0}}{
  for _,mode:=range modes{
   for _,mix:=range []bool{false,true}{
    rc.purge()
    rc.mu.Lock()
    rc.max=4<<20
    rc.mu.Unlock()
    ma1098Mode.Store(mode);ma1098Hits.Store(0);ma1098Misses.Store(0);ma1098Uncached.Store(0);ma1098Rejects.Store(0)
    runtime.GC();var a,b runtime.MemStats
    runtime.ReadMemStats(&a);start:=time.Now();cpu:=ma1098CPU()
    for j:=0;j<32;j++{
     i:=0;if mix{i=j%len(want)}
     f:=want[i];at:=(j*198671+round*17)%(len(f)-4096)
     got:=signed(fmt.Sprintf("x%d.parquet",i),at,4096)
     if !bytes.Equal(got,f[at:at+4096]){t.Fatal("signed bytes differ",i,j,round,mode)}
    }
    elapsed,ct:=time.Since(start).Nanoseconds(),ma1098CPU()-cpu
    runtime.ReadMemStats(&b)
    rc.mu.Lock()
    n:=0;var charges int64
    for _,v:=range rc.derived{if t,ok:=v.v.(*ma1098Derived);ok{n++;charges+=t.charge}}
    cost:=rc.cost
    rc.mu.Unlock()
    if cost>rc.max||charges>cost{t.Fatal("cache obeys neither charge nor total limit")}
    t.Logf("mix=%v r=%d m=%d budget=%d typed=%d charge=%d total=%d hit=%d miss=%d no_read_cache=%d per_entry_reject=%d cpu=%d wall=%d alloc=%d",mix,round,mode,rc.max,n,charges,cost,ma1098Hits.Load(),ma1098Misses.Load(),ma1098Uncached.Load(),ma1098Rejects.Load(),ct,elapsed,b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
 ma1098Mode.Store(1)
 // Deep Verify must bypass the optional serving cache as before.
 before:=ma1098Hits.Load();l.verifyOK("MA1096 typed serving");if ma1098Hits.Load()!=before{t.Fatal("Verify borrowed a serving cache entry")}
 l.close()
}

func TestMA1098Sidecars(t *testing.T){
 r:=&repPQRecipe{Segs:[]repPQSeg{
  {Kind:repPQSegFrame,Frame:[]byte("PAR1"),Total:4,DictSeg:-1},
  {Kind:repPQSegFrameComp,Member:6,Len:73,Off:4,Total:73,DictSeg:-1},
  {Kind:repPQSegOpaque,Member:1,Hdr:[]byte{7,8,9},Page:&repPQPage{Comp:5},Off:77,Total:8,DictSeg:-1},
  {Kind:repPQSegData,Off:85,Total:40,Page:&repPQPage{Type:repPQPageDataV2,Comp:13},Hdr:[]byte{7,11},Member:3,Col:2,Comp:repPQCompLZ4Rec,CompMember:8,DictExplicit:true,Present:13,Stream:true,VPos:76,LPos:118,DictSeg:2,
   Lay:repPQlayout{LvlExpl:true,LvlHdrs:[]uint64{3,6,5},LvlPad:[]uint32{1,3,4},ValExpl:true,ValBW:8,ValHdrs:[]uint64{3,5},ValPad:[]uint32{27},Delta:[]byte{4,2,9}},
  },
  {Kind:repPQSegDict,Off:125,Total:28,Page:&repPQPage{Type:repPQPageDict,Comp:13},Col:2,Comp:repPQCompNone,CompMember:9,Present:15,VPos:78,LPos:119,DictSeg:-1,Lay:repPQlayout{ValWidth:true,ValBW:29}},
 }}
 c,e:=ma1098View(r);mustOK(t,e)
 if c.ma1098Count()!=len(r.Segs){t.Fatal("row count")}
 for i,v:=range r.Segs{
  g:=c.ma1098At(i)
  if !reflect.DeepEqual(v,*g)||c.ma1098Off(i)!=v.Off||c.ma1098End(i)!=v.Off+v.Total{t.Fatal("segment roundtrip differs",i)}
 }
}
func TestMA1098CompactHardWindow(t *testing.T){
 t.Setenv("ZEROS3_PQ_WORKERS","4")
 p:="../../ma1095/fixture/v2-brotli.parquet"
 b,e:=os.ReadFile(p);mustOK(t,e)
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true);l.put("combo.parquet",b)
 root,_,e:=l.s.repConstructAt(l.man("combo.parquet"),nil,nil,0,true);mustOK(t,e)
 src:=l.s.newRepSource(root.Descs,nil)
 c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
 if c.Rep.Kind!=repKindParquet{t.Fatal("not native Parquet")}
 _,r,e:=repSCparseParquetRecipe(c);mustOK(t,e)
 compact,e:=ma1098View(r);mustOK(t,e)
 if len(compact.Segs)!=0{t.Fatal("typed originals retained")}
 for _,q:=range [][2]int64{{0,int64(len(b))},{77,4096},{int64(len(b))/3,32768}}{
  var a,z bytes.Buffer
  aStat,e:=repPQdecodeRange(&a,r,c.structuredGet,q[0],q[1],repStructuredParquetLimits());mustOK(t,e)
  zStat,e:=repPQdecodeRange(&z,compact,c.structuredGet,q[0],q[1],repStructuredParquetLimits());mustOK(t,e)
  if aStat!=zStat||!bytes.Equal(a.Bytes(),z.Bytes())||!bytes.Equal(z.Bytes(),b[q[0]:q[0]+q[1]]){t.Fatal("parallel range differs",q)}
 }
 src.close();l.close()
}
