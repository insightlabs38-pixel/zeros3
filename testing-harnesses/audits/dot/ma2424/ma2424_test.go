package main

import (
 "slices"
 "testing"
 "time"
)

func ma2424Q(v []time.Duration, p int)int64{
 a:=slices.Clone(v);slices.Sort(a);return a[(len(a)*p+99)/100-1].Nanoseconds()
}
func ma2424At(t time.Time){ if d:=time.Until(t);d>0{time.Sleep(d)} }

func TestMA2424MultipartStatsWriterWait(t *testing.T){
 for _,lane:=range []struct{name string;n,p int;scope statsScope}{{"wide-all",128,1024,statsScope{bucket:"bucket01",prefix:""}},{"narrow-exact",16384,2,statsScope{bucket:"bucket01",key:"prefix1/key-00000001"}}}{
  t.Run(lane.name,func(t *testing.T){
   s:=ma2421Store(lane.n,lane.p)
   // For this wide lane, make all the seeded wide uploads match while the
   // writer is explicitly outside the scope to keep count and size invariant.
   if lane.name=="wide-all"{for _,u:=range s.uploads{u.bucket="bucket01"}}
   before:=&multipartUpload{bucket:"outside",key:"before",uploadID:"writer"}
   after:=&multipartUpload{bucket:"outside",key:"after",uploadID:"writer"}
   s.uploads["writer"]=before
   wantN,wantZ,_:=ma2421Compare(s,lane.scope,"stock")
   for r:=range 4{
    for i:=range 2{
     mode:=[]string{"stock","hybrid"}[(r+i)%2]
     const reads=60
     const writes=615
     hold:=make([]time.Duration,reads)
     list:=make([]time.Duration,reads)
     acquisition:=make([]time.Duration,writes)
     dispatch:=make([]time.Duration,writes)
     scheduled:=make([]time.Duration,writes)
     start:=time.Now().Add(20*time.Millisecond)
     done:=make(chan struct{})
     go func(){
      defer close(done)
      for j:=range writes{
       at:=start.Add(time.Duration(j)*2*time.Millisecond+time.Millisecond)
       ma2424At(at)
       b:=time.Now()
       s.mu.Lock()
       c:=time.Now()
       if j%2==0{s.uploads["writer"]=after}else{s.uploads["writer"]=before}
       s.mu.Unlock()
       acquisition[j]=c.Sub(b);dispatch[j]=b.Sub(at);scheduled[j]=c.Sub(at)
      }
     }()
     exact:=true
     for j:=range reads{
      at:=start.Add(time.Duration(j)*20*time.Millisecond)
      ma2424At(at)
      n,z,h:=ma2421Compare(s,lane.scope,mode)
      list[j],hold[j]=time.Since(at),h
      exact=exact&&n==wantN&&z==wantZ
     }
     <-done
     if !exact{t.Fatal("scoped totals changed",lane.name,mode)}
     slow:=0
     for _,d:=range acquisition{if d>100*time.Microsecond{slow++}}
     t.Logf("MA2424 row lane=%s rep=%d mode=%s acquire_p95=%d acquire_p99=%d dispatch_p95=%d scheduled_p99=%d large=%d stats_p95=%d hold_p95=%d",
       lane.name,r,mode,ma2424Q(acquisition,95),ma2424Q(acquisition,99),ma2424Q(dispatch,95),ma2424Q(scheduled,99),slow,ma2424Q(list,95),ma2424Q(hold,95))
    }
   }
  })
 }
}

