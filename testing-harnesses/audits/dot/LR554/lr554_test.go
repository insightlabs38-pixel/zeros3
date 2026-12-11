package main

import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "syscall"
 "slices"
 "sync"
 "testing"
 "time"
)
func lr554Disk(t *testing.T,s *Store)(n int64,packs int){
 for _,p:=range s.packSnap().packs{
  if p.open{continue}
  f,e:=os.Stat(p.path);mustOK(t,e);n+=f.Sys().(*syscall.Stat_t).Blocks*512;packs++
 }
 return
}
func TestLR554CatalogFamilyPlacement(t *testing.T){
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 prev:=segMinSealBytes
 segMinSealBytes=32<<20
 t.Cleanup(func(){segMinSealBytes=prev})
 zips,companions:=make([][]byte,3),make([][]byte,3)
 for i:=range zips{
  var e error
  zips[i],e=os.ReadFile(fmt.Sprintf("../tmp/rev%d.zip",i));mustOK(t,e)
  companions[i],e=os.ReadFile(fmt.Sprintf("../tmp/companion-%d.bin",i));mustOK(t,e)
 }
 rotated,e:=os.ReadFile("../tmp/rotated-catalog.bin");mustOK(t,e)
 baseline0:=bytes.Clone(companions[0])
 for _,cohort:=range []string{"catalog-churn"}{
 companions[0]=bytes.Clone(baseline0)
 if cohort=="old-shared"{copy(companions[0][:512<<10],zips[0][:512<<10])}
 for _,keep:=range []int{0,1}{
  for _,layout:=range []string{"period-mixed","epoch-separated","epoch-and-family"}{
   t.Run(fmt.Sprintf("%s-%d-%s",cohort,keep,layout),func(t *testing.T){
    root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e)
    mustOK(t,s.CreateBucket("b"))
    put:=func(k string,b []byte){_,e:=s.PutObject("b",k,b,"application/octet-stream",nil);mustOK(t,e)}
    putParts:=func(base string,b []byte){
     const part=128<<10
     for i,off:=0,0;off<len(b);i,off=i+1,off+part{
      put(fmt.Sprintf("%s/%03d",base,i),b[off:min(len(b),off+part)])
     }
    }
    if layout=="period-mixed"{
     for i:=range zips{
      putParts("rolling-release",zips[i])
      putParts(fmt.Sprintf("catalog-fixed-%d",i),companions[i])
      if cohort=="catalog-churn"&&i==2{putParts("catalog-fixed-0",rotated)}
      s.sealSegments()
     }
    }else{
     // This cohort knows the write class from its input contract, not from
     // later liveness. Same version order for the rolling object.
     for _,b:=range zips{putParts("rolling-release",b);if layout!="period-mixed"{s.sealSegments()}}
     s.sealSegments()
     for i,b:=range companions{putParts(fmt.Sprintf("catalog-fixed-%d",i),b);if layout=="epoch-and-family"{s.sealSegments()}}
     if cohort=="catalog-churn"{putParts("catalog-fixed-0",rotated)}
     s.sealSegments()
    }
    plan,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&keep});mustOK(t,e)
    mustOK(t,s.ApplyHistoryPrune(&plan));s.sealSegments()
    mustOK(t,s.Close())
    s,e=OpenStore(root);mustOK(t,e)
    before,bp:=lr554Disk(t,s)
    rr,e:=s.computeReachability(false);mustOK(t,e)
    if !rr.OK(){t.Fatal("baseline validity")}
    r,e:=s.repack(rr,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:defaultRepackMaxLivePercent,Compress:true,RawMinBenefit:archiveMinBenefit});mustOK(t,e)
    mustOK(t,s.Close())
    s,e=OpenStore(root);mustOK(t,e);defer s.Close()
    after,ap:=lr554Disk(t,s)
    for _,p:=range s.packSnap().packs{
     if !p.open{_,_,e=verifyPackFile(p.path);mustOK(t,e)}
    }
    h,signer:=newTestServerAndSignerFor(t,s)
    wants:=map[string][]byte{}
    add:=func(base string,b []byte){
     const part=128<<10
     for i,off:=0,0;off<len(b);i,off=i+1,off+part{
      wants[fmt.Sprintf("/b/%s/%03d",base,i)]=b[off:min(len(b),off+part)]
     }
    }
    add("rolling-release",zips[2])
    for i,b:=range companions{
     if cohort=="catalog-churn"&&i==0{b=rotated}
     add(fmt.Sprintf("catalog-fixed-%d",i),b)
    }
    var mu sync.Mutex
    packsTouched:=map[int32]bool{}
    var readOps,readStored uint64
    s.purgeReadCaches()
    s.packTrace=&packTrace{OnRecord:func(_ *[32]byte,pack int32,_ int64,stored,logical uint32,_ byte,_,_ int64){
     mu.Lock();defer mu.Unlock()
     packsTouched[pack]=true
     readOps++;readStored+=uint64(stored)
    }}
    var ordered []string
    for u:=range wants{ordered=append(ordered,u)}
    slices.Sort(ordered)
    for _,u:=range ordered{
     b:=wants[u]
     q:=httptest.NewRequest(http.MethodGet,u,nil)
     signTestRequest(t,q,signer,u,"",nil,time.Now(),nil)
     w:=httptest.NewRecorder();h.ServeHTTP(w,q)
     if w.Code!=200||!bytes.Equal(w.Body.Bytes(),b){t.Fatal("signed whole replay differs",u,w.Code)}
    }
    mu.Lock()
    defer mu.Unlock()
    t.Logf("LR554 row cohort=%s layout=%s keep=%d before=%d before_packs=%d after=%d after_packs=%d reclaimed=%d actual_pack_writes=%d packs_selected=%d signed=%d read_records=%d stored_payload=%d packs_touched=%d body_file_reads=%d body_file_bytes=%d body_runs=%d",cohort,layout,keep,before,bp,after,ap,before-after,r.BytesWritten,r.PacksSelected,len(wants),readOps,readStored,len(packsTouched),s.packTrace.ReadAts.Load(),s.packTrace.StoredBytes.Load(),s.packTrace.Runs.Load())
   })
  }
 }
 }
}
