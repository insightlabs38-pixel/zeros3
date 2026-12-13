package main
import(
 "bytes"
 "compress/gzip"
 "fmt"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "path/filepath"
 "strconv"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)
func TestMA2537FullReplicationWithOneRoundCoding(t *testing.T){
 const count=24
 for _,family:=range []string{"curl-8.24.0","cmake-4.3.6"}{
  t.Run(family,func(t *testing.T){
   body,e:=os.ReadFile(filepath.Join(os.Getenv("MA2537_CORPUS"),family+".tar.gz"));mustOK(t,e)
   p:=newDF86ReplPeers(t,count)
   p.cfg.IfUnchanged=true
   src,e:=url.Parse(p.cfg.Source.Endpoint);mustOK(t,e)
   dst,e:=url.Parse(p.cfg.Dest.Endpoint);mustOK(t,e)
   _,e=p.src.store.PutObject("source","anchor",body,"application/octet-stream",nil);mustOK(t,e)
   _,e=p.dst.store.PutObject("destination","anchor",body,"application/octet-stream",nil);mustOK(t,e)
   copyInto:=func(s *Store,b,k,meta string){
    _,_,e:=s.CopyObject(CopyObjectRequest{SrcBucket:b,SrcKey:"anchor",DstBucket:b,DstKey:k,
     Directive:metadataDirectiveReplace,ContentType:"application/octet-stream",Metadata:map[string]string{"value":meta}})
    mustOK(t,e)
   }
   for i:=range count{copyInto(p.src.store,"source",fmt.Sprintf("objects/%03d",i),fmt.Sprint(i))}
   var zipMu sync.Mutex
   var buf bytes.Buffer
   z,e:=gzip.NewWriterLevel(&buf,3);mustOK(t,e)
   for _,same:=range []int{18,24}{
    for _,rate:=range []int64{0,5<<20}{
     for rep:=range 3{
      for j:=range 3{
       arm:=(j+rep)%3
       prefix:=fmt.Sprintf("replica/group-%d-%d-%d-%d",same,rate,rep,arm)
       for i:=range count{
        if i>=same&&i==count-1{continue}
        value:=fmt.Sprint(i)
        if i>=same{value="old"}
        copyInto(p.dst.store,"destination",fmt.Sprintf("%s/%03d",prefix,i),value)
       }
       var from,to,calls atomic.Int64
       p.mu.Lock()
       p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
        if r.URL.Path!=nativeBatchDescribe{return false}
        rec:=httptest.NewRecorder()
        switch r.Host{
        case src.Host:p.src.ServeHTTP(rec,r)
        case dst.Host:p.dst.ServeHTTP(rec,r)
        default:t.Error("unexpected host");return false
        }
        payload:=rec.Body.Bytes()
        for k,vs:=range rec.Header(){for _,v:=range vs{w.Header().Add(k,v)}}
        if arm==2&&r.Host==src.Host&&r.Header.Get("Accept-Encoding")=="gzip"&&rec.Code==200 {
         zipMu.Lock();buf.Reset();z.Reset(&buf)
         _,e:=z.Write(payload);if e==nil{e=z.Close()}
         if e!=nil{zipMu.Unlock();t.Error(e);return true}
         payload=bytes.Clone(buf.Bytes());zipMu.Unlock()
         w.Header().Set("Content-Encoding","gzip")
        }
        if r.Host==src.Host{from.Add(int64(len(payload)))}else{to.Add(int64(len(payload)))}
        calls.Add(1)
        w.Header().Set("Content-Length",strconv.Itoa(len(payload)))
        if rate!=0{time.Sleep(7*time.Millisecond+time.Duration(int64(len(payload))*int64(time.Second)/rate))}
        w.WriteHeader(rec.Code);w.Write(payload);return true
       }
       p.mu.Unlock()
       cfg:=p.cfg;cfg.DestPrefix=prefix
       start:=time.Now();r,e:=replicateNamespace(cfg);ns:=time.Since(start).Nanoseconds();mustOK(t,e)
       if !r.OK()||r.Replicated!=count||r.Stats.Unchanged!=same||r.Stats.UploadedBytes!=0||calls.Load()!=2{
        t.Fatalf("changed publish outcome %s: %+v (describes %d)",prefix,r,calls.Load())
       }
       for i:=range count{
        key:=fmt.Sprintf("%s/%03d",prefix,i)
        h,current,e:=p.dst.store.ListVersions("destination",key);mustOK(t,e)
        prior:=0;if i>=same&&i<count-1{prior=1}
        if current==nil||len(h)!=prior{t.Fatal("history differs",key,len(h),prior)}
        _,m,e:=p.dst.store.HeadObject("destination",key);mustOK(t,e)
        if len(m.Metadata)!=1||m.Metadata[0].Value!=fmt.Sprint(i){t.Fatal("incorrect copy metadata",key)}
       }
       _,got,e:=p.dst.store.GetObject("destination",fmt.Sprintf("%s/%03d",prefix,count-1));mustOK(t,e)
       if !bytes.Equal(got,body){t.Fatal("body differs")}
       t.Logf("MA2537 lane=%s same=%d rate=%d rep=%d arm=%d ns=%d source=%d dest=%d",family,same,rate,rep,arm,ns,from.Load(),to.Load())
      }
     }
    }
   }
  })
 }
}
