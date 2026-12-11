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

type lr544Span struct{start,end int64}
func lr544Aligned(spans []lr544Span,unit int64)int64{
 var n int64
 for _,s:=range spans{
  a,b:=(s.start+unit-1)/unit*unit,s.end/unit*unit
  if b>a {n+=b-a}
 }
 return n
}

func TestLR544DiscardGeometry(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 df56Writer(t,true)
 old:=segMinSealBytes
 segMinSealBytes=64<<20
 t.Cleanup(func(){segMinSealBytes=old})
 for _,lane:=range []string{"interleaved","clustered","shared-bodies"}{
  t.Run(lane,func(t *testing.T){
   root:=t.TempDir()
   s,e:=OpenStore(root);mustOK(t,e)
   mustOK(t,s.CreateBucket("b"))
   const n=32
   dead:=func(i int)bool{if lane=="clustered"{return i%16<8};return i%2==0}
   bodies:=map[int][]byte{}
   for i:=range n{
    seed:=10000+i*791
    if lane=="shared-bodies"{seed=10000+(i/2)*791}
    b:=b4Body(seed,(48+((i/2)*13)%160)<<10)
    if !dead(i){bodies[i]=b}
    _,e=s.PutObject("b",fmt.Sprintf("item-%03d",i),b,"application/octet-stream",nil)
    mustOK(t,e)
    if i%16==15{s.sealSegments()}
   }
   for i:=range n{
    if dead(i){mustOK(t,s.DeleteObject("b",fmt.Sprintf("item-%03d",i)))}
   }
   z:=0
   plan,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&z});mustOK(t,e)
   mustOK(t,s.ApplyHistoryPrune(&plan))
   s.sealSegments()
   mustOK(t,s.Close())
   s,e=OpenStore(root);mustOK(t,e)
   defer s.Close()
   rr,e:=s.computeReachability(false);mustOK(t,e)
   if !rr.OK(){t.Fatal("cannot establish exact live set")}
   live:=rr.liveSet()
   var fileBytes,blocks,deadBytes,liveBytes,wholeDead,allMixturePages,four,sixteen,sixtyFour int64
   var mixed,spansCount int
   for _,p:=range s.packSnap().packs{
    if p.open{continue}
    stat,e:=os.Stat(p.path);mustOK(t,e)
    _,es,e:=verifyPackFile(p.path);mustOK(t,e)
    slices.SortFunc(es,func(a,b packEntry)int{if a.off<b.off{return -1};if a.off>b.off{return 1};return 0})
    var spans []lr544Span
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
     }else{spans=append(spans,lr544Span{a,b})}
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
    four+=lr544Aligned(spans,4<<10)
    sixteen+=lr544Aligned(spans,16<<10)
    sixtyFour+=lr544Aligned(spans,64<<10)
   }
   if mixed==0 || four>deadBytes || sixteen>four || sixtyFour>sixteen || four>allMixturePages{t.Fatal("invalid test geometry",mixed,four,sixteen,sixtyFour)}
   h,signer:=newTestServerAndSignerFor(t,s)
   for i,b:=range bodies{
    path:=fmt.Sprintf("/b/item-%03d",i)
    r:=httptest.NewRequest(http.MethodGet,path,nil)
    r.Header.Set("Range","bytes=80-4175")
    signTestRequest(t,r,signer,path,"",nil,time.Now(),nil)
    w:=httptest.NewRecorder();h.ServeHTTP(w,r)
    if w.Code!=206||!bytes.Equal(w.Body.Bytes(),b[80:4176]){t.Fatal("survivor range differs",i,w.Code)}
   }
   t.Logf("LR544 row lane=%s mixed=%d runs=%d logical_files=%d allocated_files=%d logical_dead_records=%d live_records=%d whole_dead_allocated=%d aligned4k=%d aligned16k=%d aligned64k=%d signed=%d",lane,mixed,spansCount,fileBytes,blocks,deadBytes,liveBytes,wholeDead,four,sixteen,sixtyFour,len(bodies))
  })
 }
}
