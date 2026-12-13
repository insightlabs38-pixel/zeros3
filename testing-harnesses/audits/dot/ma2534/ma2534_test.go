package main
import(
 "bytes"
 "compress/gzip"
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strconv"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)
func TestMA2534OneRoundGzipClient(t *testing.T){
 for _,name:=range []string{"curl-8.24.0","cmake-4.3.6"}{
  t.Run(name,func(t *testing.T){
   archive,e:=os.ReadFile(filepath.Join(os.Getenv("MA2534_CORPUS"),name+".tar.gz"));mustOK(t,e)
   p:=newDF86Peer(t,"b")
   rows:=make([]nativeBatchObject,0,24)
   for i:=range 24{
    key:=fmt.Sprintf("fixture/%03d",i)
    _,e:=p.srv.store.PutObject("b",key,archive,"application/octet-stream",nil);mustOK(t,e)
    rows=append(rows,nativeBatchObject{Bucket:"b",Key:key})
   }
   request,e:=json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version:nativeBatchVersion,Items:rows});mustOK(t,e)
   var active atomic.Bool
   var rate,observed atomic.Int64
   var scratch bytes.Buffer
   var zipMu sync.Mutex
   zipped,e:=gzip.NewWriterLevel(&scratch,3);mustOK(t,e)
   p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
    if r.URL.Path!=nativeBatchDescribe{return false}
    rec:=httptest.NewRecorder()
    p.srv.ServeHTTP(rec,r) // ordinary signed verification and describe limits
    b:=rec.Body.Bytes()
    for k,values:=range rec.Header(){for _,v:=range values{w.Header().Add(k,v)}}
    if active.Load()&&r.Header.Get("Accept-Encoding")=="gzip"&&rec.Code==http.StatusOK{
     zipMu.Lock();scratch.Reset();zipped.Reset(&scratch)
     _,err:=zipped.Write(b)
     if err==nil{err=zipped.Close()}
     if err!=nil{zipMu.Unlock();t.Error(err);return true}
     b=bytes.Clone(scratch.Bytes())
     zipMu.Unlock()
     w.Header().Set("Content-Encoding","gzip")
    }
    observed.Store(int64(len(b)))
    w.Header().Set("Content-Length",strconv.Itoa(len(b)))
    if n:=rate.Load();n>0{time.Sleep(time.Duration(int64(len(b))*int64(time.Second)/n))}
    w.WriteHeader(rec.Code);w.Write(b)
    return true
   }
   cfg:=p.cfg()
   get:=func(c syncClientConfig,limit int64)(*http.Response,[]byte,error){
    return c.signAndDoLimit(context.Background(),http.MethodPost,nativeBatchDescribe,request,map[string]string{"Content-Type":"application/json"},limit)
   }
   r,raw,e:=get(cfg,maxNativeBatchBytes);mustOK(t,e)
   if r.StatusCode!=200||r.Uncompressed||len(raw)==0{t.Fatal("incorrect plain reference")}
   active.Store(true)
   r,exact,e:=get(cfg,maxNativeBatchBytes);mustOK(t,e)
   if !r.Uncompressed||!bytes.Equal(exact,raw)||observed.Load()>=int64(len(raw)){t.Fatal("wrong negotiated compression")}
   if _,_,e=get(cfg,int64(len(raw)-1));!errors.Is(e,errPeerResponseTooLarge){t.Fatalf("decoded limit not enforced: %v",e)}
   transport:=http.DefaultTransport.(*http.Transport).Clone()
   defer transport.CloseIdleConnections();transport.DisableCompression=true
   c:=cfg;c.HTTPClient=&http.Client{Transport:transport,Timeout:15*time.Second}
   r,exact,e=get(c,maxNativeBatchBytes);mustOK(t,e)
   if r.Uncompressed||r.Header.Get("Content-Encoding")!=""||!bytes.Equal(exact,raw)||observed.Load()!=int64(len(raw)){t.Fatal("plain client mismatch")}
   for _,rps:=range []int64{0,5<<20}{
    rate.Store(rps)
    for rep:=range 3{
     for j:=range 3{
      arm:=(rep+j)%3
      active.Store(arm==2)
      now:=time.Now()
      r,body,e:=get(cfg,maxNativeBatchBytes);ns:=time.Since(now).Nanoseconds()
      mustOK(t,e)
      if r.Uncompressed!=(arm==2)||!bytes.Equal(body,raw){t.Fatal("unexpected wire/control case")}
      t.Logf("MA2534 lane=%s rate=%d rep=%d arm=%d ns=%d plain=%d wire=%d",name,rps,rep,arm,ns,len(raw),observed.Load())
     }
    }
   }
  })
 }
}
