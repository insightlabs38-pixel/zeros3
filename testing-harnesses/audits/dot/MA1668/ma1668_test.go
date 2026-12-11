package main

import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "runtime"
 "runtime/pprof"
 "testing"
 "time"
)

func ma1668Profile(t *testing.T,path,name string) {
 f,e:=os.Create(path);mustOK(t,e)
 mustOK(t,pprof.Lookup(name).WriteTo(f,0));mustOK(t,f.Close())
}
func TestMA1668SignedListProfiles(t *testing.T){
 for _,mode:=range []string{"on","off"}{
  t.Run("binary_"+mode,func(t *testing.T){
   df56Writer(t,true)
   t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
   t.Setenv("ZEROS3_MANIFEST_BINARY",mode)
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e)
   mustOK(t,s.CreateBucket("b"))
   base:=b4Body(445625,cdcMaxChunkSize)
   base=base[:findCDCBoundary(base)]
   for i:=range 768{
    if i>0&&i%97==0{s.sealSegments()}
    body:=base; if i%7==0{body=bytes.Repeat(base,2)}
    // Include several legitimately large chunk-reference lists without creating
    // a comparable volume of unique payload data.
    if i%17==0{body=bytes.Repeat(base,120)}
    _,e=s.PutObject("b",fmt.Sprintf("p/item-%05d",i),body,"application/octet-stream",map[string]string{"suite":"receipt"});mustOK(t,e)
   }
   mustOK(t,s.nsConsolidate(true));mustOK(t,s.Close())
   s,e=openStore(dir,false,true);mustOK(t,e);defer s.Close()
   entry,e:=s.lookupObject("b","p/item-00000");mustOK(t,e)
   manifest,e:=s.loadManifestBytes(entry.manifestUUID,entry.manifestSHA256);mustOK(t,e)
   if isBinaryManifest(manifest)!=(mode=="on"){t.Fatal("wrong persisted manifest format",mode)}
   h,signer:=newTestServerAndSignerFor(t,s)
   const uri="/b?list-type=2&max-keys=768"
   q:=func()[32]byte{
    r:=httptest.NewRequest(http.MethodGet,uri,nil)
    signTestRequest(t,r,signer,"/b","list-type=2&max-keys=768",nil,time.Now(),nil)
    w:=httptest.NewRecorder();h.ServeHTTP(w,r)
    if w.Code!=200 || !bytes.Contains(w.Body.Bytes(),[]byte("p/item-00767")){t.Fatal("full signed list differs",w.Code)}
    return sha256.Sum256(w.Body.Bytes())
   }
   want:=q()
   runtime.GC()
   ma1668Profile(t,"../tmp/"+mode+"-before.pb","allocs")
   f,e:=os.Create("../tmp/"+mode+"-cpu.pb");mustOK(t,e)
   mustOK(t,pprof.StartCPUProfile(f))
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a)
   n:=0
   start:=time.Now()
   for time.Since(start)<900*time.Millisecond {
    if q()!=want{pprof.StopCPUProfile();f.Close();t.Fatal("signed XML proof changed")}
    n++
   }
   elapsed:=time.Since(start)
   runtime.ReadMemStats(&b)
   pprof.StopCPUProfile();mustOK(t,f.Close())
   runtime.GC()
   ma1668Profile(t,"../tmp/"+mode+"-after.pb","allocs")
   t.Logf("MA1668 profile binary=%s requests=%d alloc=%d count=%d wall_ns=%d proof=%x",mode,n,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,elapsed.Nanoseconds(),want)
  })
 }
}
