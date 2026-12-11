package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "net/http"
 "net/http/httptest"
 "runtime"
 "strings"
 "syscall"
 "testing"
 "time"
)

func lr543CPU(t *testing.T) int64 {
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}

func TestLR543VerifiedNamespaceScanAdmission(t *testing.T) {
 defer func(){lr542ScanPages=0}()
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 dir:=t.TempDir()
 s,e:=OpenStore(dir)
 mustOK(t,e)
 mustOK(t,s.CreateBucket("b"))
 const n=24576
 key:=func(i int)string{
  return fmt.Sprintf("dataset/part-%02d/%08d-%016x",i/1024,i,uint64(i)*0x9e3779b97f4a7c15)
 }
 body:=[]byte("fixed test object for namespace verification")
 for i:=range n{
  _,e=s.PutObject("b",key(i),body,"application/octet-stream",nil)
  mustOK(t,e)
 }
 mustOK(t,s.nsConsolidate(true))
 mustOK(t,s.Close())
 t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB","1")
 s,e=openStore(dir,false,true)
 mustOK(t,e)
 defer s.Close()
 if s.ns.gen==nil{t.Fatal("no persisted generation adopted")}
 g:=s.ns.gen
 obj,_:=g.tables()
 if obj.pages()<80 {t.Fatal("namespace not wide enough for the cache pressure experiment",obj.pages())}
 type lane struct{name string;from,rows,scans int}
 all:=[]lane{{"stream-then-heads",0,n,1},{"repeat-fitting",0,3072,3},{"repeat-narrow",17408,1024,3},{"repeat-wide",0,n,3}}
 keys:=make([]string,8)
 for i:=range keys{keys[i]="b\x00"+key(19200+i*661)}
 for _,l:=range all{
  var want [32]byte
  for pair:=range 7{
   for step:=range 4{
    arm:=(pair+step)%4
    lr542ScanPages=[4]int{0,1,4,-1}[arm]
    g.cache=newNSPageCache()
    for _,q:=range keys{
     _,ok,e:=obj.get(q)
     mustOK(t,e)
     if !ok{t.Fatal("hot key missing",q)}
    }
    pre:=g.reads.Load()
    for _,q:=range keys {
     _,ok,e:=obj.get(q);mustOK(t,e);if !ok{t.Fatal("hot key missing in calibration")}
    }
    if d:=g.reads.Load()-pre;d!=0 {t.Fatal("demand calibration should fit without a scan",d)}
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a)
    cpu,wall:=lr543CPU(t),time.Now()
    start:=g.reads.Load()
    digest:=sha256.New()
    var lb [8]byte
    for pass:=range l.scans{
     it:=obj.iter("b\x00"+key(l.from))
     for i:=range l.rows{
      if !it.ok || !strings.HasPrefix(string(it.key),"b\x00dataset/"){
       t.Fatal("exact iteration incomplete",l.name,pass,i,it.err)
      }
      if i==0 || i==l.rows-1 {
       if string(it.key)!="b\x00"+key(l.from+i){t.Fatal("wrong interval endpoint",l.name,i)}
      }
      binary.LittleEndian.PutUint64(lb[:],uint64(len(it.key)))
      digest.Write(lb[:]);digest.Write(it.key)
      binary.LittleEndian.PutUint64(lb[:],uint64(len(it.payload)))
      digest.Write(lb[:]);digest.Write(it.payload)
      it.next()
     }
     mustOK(t,it.err)
    }
    scan:=g.reads.Load()-start
    for _,q:=range keys{
     _,ok,e:=obj.get(q)
     mustOK(t,e)
     if !ok{t.Fatal("hot key missing after scans",q)}
    }
    heads:=g.reads.Load()-start-scan
    ns, elapsed:=lr543CPU(t)-cpu,time.Since(wall).Nanoseconds()
    runtime.ReadMemStats(&b)
    var got [32]byte
    copy(got[:],digest.Sum(nil))
    if want==([32]byte{}) {want=got}
    if got!=want{t.Fatal("verified scan identity differs",l.name,arm)}
    h,signer:=newTestServerAndSignerFor(t,s)
    for _,u:=range []string{"/b/"+key(n-1),"/b?list-type=2&max-keys=3&prefix=dataset%2Fpart-00%2F"}{
     r:=httptest.NewRequest(http.MethodGet,u,nil)
     path,query,_:=strings.Cut(u,"?")
     signTestRequest(t,r,signer,path,query,nil,time.Now(),nil)
     w:=httptest.NewRecorder()
     h.ServeHTTP(w,r)
     if w.Code!=200 || (!strings.Contains(u,"?") && !bytes.Equal(w.Body.Bytes(),body)) || (strings.Contains(u,"?") && !bytes.Contains(w.Body.Bytes(),[]byte(key(2)))){t.Fatal("independent signed read/list differs",u,w.Code)}
    }
    t.Logf("LR543 row lane=%s pair=%d arm=%d pages=%d scan=%d heads=%d alloc=%d cpu_ns=%d wall_ns=%d proof=%x",l.name,pair,arm,obj.pages(),scan,heads,b.TotalAlloc-a.TotalAlloc,ns,elapsed,got)
   }
  }
 }
}
