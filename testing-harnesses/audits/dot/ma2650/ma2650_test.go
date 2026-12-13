package main

import (
 "bytes"
 "compress/gzip"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "reflect"
 "runtime"
 "strconv"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)

func TestMA2650SignedNativeDescribeCompression(t *testing.T){
 for _,cohort:=range []string{"distinct_releases","cmake_aliases","wide_aliases"}{
  t.Run(cohort,func(t *testing.T){
   p:=newDF86Peer(t,"b")
   cfg:=p.cfg()
   var selectors []nativeBatchObject
   add:=func(key string,data []byte){
    _,e:=p.srv.store.PutObject("b",key,data,"application/octet-stream",map[string]string{"type":cohort});mustOK(t,e)
    selectors=append(selectors,nativeBatchObject{Bucket:"b",Key:key})
   }
   switch cohort{
   case "distinct_releases":
    for _,n:=range []string{"cmake5","cmake6","curl23","curl24"}{
     v,e:=os.ReadFile(os.Getenv("MA2650_"+n));mustOK(t,e);add(n,v)
    }
   default:
    var data []byte
    if cohort=="cmake_aliases"{var e error;data,e=os.ReadFile(os.Getenv("MA2650_cmake6"));mustOK(t,e)}else{data=bytes.Repeat(genRandomBytes(260000,1<<20),65)}
    add("seed",data)
    for i:=range 7{
     key:=fmt.Sprintf("alias-%02d",i)
     _,_,e:=p.srv.store.CopyObject(CopyObjectRequest{SrcBucket:"b",SrcKey:"seed",DstBucket:"b",DstKey:key});mustOK(t,e)
     selectors=append(selectors,nativeBatchObject{Bucket:"b",Key:key})
    }
   }
   var compress atomic.Bool
   var actual,baseline atomic.Int64
   var mux sync.Mutex
   pooled,e:=gzip.NewWriterLevel(io.Discard,gzip.BestSpeed);mustOK(t,e)
   p.mu.Lock()
   p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
    if r.URL.Path!=nativeBatchDescribe{return false}
    rec:=httptest.NewRecorder();p.srv.ServeHTTP(rec,r)
    body:=rec.Body.Bytes();baseline.Store(int64(len(body)))
    for k,v:=range rec.Header(){w.Header()[k]=v}
    if rec.Code==http.StatusOK&&compress.Load()&&strings.Contains(r.Header.Get("Accept-Encoding"),"gzip"){
     var dst bytes.Buffer
     mux.Lock()
     pooled.Reset(&dst)
     _,writeErr:=pooled.Write(body)
     closeErr:=pooled.Close()
     mux.Unlock()
     if writeErr!=nil||closeErr!=nil{t.Error(writeErr,closeErr);return false}
     body=dst.Bytes();w.Header().Set("Content-Encoding","gzip")
    }
    actual.Store(int64(len(body)))
    w.Header().Set("Content-Length",strconv.Itoa(len(body)))
    w.WriteHeader(rec.Code);_,_=w.Write(body)
    return true
   }
   p.mu.Unlock()
   want,e:=nativeBatchItems(cfg,nativeBatchDescribe,selectors);mustOK(t,e)
   for i:=range want{
    d,e:=nativeObjectDescription(want[i],selectors[i]);mustOK(t,e)
    if len(d.Chunks)==0 {t.Fatal("full source descriptor missing chunks")}
   }
   for rep:=range 5{for j:=range 3{
    arm:=(rep+j)%3
    compress.Store(arm==2)
    var a,z runtime.MemStats
    runtime.ReadMemStats(&a);start:=time.Now()
    d,e:=nativeBatchItems(cfg,nativeBatchDescribe,selectors)
    ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&z)
    mustOK(t,e)
    if !reflect.DeepEqual(want,d){t.Fatal("signed wire mode altered decoded descriptors")}
    if (actual.Load()<baseline.Load())!=(arm==2){t.Fatal("wire did not use the intended representation")}
    t.Logf("MA2650 cohort=%s rep=%d arm=%d wire=%d decoded=%d alloc=%d ns=%d",cohort,rep,arm,actual.Load(),baseline.Load(),z.TotalAlloc-a.TotalAlloc,ns)
   }}
   // An older or non-negotiating client sees the exact ordinary shape.
   cl:=cfg
   tr:=http.DefaultTransport.(*http.Transport).Clone()
   tr.DisableCompression=true
   defer tr.CloseIdleConnections()
   cl.HTTPClient=&http.Client{Transport:tr}
   compress.Store(true)
   got,e:=nativeBatchItems(cl,nativeBatchDescribe,selectors);mustOK(t,e)
   if !reflect.DeepEqual(got,want)||actual.Load()!=baseline.Load(){t.Fatal("unnegotiated transport altered bytes")}
  })
 }
}
