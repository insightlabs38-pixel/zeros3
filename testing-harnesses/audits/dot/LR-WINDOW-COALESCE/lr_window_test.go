package main

import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "runtime"
 "slices"
 "sync"
 "testing"
 "time"
)
func TestLRWindowCoalesce(t *testing.T){
 for _,name:=range []string{"go-linux","gofmt-windows.exe"}{
  t.Run(name,func(t *testing.T){
   raw,e:=os.ReadFile("../../ma990/data/"+name);mustOK(t,e)
   im,e:=exeParse(raw);mustOK(t,e)
   var code exeRegion
   for _,r:=range im.regions{if r.code&&r.size>code.size{code=r}}
   if code.size<20*winSize{t.Fatal("fixture does not cover spreaded reads")}
   l:=newAuthLab(t);l.put("exe",raw)
   r,can,e:=l.s.repConstructCanon(l.man("exe"),nil,0,nil,true);mustOK(t,e)
   defer can.close()
   canonical,e:=io.ReadAll(io.NewSectionReader(can.File,0,can.Size));mustOK(t,e)
   h,e:=g1Pin(l.s,canonical);mustOK(t,e)
   if h!=can.SHA{t.Fatal("canonical binding")}
   mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(raw),Size:int64(len(raw)),Gen:1,Form:authFormRep,Root:r,Depth:1,Bases:[]xdBaseRef{{SHA:h,Size:can.Size}},Sketch:make([]uint64,16)}))
   signed:=gf2SignedReader(t,l)
   off0:=code.off+1024
   if got:=signed("exe",int(off0),4096);!bytes.Equal(got,raw[off0:off0+4096]){t.Fatal("signed native negative control failed")}
   armed:=[]int64{0,4,8}
   for round:=range 5{for k:=range armed{
    arm:=armed[(k+round)%len(armed)]
    ma1003Mode.Store(arm)
    for _,budget:=range []int64{256<<10,8<<20}{for _,clients:=range []int{2,8}{for _,spread:=range []bool{false,true}{
     var times []int64
     var fills,joins,hits,dec,resident int64
     var m0,m1 runtime.MemStats
     runtime.GC();runtime.ReadMemStats(&m0)
     for cycle:=range 6{
      l.s.SetWindowCache(budget)
      offs:=make([]int64,clients)
      for j:=range offs{
       v:=0;if spread{v=j}
       offs[j]=off0+int64(v+cycle%2)*winSize
      }
      for i,o:=range offs{
       if !spread&&i>0{continue}
       if got:=signed("exe",int(o),4096);!bytes.Equal(got,raw[o:o+4096]){t.Fatal("signed cold prime differs")}
      }
      before:=l.s.WindowCacheStats()
      c0:=l.s.rep.rangeReads.Load()
      start:=make(chan struct{})
      var wg sync.WaitGroup
      errs:=make(chan error,clients)
      sample:=make([]int64,clients)
      for j,o:=range offs{
       wg.Go(func(){
        <-start;at:=time.Now()
        _,_,got,e:=l.s.GetObjectRange("b","exe",byteRange{o,o+4095})
        sample[j]=time.Since(at).Nanoseconds()
        if e!=nil{errs<-e;return}
        if !bytes.Equal(got,raw[o:o+4096]){errs<-fmt.Errorf("native burst differed")}
       })
      }
      close(start);wg.Wait();close(errs)
      for e:=range errs{mustOK(t,e)}
      if l.s.rep.rangeReads.Load()-c0!=int64(clients){t.Fatal("native range counter differs")}
      stats:=l.s.WindowCacheStats()
      fills+=stats.Misses-before.Misses
      joins+=stats.Joins-before.Joins
      hits+=stats.Hits-before.Hits
      dec+=stats.DecodedBytes-before.DecodedBytes
      resident+=stats.Bytes
      times=append(times,sample...)
     }
     runtime.ReadMemStats(&m1)
     slices.Sort(times)
     p95:=times[(len(times)*95+99)/100-1]
     t.Logf("LRWIN fixture=%s round=%d arm=%d cache=%d clients=%d spread=%v B=%d p50=%d p95=%d fills=%d joins=%d hits=%d decode=%d resident=%d",name,round,arm,budget,clients,spread,m1.TotalAlloc-m0.TotalAlloc,times[len(times)/2],p95,fills,joins,hits,dec,resident)
    }}}
   }}
  })
 }
 ma1003Mode.Store(0)
}
