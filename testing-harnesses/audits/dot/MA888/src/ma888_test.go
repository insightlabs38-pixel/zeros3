package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func ma888CPU() int64 {
 var u syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&u);e!=nil{panic(e)}
 return (u.Utime.Sec+u.Stime.Sec)*1000000+u.Utime.Usec+u.Stime.Usec
}
func TestMA888DF64MixedFormatSSTCachePressure(t *testing.T) {
 type object struct{name string; kind repKind; data []byte}
 var objs []object
 load:=func(n,f string,k repKind){
  b,e:=os.ReadFile("../data/"+f);mustOK(t,e);objs=append(objs,object{n,k,b})
 }
 sstNames:=[]string{"wide_plain","wide_snappy","curl_curl-8_10_1_4096","curl_curl-8_15_0_4096","curl_curl-8_17_0_4096","nginx_release-1.26.3_4096","nginx_release-1.28.0_4096","nginx_release-1.29.4_4096"}
 for _,n:=range sstNames{load("s-"+n,n+".sst",repKindSST)}
 ns:=len(objs)
 load("parquet-raw","wide_plain.parquet",repKindParquet)
 load("parquet-snappy","wide_snappy.parquet",repKindParquet)
 for i:=range 6{
  objs=append(objs,object{fmt.Sprintf("sqlite-%d",i),repKindSQLite,repTestSQLite(300,4096,int64(71121+i))})
  car:=repTestBlocks(300,3000,int64(91240+i))
  objs=append(objs,object{fmt.Sprintf("car-%d",i),repKindCAR,repTestCARv2(repTestCAR(car),car)})
 }
 l:=newAuthLab(t)
 for _,o:=range objs{
  l.put(o.name,o.data)
  root,_,e:=l.s.repConstructAt(l.man(o.name),nil,nil,0,true);mustOK(t,e)
  s:=l.s.newRepSource(root.Descs,nil)
  call,e:=(&repEnv{Src:s,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
  if call.Rep.Kind!=o.kind{t.Fatalf("%s not native kind %d (got %d)",o.name,o.kind,call.Rep.Kind)}
  s.close()
  d:=sha256.Sum256(o.data)
  mustOK(t,l.s.authPublish(&authRecord{SHA:d,Size:int64(len(o.data)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
 }
 read:=func(k,i int){
  o:=objs[k]; lo:=i*(len(o.data)-4096)/63
  got:=l.read(o.name,byteRange{int64(lo),int64(lo+4095)})
  if !bytes.Equal(got,o.data[lo:lo+4096]){t.Fatalf("%s/%d differs",o.name,i)}
 }
 for _,capMiB:=range []int{8,16,96}{for _,lane:=range []string{"mixed","post-scan","changing","other-only"}{
  t.Run(fmt.Sprintf("%d/%s",capMiB,lane),func(t *testing.T){
   for r:=range 7{for step:=range 2{
    arm:=(r+step)%2
    c:=newRepReadCache(int64(capMiB)<<20);l.s.rep.rc.Store(c)
    ma888Enabled.Store(arm==1)
    for i:=range 8 {read(i%2,i)}
    read(ns,2);read(ns+1,5)
    runtime.GC()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    native,h,m,x:=l.s.rep.rangeReads.Load(),ma888Hits.Load(),ma888Misses.Load(),ma888Swaps.Load()
    cpu,w:=ma888CPU(),time.Now()
    var otherTime int64
    otherCount:=0
    no:=len(objs)-ns
    for i:=range 64 {
     k:=1
     switch lane {
     case "mixed":
      if i%2==1{k=ns+(i/2+r)%no}else{k=(i/2+r)%ns}
     case "post-scan":
      if i>=16&&i<36{k=ns+(i-16+r)%no}else if i>=36&&i%2==1{k=ns+(i+r)%no}
     case "changing":
      if i%7>=5{k=ns+(i/7+r)%no}else if i>=32{k=0}
     case "other-only":
      k=ns+(i*3+r)%no
     }
     stamp:=time.Now()
     read(k,i)
     if k>=ns {otherTime+=time.Since(stamp).Microseconds();otherCount++}
    }
    dc,dw:=ma888CPU()-cpu,time.Since(w).Microseconds()
    runtime.ReadMemStats(&b)
    nh,nm,nx:=ma888Hits.Load()-h,ma888Misses.Load()-m,ma888Swaps.Load()-x
    if l.s.rep.rangeReads.Load()-native!=64 || (arm==1 && nh+nm!=int64(64-otherCount)){t.Fatal("native or type counters differ")}
    c.mu.Lock()
    var charges int64
    for _,e:=range c.derived{if _,ok:=e.v.(*repSSRecipe);ok{charges+=e.cost}}
    objs,total:=len(c.reps),c.cost
    c.mu.Unlock()
    if total>int64(capMiB)<<20 || charges>int64(capMiB)<<18 {t.Fatal("cache budget crossed")}
    t.Logf("MA888 cap=%d lane=%s r=%d arm=%d hits=%d misses=%d swaps=%d cpu=%d wall=%d B=%d N=%d other=%d peer_us=%d plan=%d total=%d reps=%d",capMiB,lane,r,arm,nh,nm,nx,dc,dw,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,otherCount,otherTime,charges,total,objs)
   }}
  })
 }}
 ma888Enabled.Store(false)
}
