package main

import (
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "syscall"
 "testing"
 "time"
)

func lr547PackDisk(t *testing.T,s *Store)int64{
 var n int64
 for _,p:=range s.packSnap().packs{
  if p.open{continue}
  st,e:=os.Stat(p.path);mustOK(t,e)
  n+=st.Sys().(*syscall.Stat_t).Blocks*512
 }
 return n
}
func TestLR547SourceRepackControl(t *testing.T){
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 for _,history:=range []int{0,1}{
  t.Run(fmt.Sprintf("retain-%d",history),func(t *testing.T){
   src:=t.TempDir()
   s,e:=OpenStore(src);mustOK(t,e)
   mustOK(t,s.CreateBucket("b"))
   current:=make([][]byte,4)
   for rev:=range 3{
    for i:=range current{
     data,e:=os.ReadFile(fmt.Sprintf("../../lr546/tmp/rev%d-file%d",rev,i));mustOK(t,e)
     if len(data)<8192 {t.Fatal("truncated input")}
     _,e=s.PutObject("b",fmt.Sprintf("item-%03d",i),data,"application/octet-stream",nil);mustOK(t,e)
     current[i]=data
    }
    s.sealSegments()
   }
   plan,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&history});mustOK(t,e)
   mustOK(t,s.ApplyHistoryPrune(&plan));s.sealSegments()
   mustOK(t,s.Close())
   var expectedDisk int64=-1
   for _,c:=range []struct{name string;opt repackOptions}{
    {"stock",repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:defaultRepackMaxLivePercent,Compress:true,RawMinBenefit:archiveMinBenefit}},
    {"one-raw",repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,MaxSourcePacks:1}},
    {"all-raw",repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100}},
   }{
    d:=t.TempDir();mustOK(t,os.CopyFS(d,os.DirFS(src)))
    s,e=OpenStore(d);mustOK(t,e)
    before:=lr547PackDisk(t,s)
    if expectedDisk<0{expectedDisk=before}
    if before!=expectedDisk{t.Fatal("unmatched physical start",before,expectedDisk)}
    rr,e:=s.computeReachability(false);mustOK(t,e)
    if !rr.OK(){t.Fatal("invalid baseline state")}
    r,e:=s.repack(rr,c.opt);mustOK(t,e)
    mustOK(t,s.Close())
    s,e=OpenStore(d);mustOK(t,e)
    after:=lr547PackDisk(t,s)
    check,e:=s.computeReachability(false);mustOK(t,e)
    if !check.OK(){t.Fatal("invalid final state")}
    for _,p:=range s.packSnap().packs{if !p.open{_,_,e=verifyPackFile(p.path);mustOK(t,e)}}
    h,signer:=newTestServerAndSignerFor(t,s)
    for i,b:=range current{
     path:=fmt.Sprintf("/b/item-%03d",i)
     q:=httptest.NewRequest(http.MethodGet,path,nil)
     signTestRequest(t,q,signer,path,"",nil,time.Now(),nil)
     w:=httptest.NewRecorder();h.ServeHTTP(w,q)
     if w.Code!=200 || !bytes.Equal(w.Body.Bytes(),b){t.Fatal("full signed payload differs",i,w.Code)}
    }
    mustOK(t,s.Close())
    t.Logf("LR547 row retain=%d lane=%s before=%d allocated_reclaimed=%d after=%d pack_read=%d pack_written=%d pack_deleted=%d selected=%d signed_whole=4",history,c.name,before,before-after,after,r.BytesRead,r.BytesWritten,r.BytesDeleted,r.PacksSelected)
   }
  })
 }
}
