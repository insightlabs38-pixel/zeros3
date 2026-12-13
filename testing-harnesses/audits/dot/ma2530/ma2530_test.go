package main
import(
 "fmt"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "path/filepath"
 "reflect"
 "slices"
 "sync/atomic"
 "testing"
 "time"
)

func pilotMA2530(cfg namespaceReplicateConfig, rows []xmlContent) (*nativeReplWindow,[]string,error){
 source,dest:=make([]nativeBatchObject,len(rows)),make([]nativeBatchObject,len(rows))
 for i,o:=range rows{
  key,e:=namespaceDestKey(cfg.SourcePrefix,cfg.DestPrefix,o.Key);if e!=nil{return nil,nil,e}
  source[i]=nativeBatchObject{Bucket:cfg.Source.Bucket,Key:o.Key,CompareIdentity:true}
  dest[i]=nativeBatchObject{Bucket:cfg.Dest.Bucket,Key:key,CompareIdentity:true}
 }
 var right []nativeBatchItem
 var destErr error
 done:=make(chan struct{})
 go func(){defer close(done);right,destErr=nativeBatchItems(cfg.Dest,nativeBatchDescribe,dest)}()
 left,e:=nativeBatchItems(cfg.Source,nativeBatchDescribe,source)
 <-done
 if e!=nil{return nil,nil,e}
 if destErr!=nil{return nil,nil,destErr}
 var skip []string
 remaining:=&nativeReplWindow{}
 for i,row:=range rows{
  if left[i].Status==200&&right[i].Status==200{
   src,e:=nativeDestinationDescription(left[i],source[i]);if e!=nil{return nil,nil,e}
   dst,e:=nativeDestinationDescription(right[i],dest[i]);if e!=nil{return nil,nil,e}
   same,known:=descriptorIdentity(src).match(descriptorIdentity(dst))
   if same&&known{skip=append(skip,row.Key);continue}
  }
  remaining.objects=append(remaining.objects,row)
 }
 // Use the ordinary full planner on the unresolved subset. This intentionally
 // charges its second destination describe and does not alter publication.
 if len(remaining.objects)>0 {
  if e:=planNativeReplWindow(cfg,remaining);e!=nil{return nil,nil,e}
 }
 return remaining,skip,nil
}
func TestMA2530MixedProbePlan(t *testing.T){
 const count=24
 const rate int64=5*1024*1024
 for _,version:=range []string{"curl-8.24.0","cmake-4.3.6"}{
  t.Run(version,func(t *testing.T){
   archive,e:=os.ReadFile(filepath.Join(os.Getenv("MA2530_CORPUS"),version+".tar.gz"));mustOK(t,e)
   for _,nSame:=range []int{6,18,24}{
    p:=newDF86ReplPeers(t,count)
    p.cfg.IfUnchanged=true
    source,e:=url.Parse(p.cfg.Source.Endpoint);mustOK(t,e)
    target,e:=url.Parse(p.cfg.Dest.Endpoint);mustOK(t,e)
    for i:=range count{
     key:=fmt.Sprintf("objects/%03d",i)
     meta:=map[string]string{"name":key}
     _,e=p.src.store.PutObject("source",key,archive,"application/octet-stream",meta);mustOK(t,e)
     if i>=nSame&&i%2==1{continue} // otherwise metadata-only difference
     dstMeta:=meta
     if i>=nSame{dstMeta=map[string]string{"name":"different"}}
     _,e=p.dst.store.PutObject("destination",fmt.Sprintf("replica/%03d",i),archive,"application/octet-stream",dstMeta);mustOK(t,e)
    }
    rows,_,e:=namespaceReplicationObjects(p.cfg);mustOK(t,e)
    if len(rows)!=count{t.Fatal("fixture roster differs")}
    // Capture a full stock oracle outside the timed comparisons.
    oracle:=&nativeReplWindow{objects:rows}
    mustOK(t,planNativeReplWindow(p.cfg,oracle))
    if len(oracle.skipped)!=nSame{t.Fatal("wrong match fraction",len(oracle.skipped),nSame)}
    var correct []string
    for _,d:=range oracle.skipped{correct=append(correct,d.Key)}
    for _,delay:=range []time.Duration{7*time.Millisecond,25*time.Millisecond}{
     for rep:=range 2{
      for j:=range 3{
       arm:=(j+rep)%3
       var responses,wireA,wireB atomic.Int64
       p.mu.Lock()
       p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
        if r.URL.Path!=nativeBatchDescribe{return false}
        rec:=httptest.NewRecorder()
        if r.Host==source.Host{p.src.ServeHTTP(rec,r);wireA.Add(int64(rec.Body.Len()))}else if r.Host==target.Host{p.dst.ServeHTTP(rec,r);wireB.Add(int64(rec.Body.Len()))}else{t.Error("bad host");return false}
        responses.Add(1)
        time.Sleep(delay+time.Duration(int64(rec.Body.Len())*int64(time.Second)/rate))
        for k,x:=range rec.Header(){for _,v:=range x{w.Header().Add(k,v)}}
        w.WriteHeader(rec.Code);w.Write(rec.Body.Bytes())
        return true
       }
       p.mu.Unlock()
       var w *nativeReplWindow
       var missed []string
       start:=time.Now()
       if arm==2{
        w,missed,e=pilotMA2530(p.cfg,rows)
       }else{
        w=&nativeReplWindow{objects:rows}
        e=planNativeReplWindow(p.cfg,w)
        for _,d:=range w.skipped{missed=append(missed,d.Key)}
       }
       ns:=time.Since(start).Nanoseconds()
       mustOK(t,e)
       if !slices.Equal(missed,correct)||!reflect.DeepEqual(w.commits,oracle.commits)||
        !slices.Equal(w.want,oracle.want)||len(w.failures)!=0{
           t.Fatalf("candidate planning differs: %+v %+v",missed,correct)
       }
       want:=int64(2);if arm==2&&nSame<count{want=4}
       if responses.Load()!=want{t.Fatal("unexpected round count",responses.Load(),want)}
       t.Logf("MA2530 lane=%s same=%d delay=%d rep=%d arm=%d ns=%d source=%d dest=%d describes=%d",version,nSame,delay.Milliseconds(),rep,arm,ns,wireA.Load(),wireB.Load(),responses.Load())
      }
     }
    }
   }
  })
 }
}
