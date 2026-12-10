package main

import (
 "bytes"
 "crypto/sha256"
 "os"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)
func ma886CPU() int64 {
 var u syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&u);e!=nil{panic(e)}
 return (u.Utime.Sec+u.Stime.Sec)*1000000+u.Utime.Usec+u.Stime.Usec
}
func TestMA886NativeSSTSnappyAttribution(t *testing.T) {
 for _,name:=range []string{"wide_snappy","curl_curl-8_15_0_4096","jq_jq-1.7_16384","nginx_release-1.28.0_16384"}{
  t.Run(name,func(t *testing.T){
   data,e:=os.ReadFile("../data/"+name+".sst");mustOK(t,e)
   l:=newAuthLab(t); l.put("src.sst",data)
   man:=l.man("src.sst")
   ma886NoPredict.Store(false)
   stock,_,e:=l.s.repConstructAt(man,nil,nil,0,true);mustOK(t,e)
   src:=l.s.newRepSource(stock.Descs,nil)
   c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(stock.Rep);mustOK(t,e)
   if c.Rep.Kind!=repKindSST{t.Fatal("not native SST")}
   raw,e:=repSCsstRecipe(c);mustOK(t,e)
   p,e:=repSSParseRecipe(raw,repStructuredSSTLimits());mustOK(t,e)
   target:=slices.Clone(p.Digests)
   src.close()
   var last [2]*repRoot
   var predicted [2]int
   for r:=range 9{for step:=range 2{
    arm:=(r+step)%2
    ma886NoPredict.Store(arm==1)
    runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    cpu,w:=ma886CPU(),time.Now()
    cur,_,e:=l.s.repConstructAt(man,nil,nil,0,true);mustOK(t,e)
    ec,ew:=ma886CPU()-cpu,time.Since(w).Microseconds()
    runtime.ReadMemStats(&b)
    if cur.ObjSHA!=stock.ObjSHA || cur.ObjSize!=stock.ObjSize || (last[arm]!=nil && cur.Rep!=last[arm].Rep){t.Fatal("same-mode root or input identity changed")}
    last[arm]=cur
    s:=l.s.newRepSource(cur.Descs,nil)
    call,e:=(&repEnv{Src:s,Limits:repProdLimits}).open(cur.Rep);mustOK(t,e)
    bb,e:=repSCsstRecipe(call);mustOK(t,e)
    rec,e:=repSSParseRecipe(bb,repStructuredSSTLimits());mustOK(t,e)
    if !slices.Equal(target,rec.Digests){t.Fatal("group layout changed")}
    var hist [4]int
    var sn int
    for _,block:=range rec.Blocks {if block.Trailer[0]==repSSCompSnappy {sn++;hist[block.Pred]++}}
    if sn==0 || (arm==1 && hist[0]!=sn){t.Fatal("no-predict or codec not exercised")}
    predicted[arm]=sn-hist[0]
    lo:=int64((r*23093)%(len(data)-4096))
    got,_,e:=repSCReadSSTRange(call,lo,4096);mustOK(t,e)
    if !bytes.Equal(got,data[lo:lo+4096]){t.Fatal("native range exactness differs")}
    s.close()
    t.Logf("MA886 name=%s r=%d arm=%d cpu=%d wall=%d B=%d N=%d recipe=%d proxy=%d snappy=%d explicit=%d go=%d cpp=%d cpp15=%d",name,r,arm,ec,ew,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,len(bb),packPriceLen(bb),sn,hist[0],hist[1],hist[2],hist[3])
   }}
   d:=sha256.Sum256(data)
   for a,cur:=range last{
    if cur==nil{t.Fatal("missing whole witness")}
    w:=l.s.newRepSource(cur.Descs,nil)
    call,e:=(&repEnv{Src:w,Limits:repProdLimits}).open(cur.Rep);mustOK(t,e)
    rec,e:=repSCsstRecipe(call);mustOK(t,e)
    h:=sha256.New()
    mustOK(t,repSSDecode(h,rec,func(id repSSID)([]byte,error){return call.structuredGet(id)},repStructuredSSTLimits()))
    if !bytes.Equal(h.Sum(nil),d[:]){t.Fatalf("whole decode differs arm %d",a)}
    w.close()
   }
   if predicted[1]!=0 {t.Fatal("prediction disabled but observed")}
  })
 }
 ma886NoPredict.Store(false)
}
