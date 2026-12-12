package main
import (
 "fmt"
 "math/rand"
 "testing"
 "time"
)
func ma2448Samples(r *rand.Rand,n int,horizon time.Duration)[]time.Duration{
 f:=make([]float64,n)
 var total float64
 for i:=range n {total+=r.ExpFloat64();f[i]=total}
 t:=make([]time.Duration,n)
 for i,x:=range f{t[i]=time.Duration(float64(horizon)*(x/total))}
 return t
}
func TestMA2448RandomizedGroupedPressure(t *testing.T){
 ma2417Modern.Store(true);defer ma2417Modern.Store(false)
 defer ma2444GroupMode.Store(false)
 for n,f:=range []struct{name string;g,limit int}{{"dense",64,16},{"unique",32768,1000}}{
  t.Run(f.name,func(t *testing.T){
   s:=ma2417Uploads(0)
   for i:=range 32768 {
    id:=fmt.Sprintf("id-%06d",i);k:=fmt.Sprintf("root/%05d/%05d",i%f.g,i)
    if i%9==0{k=fmt.Sprintf("root/%05d-flat",i)}
    s.uploads[id]=&multipartUpload{bucket:"b",key:k,uploadID:id}
   }
   a:=&multipartUpload{bucket:"other",key:"a",uploadID:"writer"}
   b:=&multipartUpload{bucket:"other",key:"b",uploadID:"writer"}
   s.uploads["writer"]=a
   ma2444GroupMode.Store(false)
   w,e:=s.ListMultipartUploads("b","root/","/","","",f.limit);mustOK(t,e)
   for rep:=range 5 {
    r:=rand.New(rand.NewSource(int64(2448+n*100+rep)))
    reads:=ma2448Samples(r,43,870*time.Millisecond)
    writes:=ma2448Samples(r,520,910*time.Millisecond)
    for mr:=range 2 {
     modern:=(rep+mr)%2==1
     ma2444GroupMode.Store(modern)
     aqs:=make([]time.Duration,len(writes));ds:=make([]time.Duration,len(writes));ts:=make([]time.Duration,len(writes))
     ls:=make([]time.Duration,len(reads));hs:=make([]time.Duration,len(reads))
     begin:=time.Now().Add(20*time.Millisecond)
     done:=make(chan struct{})
     go func(){
      defer close(done)
      for i,d:=range writes {
       at:=begin.Add(d);ma2447At(at)
       x:=time.Now();s.mu.Lock();y:=time.Now()
       if i%2==0{s.uploads["writer"]=b}else{s.uploads["writer"]=a}
       s.mu.Unlock()
       aqs[i]=y.Sub(x);ds[i]=x.Sub(at);ts[i]=y.Sub(at)
      }
     }()
     exact:=true
     for i,d:=range reads{
      at:=begin.Add(d);ma2447At(at)
      out,e:=s.ListMultipartUploads("b","root/","/","","",f.limit)
      ls[i]=time.Since(at);hs[i]=time.Duration(ma2448Hold.Load())
      exact=exact&&hs[i]>0&&e==nil&&ma2447Exact(w,out)
     }
     <-done
     if !exact{t.Fatal("held phase or exact page mismatch")}
     slow:=0
     for _,v:=range aqs{if v>100*time.Microsecond{slow++}}
     t.Logf("MA2448 row lane=%s rep=%d bounded=%v hold_p50=%d hold_p95=%d acquire_p95=%d acquire_p99=%d dispatch_p95=%d scheduled_p99=%d list_p95=%d long=%d",
      f.name,rep,modern,ma2447Q(hs,50),ma2447Q(hs,95),ma2447Q(aqs,95),ma2447Q(aqs,99),ma2447Q(ds,95),ma2447Q(ts,99),ma2447Q(ls,95),slow)
    }
   }
  })
 }
}
