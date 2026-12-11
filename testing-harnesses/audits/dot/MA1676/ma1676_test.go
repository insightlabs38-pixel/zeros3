package main

import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "net/http"
 "net/http/httptest"
 "runtime"
 "syscall"
 "testing"
 "time"
)

func ma1676CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1676ManifestDecodeValueBoundary(t *testing.T){
 defer func(){ma1671Scratch=false;ma1676Decode=false}()
 for _,mode:=range []string{"on","off"}{
  t.Run("binary_"+mode,func(t *testing.T){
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
    _,e=s.PutObject("b",fmt.Sprintf("p/item-%05d",i),body,"application/octet-stream",map[string]string{"cohort":"holdout"});mustOK(t,e)
   }
   s.sealSegments()
   mustOK(t,s.nsConsolidate(true));mustOK(t,s.Close())
   s,e=openStore(dir,false,true);mustOK(t,e);defer s.Close()
   packed:=0
   for i:=range 420{
    ent,e:=s.lookupObject("b",fmt.Sprintf("p/item-%05d",i));mustOK(t,e)
    if _,ok:=s.packLookup(ent.manifestSHA256);ok{packed++}
   }
   if packed<400 || (mode=="off" && packed==420){t.Fatal("not a valid mixed route fixture",mode,packed)}
   ent,e:=s.lookupObject("b","p/item-00000");mustOK(t,e)
   first,e:=s.loadManifestBytes(ent.manifestUUID,ent.manifestSHA256);mustOK(t,e)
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
   ma1671Scratch=true
   ma1676Decode=false
   want:=sha256.Sum256(q().Body.Bytes())
   for pair:=range 9{
    for step:=range 2{
     arm:=(pair+step)%2;ma1676Decode=arm==1
     replies:=make([]*httptest.ResponseRecorder,14)
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     cpu,wall:=ma1676CPU(t),time.Now()
     for i:=range replies{replies[i]=q()}
     elapsed,pCPU:=time.Since(wall).Nanoseconds(),ma1676CPU(t)-cpu
     runtime.ReadMemStats(&b)
     for _,w:=range replies{if sha256.Sum256(w.Body.Bytes())!=want{t.Fatal("XML buffer lifetime changed",arm)}}
     t.Logf("MA1676 row binary=%s arm=%d pair=%d requests=%d packed_manifest_routes=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d proof=%x",mode,arm,pair,len(replies),packed,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,pCPU,elapsed,want)
    }
   }
  })
 }
}
