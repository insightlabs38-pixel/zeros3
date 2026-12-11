package main

import(
 "bytes"
 "context"
 "fmt"
 "net/http"
 "net/http/httptest"
 "sort"
 "strconv"
 "sync"
 "testing"
 "time"
)

func TestMA1542RemoteEstimatorProjection(t *testing.T){
 data:=b4Body(1542,12<<20)
 const remotePageAligned1542=327680
 defer func(){ma1542Periodic=false}()
 type req struct{id int; at time.Duration; low,n int; small bool}
 type res struct{q req; done time.Duration; err error}
 for _,trace:=range []struct{name string; rtt time.Duration; rate int; stagger bool}{
  {"fast-burst",10*time.Millisecond,150<<20,false},
  {"metered-stagger",40*time.Millisecond,35<<20,true},
 }{
  t.Run(trace.name,func(t *testing.T){
   var requests []req
   var expected int64
   for i:=range 16{
    at:=time.Duration(0)
    if trace.stagger{at=time.Duration(i)*13*time.Millisecond}
    n:=(1+i%4)<<20
    requests=append(requests,req{len(requests),at,i*remotePageAligned1542,n,false});expected+=int64(n)
   }
   for i:=range 72{
    n:=(16+i%3*16)<<10
    at:=time.Duration(i)*5*time.Millisecond+5*time.Millisecond
    if trace.stagger{at=time.Duration(i/5)*20*time.Millisecond+time.Duration(i%5)*time.Millisecond}
    requests=append(requests,req{len(requests),at,2*int(remotePageBytes)*i,n,true});expected+=int64(n)
   }
   sort.SliceStable(requests,func(i,j int)bool{return requests[i].at<requests[j].at})
   for pair:=range 3{for phase:=range 2{
    arm:=(pair+phase)%2
    ma1542Periodic=arm==1
    var mu sync.Mutex
    next:=time.Time{}
    endpoint:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
     var lo,hi int
     n,e:=fmt.Sscanf(r.Header.Get("Range"),"bytes=%d-%d",&lo,&hi)
     if n!=2||e!=nil||lo<0||hi<lo||hi>=len(data)||r.Header.Get("Authorization")==""{
      http.Error(w,"expected signed in-bounds range",400);return
     }
     time.Sleep(trace.rtt)
     w.Header().Set("Content-Range",fmt.Sprintf("bytes %d-%d/%d",lo,hi,len(data)))
     w.Header().Set("Content-Length",strconv.Itoa(hi-lo+1))
     w.WriteHeader(http.StatusPartialContent)
     for at:=lo;at<=hi; {
      end:=min(at+128<<10,hi+1)
      mu.Lock()
      now:=time.Now()
      if next.Before(now){next=now}
      next=next.Add(time.Duration(int64(end-at)*int64(time.Second)/int64(trace.rate)))
      due:=next
      mu.Unlock()
      if wait:=time.Until(due);wait>0{time.Sleep(wait)}
      if _,e:=w.Write(data[at:end]);e!=nil{return}
      at=end
     }
    }))
    rs:=newRemoteStore(remoteConfig{Endpoint:endpoint.URL,Bucket:"range-audit",Prefix:"ma1542",StoreID:"native-loopback",Region:"us-east-1"})
    rs.creds=Credentials{AccessKeyID:"LocalRangeAuditAccessKey",SecretAccessKey:"LocalRangeAuditSecretKeyOnlyForBench"}
    out:=make(chan res,remoteFanout)
    var pending []req
    var lat []float64
    idx,done,inflight,peak,bulk:=0,0,0,0,0
    activeBytes:=0
    start:=time.Now()
    record:=func(r res){
     mustOK(t,r.err)
     if r.q.small{lat=append(lat,float64(r.done-r.q.at)/float64(time.Millisecond))}else{bulk--}
     done++;inflight--;activeBytes-=r.q.n
    }
    for done<len(requests) {
     for idx<len(requests)&&requests[idx].at<=time.Since(start){
      pending=append(pending,requests[idx]);idx++
     }
     for len(pending)>0&&inflight<remoteFanout{
      q:=pending[0];pending=pending[1:]
      inflight++
      activeBytes+=q.n;peak=max(peak,activeBytes)
      if !q.small{bulk++}
      go func(q req){
       got:=make([]byte,q.n)
       e:=rs.readAtCtx(context.Background(),fmt.Sprintf("packs/valid-audit-%d",q.id),int64(len(data)),got,int64(q.low),true)
       now:=time.Since(start)
       if e==nil&&!bytes.Equal(got,data[q.low:q.low+q.n]){e=fmt.Errorf("range %d+%d differs",q.low,q.n)}
       out<-res{q,now,e}
      }(q)
     }
     if idx==len(requests){
      record(<-out)
     }else{
      pause:=time.NewTimer(max(0,requests[idx].at-time.Since(start)))
      select{case r:=<-out:record(r);case <-pause.C:}
      pause.Stop()
     }
    }
    wall:=time.Since(start)
    sort.Float64s(lat)
    if done!=len(requests)||len(lat)!=72||rs.stats.Gets.Load()<int64(len(requests))||
       rs.stats.GetBytes.Load()!=expected||bulk!=0{t.Fatal("mismatched GET counts",done,rs.snapshot())}
    t.Logf("MA1542 exact fixture=%s pair=%d arm=%d gets=%d bytes=%d wall_ms=%.3f small_p95_ms=%.3f peak_requested=%d samples=%d bw_mbps=%.2f",
     trace.name,pair,arm,rs.stats.Gets.Load(),rs.stats.GetBytes.Load(),float64(wall)/float64(time.Millisecond),
     lat[(len(lat)-1)*95/100],peak,rs.link.ma1542Samples,rs.snapshot().LinkMBps)
    rs.close();endpoint.Close()
   }}
  })
 }
}
