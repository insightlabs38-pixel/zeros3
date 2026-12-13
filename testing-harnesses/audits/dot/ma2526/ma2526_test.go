package main

import(
 "fmt"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "path/filepath"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)

func TestMA2526DescribeLinkDomains(t *testing.T){
 const rate int64=5*1024*1024 // byte/s of imposed service, no real WAN claimed
 const count=24
 for _,fixture:=range []string{"curl-8.24.0","cmake-4.3.6"}{
  t.Run(fixture,func(t *testing.T){
   release,e:=os.ReadFile(filepath.Join(os.Getenv("MA2526_CORPUS"),fixture+".tar.gz"));mustOK(t,e)
   p:=newDF86ReplPeers(t,count)
   p.cfg.IfUnchanged=true
   source,e:=url.Parse(p.cfg.Source.Endpoint);mustOK(t,e)
   target,e:=url.Parse(p.cfg.Dest.Endpoint);mustOK(t,e)
   fixtures:=map[string][]byte{}
   for i:=range count{
    key:=fmt.Sprintf("objects/%03d",i)
    fixtures[key]=release
    meta:=map[string]string{"key":key}
    _,e=p.src.store.PutObject("source",key,release,"application/octet-stream",meta);mustOK(t,e)
    _,e=p.dst.store.PutObject("destination",fmt.Sprintf("replica/%03d",i),release,"application/octet-stream",meta);mustOK(t,e)
   }
   for rep:=range 3 {
    for j:=range 4 {
     arm:=(j+rep)%4 // local, separate links, shared link, destination-only bottleneck
     var lane sync.Mutex
     var from,to atomic.Int64
     p.mu.Lock()
     p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
      if r.URL.Path!=nativeBatchDescribe{return false}
      response:=httptest.NewRecorder()
      var ctl *Server
      switch r.Host{
      case source.Host:ctl=p.src
      case target.Host:ctl=p.dst
      default:t.Errorf("unexpected peer host");return false
      }
      ctl.ServeHTTP(response,r)
      transfer:=int64(response.Body.Len())
      if ctl==p.src{from.Add(transfer)}else{to.Add(transfer)}
      delay:=time.Duration(transfer*int64(time.Second)/rate)
      switch arm{
      case 1:time.Sleep(delay)
      case 2:lane.Lock();time.Sleep(delay);lane.Unlock()
      case 3:if ctl==p.dst{time.Sleep(delay)}
      }
      for key,v:=range response.Header(){for _,value:=range v{w.Header().Add(key,value)}}
      w.WriteHeader(response.Code);w.Write(response.Body.Bytes())
      return true
     }
     p.mu.Unlock()
     started:=time.Now()
     result,e:=replicateNamespace(p.cfg);elapsed:=time.Since(started)
     mustOK(t,e)
     if !result.OK()||result.Replicated!=count||result.Stats.Unchanged!=count||result.Stats.UploadedBytes!=0{t.Fatalf("incorrect unchanged cohort: %+v",result)}
     if from.Load()==0||to.Load()==0{t.Fatal("did not record both peers")}
     var name= []string{"local","separate","shared","destination"}[arm]
     t.Logf("MA2526 lane=%s mode=%s rep=%d ns=%d source=%d dest=%d unchanged=%d",fixture,name,rep,elapsed.Nanoseconds(),from.Load(),to.Load(),result.Stats.Unchanged)
    }
   }
   df86CheckReplica(t,p.dst,fixtures)
   history,v,e:=p.dst.store.ListVersions("destination","replica/000");mustOK(t,e)
   if len(history)!=0||v==nil{t.Fatal("no-op sync altered version history")}
  })
 }
}
