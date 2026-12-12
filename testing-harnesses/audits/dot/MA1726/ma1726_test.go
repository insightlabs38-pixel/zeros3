package main

import (
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "runtime"
 "testing"
 "time"
)

func TestMA1726PrivateSpanTable(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 oldWin,oldGain:=authPackWindows,reconMinGain
 defer func(){authPackWindows,reconMinGain=oldWin,oldGain;ma1726PrivateTable=false}()
 reconMinGain=-1
 for _,shape:=range []string{"b5-text","release-source"}{
  for _,variant:=range []string{"whole","blocked"}{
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
     authPackWindows=false
     ma1726PrivateTable=mode
     tr:=&packTrace{};s.packTrace=tr
     sizes:=[]int64{4096,64<<10}
     for _,n:=range sizes{
      oldStored,oldCalls,oldWin,oldWinBytes:=tr.StoredBytes.Load(),tr.ReadAts.Load(),tr.WinReads.Load(),tr.WinBytes.Load()
      reads:=0
      var before,after runtime.MemStats
      runtime.ReadMemStats(&before)
      for _,key:=range []string{"k/v0","k/v1","k/v2"}{
       data:=l.want[key]
       for _,num:=range []int64{3,24,47,71,89,113,141,179}{
        off:=num*(int64(len(data))-n)/192
        s.purgeReadCaches()
        uri:="/b/"+key
        q:=httptest.NewRequest(http.MethodGet,uri,nil)
        q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+n-1))
        signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
        w:=httptest.NewRecorder();h.ServeHTTP(w,q)
        if w.Code!=http.StatusPartialContent||!bytes.Equal(w.Body.Bytes(),data[off:off+n]){t.Fatalf("signed read %s %d range %d: %d", key,off,n,w.Code)}
        reads++
       }
      }
      runtime.ReadMemStats(&after)
      t.Logf("MA1726 row fixture=%s layout=%s private_table=%v size=%d signed=%d packed=%d raw_plan_probes=%d estimate_before=%g estimate_after=%g record_bytes=%d record_reads=%d window_reads=%d window_bytes=%d allocated=%d allocations=%d",shape,variant,mode,n,reads,disk,p.Probes,p.WindowsNow,p.WindowsPlanned,tr.StoredBytes.Load()-oldStored,tr.ReadAts.Load()-oldCalls,tr.WinReads.Load()-oldWin,tr.WinBytes.Load()-oldWinBytes,after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs)
     }
     s.packTrace=nil
    }
   })
  }
 }
}
