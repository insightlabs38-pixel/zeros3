package main

import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "syscall"
 "testing"
 "time"
)
func lr552Disk(t *testing.T,s *Store)(n int64,packs int){
 for _,p:=range s.packSnap().packs{
  if p.open{continue}
  f,e:=os.Stat(p.path);mustOK(t,e);n+=f.Sys().(*syscall.Stat_t).Blocks*512;packs++
 }
 return
}
func TestLR552LifetimeEpochPackLayout(t *testing.T){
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
 for _,keep:=range []int{0,1,2}{
  for _,layout:=range []string{"period-mixed","class-separated","epoch-separated"}{
   t.Run(fmt.Sprintf("%d-%s",keep,layout),func(t *testing.T){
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
      s.sealSegments()
     }
    }else{
     // This cohort knows the write class from its input contract, not from
     // later liveness. Same version order for the rolling object.
     for _,b:=range zips{putParts("rolling-release",b);if layout=="epoch-separated"{s.sealSegments()}}
     s.sealSegments()
     for i,b:=range companions{putParts(fmt.Sprintf("catalog-fixed-%d",i),b)}
     s.sealSegments()
    }
    plan,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&keep});mustOK(t,e)
    mustOK(t,s.ApplyHistoryPrune(&plan));s.sealSegments()
    mustOK(t,s.Close())
    s,e=OpenStore(root);mustOK(t,e)
    before,bp:=lr552Disk(t,s)
    rr,e:=s.computeReachability(false);mustOK(t,e)
    if !rr.OK(){t.Fatal("baseline validity")}
    r,e:=s.repack(rr,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:defaultRepackMaxLivePercent,Compress:true,RawMinBenefit:archiveMinBenefit});mustOK(t,e)
    mustOK(t,s.Close())
    s,e=OpenStore(root);mustOK(t,e);defer s.Close()
    after,ap:=lr552Disk(t,s)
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
    for i,b:=range companions{add(fmt.Sprintf("catalog-fixed-%d",i),b)}
    for u,b:=range wants{
     q:=httptest.NewRequest(http.MethodGet,u,nil)
     signTestRequest(t,q,signer,u,"",nil,time.Now(),nil)
     w:=httptest.NewRecorder();h.ServeHTTP(w,q)
     if w.Code!=200||!bytes.Equal(w.Body.Bytes(),b){t.Fatal("signed whole replay differs",u,w.Code)}
    }
    t.Logf("LR552 row layout=%s keep=%d before=%d before_packs=%d after=%d after_packs=%d reclaimed=%d actual_pack_writes=%d packs_selected=%d signed=%d",layout,keep,before,bp,after,ap,before-after,r.BytesWritten,r.PacksSelected,len(wants))
   })
  }
 }
}
