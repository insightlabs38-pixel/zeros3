package main

import (
 "bytes"
 "context"
 "fmt"
 "math"
 "net/http"
 "net/http/httptest"
 "sort"
 "strconv"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)

func TestMA1541TransferProgressVisibility(t *testing.T){
 data:=b4Body(1541,32<<20)
 for _,spec:=range []struct{name string; long int; rate int; throttle bool}{
  {"mixed",32<<20,22<<20,false},{"small-only",0,18<<20,false},{"mixed-retry",32<<20,22<<20,true},
 }{
  t.Run(spec.name,func(t *testing.T){
   type event struct{at time.Duration;n int}
   times:=func(xs []event) int {total:=0;for _,x:=range xs{total+=x.n};return total}
   recs:=make([][]event,3)
   start:=time.Now()
   var mu, pacing sync.Mutex
   var hit atomic.Bool
   next:=time.Time{}
   insert:=func(k,n int){at:=time.Since(start);mu.Lock();recs[k]=append(recs[k],event{at,n});mu.Unlock()}
   ma1541Progress=func(n int64){insert(2,int(n))}
   defer func(){ma1541Progress=nil}()
   server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    var lo,hi int
    n,e:=fmt.Sscanf(r.Header.Get("Range"),"bytes=%d-%d",&lo,&hi)
    if n!=2||e!=nil||lo<0||hi<lo||hi>=len(data)||r.Header.Get("Authorization")==""{
     http.Error(w,"expected signed known range",400);return
    }
    time.Sleep(15*time.Millisecond)
    if spec.throttle && hi-lo+1==spec.long && !hit.Swap(true) {
     http.Error(w,"ordinary endpoint throttle",http.StatusTooManyRequests)
     return
    }
    w.Header().Set("Content-Range",fmt.Sprintf("bytes %d-%d/%d",lo,hi,len(data)))
    w.Header().Set("Content-Length",strconv.Itoa(hi-lo+1))
    w.WriteHeader(http.StatusPartialContent)
    for i:=lo;i<=hi;{
     j:=min(i+64<<10,hi+1)
     pacing.Lock()
     now:=time.Now()
     if next.Before(now){next=now}
     next=next.Add(time.Duration(int64(j-i)*int64(time.Second)/int64(spec.rate)))
     due:=next
     pacing.Unlock()
     if wait:=time.Until(due);wait>0{time.Sleep(wait)}
     n,e:=w.Write(data[i:j]);if e!=nil{return}
     insert(0,n);i=j
    }
   }))
   defer server.Close()
   rs:=newRemoteStore(remoteConfig{Endpoint:server.URL,Bucket:"range-audit",Prefix:"ma1541",StoreID:"visibility",Region:"us-east-1"})
   defer rs.close()
   rs.creds=Credentials{AccessKeyID:"LocalVisibilityAccessKey",SecretAccessKey:"LocalVisibilityTestSecret"}
   copyRange:=func(off,n int)error{
    got:=make([]byte,n)
    e:=rs.getInto(context.Background(),"packs/valid-visibility",int64(len(data)),int64(off),[][]byte{got},nil)
    if e!=nil{return e}
    if !bytes.Equal(got,data[off:off+n]){return fmt.Errorf("remote bytes differ at %d/%d",off,n)}
    insert(1,n)
    return nil
   }
   errs:=make(chan error,4)
   total:=spec.long
   if spec.long>0{go func(){errs<-copyRange(0,spec.long)}()}else{errs<-nil}
   for g:=range 3{
    go func(g int){
     for i:=range 20{
      n:=(16+16*i%48)<<10
      if e:=copyRange((g*31+i*3)*(96<<10),n);e!=nil{errs<-e;return}
     }
     errs<-nil
    }(g)
   }
   for range 4 {mustOK(t,<-errs)}
   server.Close() // Join response handlers before binning recorded writes.
   for i:=range 20{total+=3*((16+16*i%48)<<10)}
   if spec.throttle&&rs.stats.Retries.Load()!=1 {t.Fatal("retry lane did not exercise one throttle")}
   for k,x:=range recs{if times(x)!=total{t.Fatalf("accounting %d: %d != %d",k,times(x),total)}}
   const width=250*time.Millisecond
   bins:=make([]map[int]int,3)
   for k:=range recs{
    bins[k]=make(map[int]int)
    for _,x:=range recs[k]{bins[k][int(x.at/width)]+=x.n}
   }
   report:=func(k int)(float64,float64){
    var err []float64
    for i,n:=range bins[0]{
     // Elide an underfilled final bin independently of the client arm.
     if n<1<<20{continue}
     err=append(err,math.Abs(float64(bins[k][i]-n)/float64(n)))
    }
    if len(err)==0{return 0,0}
    sort.Float64s(err)
    return err[(len(err)-1)/2],err[(len(err)-1)*95/100]
   }
   for mode:=1;mode<=2;mode++{p50,p95:=report(mode)
    t.Logf("MA1541 exact fixture=%s mode=%d total=%d pulses=%d median_abs=%.4f p95_abs=%.4f",spec.name,mode,total,len(recs[mode]),p50,p95)
   }
  })
 }
}
