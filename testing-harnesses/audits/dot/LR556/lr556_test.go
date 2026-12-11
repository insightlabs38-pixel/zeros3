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
func lr556Disk(t *testing.T,s *Store)(n int64,packs int){
 for _,p:=range s.packSnap().packs{
  if p.open{continue}
  f,e:=os.Stat(p.path);mustOK(t,e);n+=f.Sys().(*syscall.Stat_t).Blocks*512;packs++
 }
 return
}
func TestLR556BoundedFamilyConsolidation(t *testing.T){
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 old:=segMinSealBytes
 segMinSealBytes=32<<20
 t.Cleanup(func(){segMinSealBytes=old})
 zip,base:=make([][]byte,3),make([][]byte,3)
 for i:=range base{
  var e error
  zip[i],e=os.ReadFile(fmt.Sprintf("../tmp/rev%d.zip",i));mustOK(t,e)
  base[i],e=os.ReadFile(fmt.Sprintf("../tmp/companion-%d.bin",i));mustOK(t,e)
 }
 x,e:=os.ReadFile("../tmp/rotated-catalog.bin");mustOK(t,e)
 y,e:=os.ReadFile("../tmp/second-rotation.bin");mustOK(t,e)
 for _,layout:=range []string{"period-mixed","epoch-family","family-compact-small"}{
  t.Run(layout,func(t *testing.T){
   root:=t.TempDir()
   curr:=append([][]byte(nil),base...)
   var total int64
   seq:=[]int{0,1,2,1,0,2}
   for tick:=range 18{
    rev:=seq[tick%len(seq)]
    s,e:=OpenStore(root);mustOK(t,e)
    if tick==0{mustOK(t,s.CreateBucket("b"))}
    parts:=func(prefix string,b []byte,fn func(string,[]byte)){
     const width=128<<10
     for i,o:=0,0;o<len(b);i,o=i+1,o+width{fn(fmt.Sprintf("%s/%03d",prefix,i),b[o:min(len(b),o+width)])}
    }
    put:=func(k string,b []byte){_,e:=s.PutObject("b",k,b,"application/octet-stream",nil);mustOK(t,e)}
    parts("release",zip[rev],put)
    if layout!="period-mixed"{s.sealSegments()}
    if tick==0{
     for i,b:=range curr{
      parts(fmt.Sprintf("catalog-%d",i),b,put)
      if layout!="period-mixed"{s.sealSegments()}
     }
    }
    if tick%3==2{
     curr[0]=[][]byte{x,y,base[0]}[(tick/3)%3]
     parts("catalog-0",curr[0],put)
    }
    s.sealSegments()
    prior:=1
    prune,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&prior});mustOK(t,e)
    mustOK(t,s.ApplyHistoryPrune(&prune))
    s.sealSegments()
    before,_:=lr556Disk(t,s)
    rr,e:=s.computeReachability(false);mustOK(t,e)
    if !rr.OK(){t.Fatal("invalid exact reachability before repack")}
    opt:=repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:defaultRepackMaxLivePercent,Compress:true,RawMinBenefit:archiveMinBenefit}
    if layout=="family-compact-small"{opt.ConsolidateBelow,opt.ConsolidateMin=256<<10,3}
    r,e:=s.repack(rr,opt);mustOK(t,e)
    total+=r.BytesWritten
    mustOK(t,s.Close())
    s,e=OpenStore(root);mustOK(t,e)
    after,packs:=lr556Disk(t,s)
    for _,p:=range s.packSnap().packs{if !p.open{_,_,e=verifyPackFile(p.path);mustOK(t,e)}}
    h,signer:=newTestServerAndSignerFor(t,s)
    reads:=0
    get:=func(k string,b []byte){
     uri:="/b/"+k
     q:=httptest.NewRequest(http.MethodGet,uri,nil);signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
     w:=httptest.NewRecorder();h.ServeHTTP(w,q)
     if w.Code!=200||!bytes.Equal(w.Body.Bytes(),b){t.Fatal("signed survivor differs",k,w.Code)}
     reads++
    }
    parts("release",zip[rev],get)
    for i,b:=range curr{parts(fmt.Sprintf("catalog-%d",i),b,get)}
    mustOK(t,s.Close())
    t.Logf("LR556 row layout=%s tick=%d rev=%d peak=%d post=%d packs=%d reclaimed=%d actual_pack_writes=%d cumulative_pack_writes=%d signed=%d consolidated=%d",layout,tick,rev,before,after,packs,before-after,r.BytesWritten,total,reads,r.ConsolidatedPacks)
   }
  })
 }
}
