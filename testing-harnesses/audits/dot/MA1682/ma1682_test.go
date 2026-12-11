package main

import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "net/http"
 "net/http/httptest"
 "runtime"
 "strings"
 "syscall"
 "testing"
 "time"
)

func ma1682CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1682CompleteListAllocationHoldout(t *testing.T){
 defer func(){ma1671Scratch=false;ma1682DecodeScratch=false;ma1663List=0;ma1676Decode=false}()
 for lane, mode:=range []string{"on","off","on","off"}{
  t.Run(fmt.Sprintf("lane-%d-binary-%s",lane,mode),func(t *testing.T){
   df56Writer(t,true)
   t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
   t.Setenv("ZEROS3_MANIFEST_BINARY",mode)
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e)
   mustOK(t,s.CreateBucket("b"))
   base:=b4Body(541916,cdcMaxChunkSize)
   base=base[:findCDCBoundary(base)]
   for i:=range 420{
    if i>0&&i%53==0{s.sealSegments()}
    body:=base
    if i%7==0{body=bytes.Repeat(base,2)}
    if i%19==0{body=bytes.Repeat(base,127)}
    if i==417 && mode=="off"{body=bytes.Repeat(base,850)}
    _,e=s.PutObject("b",fmt.Sprintf("p/item-%05d",i),body,"application/octet-stream",map[string]string{"cohort":"holdout", "annotation":strings.Repeat("review-",240)});mustOK(t,e)
   }
   s.sealSegments()
   if lane>=2 {
    rr,e:=s.computeReachability(false);mustOK(t,e)
    if !rr.OK(){t.Fatal("source pack coverage missing")}
    r,e:=s.repack(rr,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,Compress:true,Recompress:true});mustOK(t,e)
    if !r.LiveSetOK||r.PacksRewritten==0 {t.Fatal("no recompression")}
   }
   mustOK(t,s.nsConsolidate(true));mustOK(t,s.Close())
   s,e=openStore(dir,false,true);mustOK(t,e);defer s.Close()
   packed,deflated:=0,0
   for i:=range 420{
    ent,e:=s.lookupObject("b",fmt.Sprintf("p/item-%05d",i));mustOK(t,e)
    if loc,ok:=s.packLookup(ent.manifestSHA256);ok{packed++;if loc.codec!=packCodecRaw{deflated++}}
   }
   if packed<400 || (mode=="off" && packed==420){t.Fatal("not a valid mixed route fixture",mode,packed)}
   ent,e:=s.lookupObject("b","p/item-00000");mustOK(t,e)
   first,e:=s.loadManifestBytes(ent.manifestUUID,ent.manifestSHA256);mustOK(t,e)
   if lane>=2 && deflated<100{t.Fatal("not enough compressed manifest controls",deflated)}
   if isBinaryManifest(first)!=(mode=="on"){t.Fatal("unexpected manifest route")}
   h,signer:=newTestServerAndSignerFor(t,s)
   const uri="/b?list-type=2&max-keys=420"
   q:=func()*httptest.ResponseRecorder{
    r:=httptest.NewRequest(http.MethodGet,uri,nil)
    signTestRequest(t,r,signer,"/b","list-type=2&max-keys=420",nil,time.Now(),nil)
    w:=httptest.NewRecorder();h.ServeHTTP(w,r)
    if w.Code!=200 || !bytes.Contains(w.Body.Bytes(),[]byte("p/item-00419")){t.Fatal("full signed listing differs",w.Code)}
    return w
   }
   ma1671Scratch=false;ma1682DecodeScratch=false;ma1663List=0;ma1676Decode=false
   want:=sha256.Sum256(q().Body.Bytes())
   for pair:=range 6{
    for step:=range 3{
     arm:=(pair+step)%3;ma1671Scratch=arm>0
     ma1663List=0;if arm>0{ma1663List=1}
     ma1676Decode=arm>0
     ma1682DecodeScratch=arm==2
     replies:=make([]*httptest.ResponseRecorder,14)
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     cpu,wall:=ma1682CPU(t),time.Now()
     for i:=range replies{replies[i]=q()}
     elapsed,pCPU:=time.Since(wall).Nanoseconds(),ma1682CPU(t)-cpu
     runtime.ReadMemStats(&b)
     for _,w:=range replies{if sha256.Sum256(w.Body.Bytes())!=want{t.Fatal("XML buffer lifetime changed",arm)}}
     t.Logf("MA1682 row lane=%d binary=%s arm=%d pair=%d requests=%d packed_manifest_routes=%d compressed_routes=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d proof=%x",lane,mode,arm,pair,len(replies),packed,deflated,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,pCPU,elapsed,want)
    }
   }
  })
 }
}
