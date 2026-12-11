package main

import (
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "slices"
 "syscall"
 "testing"
 "time"
)

type lr546Span struct{start,end int64}
func lr546Aligned(spans []lr546Span,unit int64)int64{
 var n int64
 for _,s:=range spans{
  a,b:=(s.start+unit-1)/unit*unit,s.end/unit*unit
  if b>a {n+=b-a}
 }
 return n
}

func TestLR546ReleaseDiscardGeometry(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 df56Writer(t,true)
 old:=segMinSealBytes
 segMinSealBytes=64<<20
 t.Cleanup(func(){segMinSealBytes=old})
 for _,lane:=range []string{"sealed-by-revision","single-active-pack","retain-one-old"}{
  t.Run(lane,func(t *testing.T){
   root:=t.TempDir()
   s,e:=OpenStore(root);mustOK(t,e)
   mustOK(t,s.CreateBucket("b"))
   latest:=map[int][]byte{}
   for rev:=range 3{
    for i:=range 4{
     b,e:=os.ReadFile(fmt.Sprintf("../tmp/rev%d-file%d",rev,i));mustOK(t,e)
     if len(b)<8192 {t.Fatal("source asset missing or truncated",rev,i)}
     _,e=s.PutObject("b",fmt.Sprintf("item-%03d",i),b,"application/octet-stream",nil)
     mustOK(t,e)
     latest[i]=b
    }
    if lane!="single-active-pack"{s.sealSegments()}
   }
   z:=0
   if lane=="retain-one-old"{z=1}
   plan,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&z});mustOK(t,e)
   mustOK(t,s.ApplyHistoryPrune(&plan))
   s.sealSegments()
   mustOK(t,s.Close())
   s,e=OpenStore(root);mustOK(t,e)
   defer s.Close()
   rr,e:=s.computeReachability(false);mustOK(t,e)
   if !rr.OK(){t.Fatal("cannot establish exact live set")}
   live:=rr.liveSet()
   var fileBytes,blocks,deadBytes,liveBytes,wholeDead,allMixturePages,four,sixteen,sixtyFour,allPackBytes int64
   var mixed,spansCount int
   for _,p:=range s.packSnap().packs{
    if p.open{continue}
    stat,e:=os.Stat(p.path);mustOK(t,e)
    allPackBytes+=stat.Sys().(*syscall.Stat_t).Blocks*512
    _,es,e:=verifyPackFile(p.path);mustOK(t,e)
    slices.SortFunc(es,func(a,b packEntry)int{if a.off<b.off{return -1};if a.off>b.off{return 1};return 0})
    var spans []lr546Span
    var pDead,pLive int64
    for _,r:=range es{
     a,b:=int64(r.off)-r.recHdr(),int64(r.off)+int64(r.stored)
     if a<packHeaderSize||b>stat.Size(){t.Fatal("record outside file")}
     if r.codec!=packCodecRaw || live.has(r.sha) {
      pLive+=b-a
      continue
     }
     pDead+=b-a
     if len(spans)>0 && spans[len(spans)-1].end==a{
      spans[len(spans)-1].end=b
     }else{spans=append(spans,lr546Span{a,b})}
    }
    if pLive==0{
     wholeDead+=stat.Sys().(*syscall.Stat_t).Blocks*512
     continue
    }
    if pDead==0{continue}
    mixed++;spansCount+=len(spans)
    fileBytes+=stat.Size()
    blocks+=stat.Sys().(*syscall.Stat_t).Blocks*512
    deadBytes+=pDead
    liveBytes+=pLive
    allMixturePages+=stat.Size()/4096*4096
    four+=lr546Aligned(spans,4<<10)
    sixteen+=lr546Aligned(spans,16<<10)
    sixtyFour+=lr546Aligned(spans,64<<10)
   }
   if four>deadBytes || sixteen>four || sixtyFour>sixteen || four>allMixturePages{t.Fatal("invalid test geometry",mixed,four,sixteen,sixtyFour)}
   h,signer:=newTestServerAndSignerFor(t,s)
   for i,b:=range latest{
    path:=fmt.Sprintf("/b/item-%03d",i)
    r:=httptest.NewRequest(http.MethodGet,path,nil)
    r.Header.Set("Range","bytes=80-4175")
    signTestRequest(t,r,signer,path,"",nil,time.Now(),nil)
    w:=httptest.NewRecorder();h.ServeHTTP(w,r)
    if w.Code!=206||!bytes.Equal(w.Body.Bytes(),b[80:4176]){t.Fatal("survivor range differs",i,w.Code)}
   }
   t.Logf("LR546 row lane=%s mixed=%d runs=%d logical_files=%d allocated_files=%d store_pack_blocks=%d logical_dead_records=%d live_records=%d whole_dead_allocated=%d aligned4k=%d aligned16k=%d aligned64k=%d signed=%d",lane,mixed,spansCount,fileBytes,blocks,allPackBytes,deadBytes,liveBytes,wholeDead,four,sixteen,sixtyFour,len(latest))
  })
 }
}
