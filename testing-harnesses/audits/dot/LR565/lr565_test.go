package main

import (
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "sync"
 "testing"
 "time"
)

// Audit-only recorder: the file name is used as an internal key and not printed.
type lr565Interval struct{path string; off,n int64}
var lr565Trace struct{
 sync.Mutex
 watch bool
 spans []lr565Interval
}
func lr565ObserveRead(path string,off int64,n int){
 if n<=0{return}
 lr565Trace.Lock();defer lr565Trace.Unlock()
 if lr565Trace.watch{lr565Trace.spans=append(lr565Trace.spans,lr565Interval{path,off,int64(n)})}
}
func lr565Begin(){
 lr565Trace.Lock();defer lr565Trace.Unlock()
 lr565Trace.watch=true
 lr565Trace.spans=lr565Trace.spans[:0]
}
func lr565End()(int,int){
 lr565Trace.Lock();defer lr565Trace.Unlock()
 lr565Trace.watch=false
 type unit struct{path string;page int64}
 count:=func(log uint)int{
  seen:=map[unit]bool{}
  for _,sp:=range lr565Trace.spans{
   for idx:=sp.off>>log;idx<=(sp.off+sp.n-1)>>log;idx++{seen[unit{sp.path,idx}]=true}
  }
  return len(seen)
 }
 return count(12),count(17)
}

func TestLR565SignedAuthorityPhysicalLocality(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 oldWin,oldGain:=authPackWindows,reconMinGain
 defer func(){authPackWindows,reconMinGain=oldWin,oldGain}()
 reconMinGain=-1
 for _,shape:=range []string{"b5-text","release-source"}{
  for _,variant:=range []string{"whole","blocked","blocked-recon"}{
   t.Run(shape+"/"+variant,func(t *testing.T){
    var l *authLab
    if shape=="b5-text"{l=b5Family(t)} else {
     l=newAuthLab(t)
     beforeMin,beforeSize:=authWindowMin,authWindowSize
     authWindowMin,authWindowSize=1<<20,256<<10
     defer func(){authWindowMin,authWindowSize=beforeMin,beforeSize}()
     for i:=range 3{
      b,e:=os.ReadFile(fmt.Sprintf("../tmp/rev%d-file0",i));mustOK(t,e)
      l.put(fmt.Sprintf("k/v%d",i),b)
     }
     l.reclaim()
     r:=l.migrate(AuthPolicy{MaxDepth:2,MaxBases:1,MinSaving:0.05,AllowDelta:true})
     if r.Admitted<2{t.Fatalf("need admitted authority family: %d",r.Admitted)}
     l.reclaim()
    }
    defer l.close()
    p,e:=l.s.planRecon(b5Live(t,l.s),true);mustOK(t,e)
    if p.Probes==0||p.Families==0{t.Fatal("fixture has no reconstruction family")}
    l.close()
    opt:=repackOptions{Layout:layoutLocality}
    if variant!="whole"{opt.BlockLog=15}
    if variant=="blocked-recon"{opt.Layout=layoutRecon}
    r:=b5Repack(t,l.dir,opt);l.open()
    if variant=="blocked-recon"&&(r.Recon==nil||r.Recon.Planned==0){t.Fatal("no native relayout was selected")}
    s:=l.s
    var disk int64
    for _,p:=range s.packSnap().packs{if !p.open{disk+=p.size}}
    h,signer:=newTestServerAndSignerFor(t,s)
    for _,mode:=range []bool{false,true}{
     authPackWindows=mode
     tr:=&packTrace{};s.packTrace=tr
     sizes:=[]int64{4096,64<<10}
     for _,n:=range sizes{
      oldStored,oldCalls,oldWin,oldWinBytes:=tr.StoredBytes.Load(),tr.ReadAts.Load(),tr.WinReads.Load(),tr.WinBytes.Load()
      reads:=0
      var fileCalls,fileBytes int64
      var pages,aligned int
      for _,key:=range []string{"k/v0","k/v1","k/v2"}{
       data:=l.want[key]
       for _,num:=range []int64{3,24,47,71,89,113,141,179}{
        off:=num*(int64(len(data))-n)/192
        s.purgeReadCaches()
        uri:="/b/"+key
        q:=httptest.NewRequest(http.MethodGet,uri,nil)
        q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+n-1))
        signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
        w:=httptest.NewRecorder()
        c0,b0:=lr564PackCalls.Load(),lr564PackBytes.Load()
        lr565Begin()
        h.ServeHTTP(w,q)
        p,win:=lr565End();pages+=p;aligned+=win
        cc,bb:=lr564PackCalls.Load()-c0,lr564PackBytes.Load()-b0
        fileCalls+=cc;fileBytes+=bb
        if w.Code!=http.StatusPartialContent||!bytes.Equal(w.Body.Bytes(),data[off:off+n]){t.Fatalf("signed read %s %d range %d: %d", key,off,n,w.Code)}
        reads++
       }
      }
      if fileCalls==0||fileBytes==0{t.Fatal("missed the physical local pack boundary")}
      t.Logf("LR565 row fixture=%s layout=%s windows=%v size=%d signed=%d packed=%d raw_plan_probes=%d estimate_before=%g estimate_after=%g record_bytes=%d record_reads=%d window_reads=%d window_bytes=%d file_calls=%d file_bytes=%d touched_4k=%d touched_128k=%d",shape,variant,mode,n,reads,disk,p.Probes,p.WindowsNow,p.WindowsPlanned,tr.StoredBytes.Load()-oldStored,tr.ReadAts.Load()-oldCalls,tr.WinReads.Load()-oldWin,tr.WinBytes.Load()-oldWinBytes,fileCalls,fileBytes,pages,aligned)
     }
     s.packTrace=nil
    }
   })
  }
 }
}
