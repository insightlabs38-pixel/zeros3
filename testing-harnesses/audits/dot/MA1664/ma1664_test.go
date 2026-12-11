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
func ma1664CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1664ListWorkspace(t *testing.T){
 defer func(){ma1663List=0}()
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 for _,change:=range []bool{false,true}{
  t.Run(fmt.Sprintf("suffix-%v",change),func(t *testing.T){
   s,e:=OpenStore(t.TempDir());mustOK(t,e)
   defer s.Close()
   mustOK(t,s.CreateBucket("b"))
   key:=func(i int)string{return fmt.Sprintf("prefix-%02d/item-%06d-%016x",i/1024,i,uint64(i)*0x9e3779b97f4a7c15)}
   body:=[]byte("stable namespace item")
   const n=6144
   for i:=range n{
    _,e=s.PutObject("b",key(i),body,"application/octet-stream",nil);mustOK(t,e)
   }
   mustOK(t,s.nsConsolidate(true))
   if change{
    for i:=0;i<n;i+=97{
     mustOK(t,s.DeleteObject("b",key(i)))
     _,e=s.PutObject("b",key(n+i),body,"application/octet-stream",nil);mustOK(t,e)
    }
   }
   h,signer:=newTestServerAndSignerFor(t,s)
   var want [32]byte
   for pair:=range 9{
    for step:=range 4{
     arm:=(pair+step)%4;ma1663List=[4]int{0,3,5,7}[arm]
     hasher:=sha256.New()
     var pages [48]listObjectsV2Page
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     cpu,wall:=ma1664CPU(t),time.Now()
     for i:=range 48{
      // Includes plain, delimiter seek, and prefix-filtered paths.
      prefix,delim,after:="","",""
      if i%4==1{prefix=fmt.Sprintf("prefix-%02d/",i%6)}
      if i%4==2{delim="/"}
      if i%4==3{after=key(1025)}
      page,e:=s.ListObjectsV2("b",prefix,delim,after,1000);mustOK(t,e)
      if len(page.contents)==0 && delim=="" {t.Fatal("listing unexpectedly empty")}
      pages[i]=page
     }
     pCPU,pWall:=ma1664CPU(t)-cpu,time.Since(wall).Nanoseconds()
     runtime.ReadMemStats(&b)
     for _,page:=range pages{
      fmt.Fprintf(hasher,"%t %q %q %d\n",page.truncated,page.lastConsumedKey,page.commonPrefixes,len(page.contents))
      for _,x:=range page.contents{
       fmt.Fprintf(hasher,"%q %q %x %d %q %q %d\n",x.key,x.entry.manifestUUID,x.entry.manifestSHA256,x.entry.size,x.entry.etag,x.entry.contentType,x.entry.seq)
      }
     }
     var got [32]byte
     copy(got[:],hasher.Sum(nil))
     if want==([32]byte{}){want=got}
     if got!=want{t.Fatal("list result changed")}
     for _,u:=range []string{"/b/"+key(n-1),"/b?list-type=2&max-keys=7&prefix=prefix-01%2F"}{
      q:=httptest.NewRequest(http.MethodGet,u,nil)
      path,query,_:=strings.Cut(u,"?")
      signTestRequest(t,q,signer,path,query,nil,time.Now(),nil)
      w:=httptest.NewRecorder();h.ServeHTTP(w,q)
      if w.Code!=200||(!strings.Contains(u,"?")&&!bytes.Equal(w.Body.Bytes(),body))|| (strings.Contains(u,"?")&&!bytes.Contains(w.Body.Bytes(),[]byte(key(1025)))){t.Fatal("signed list/read changed",w.Code)}
     }
     t.Logf("MA1664 row suffix=%v pair=%d arm=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d proof=%x",change,pair,arm,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,pCPU,pWall,got)
    }
   }
  })
 }
}
