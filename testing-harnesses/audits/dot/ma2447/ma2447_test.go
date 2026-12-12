package main
import (
 "fmt"
 "slices"
 "strconv"
 "testing"
 "time"
)
func ma2447Q(v []time.Duration,p int)int64{
 a:=slices.Clone(v);slices.Sort(a);return a[(len(a)*p+99)/100-1].Nanoseconds()
}
func ma2447At(at time.Time){if d:=time.Until(at);d>0{time.Sleep(d)}}
func ma2447Exact(a,b listMultipartUploadsPage)bool{
 return a.truncated==b.truncated&&a.nextKeyMarker==b.nextKeyMarker&&a.nextUploadIDMarker==b.nextUploadIDMarker&&slices.Equal(a.uploads,b.uploads)&&slices.Equal(a.commonPrefixes,b.commonPrefixes)
}
func TestMA2447GroupedScheduledWriter(t *testing.T){
 ma2417Modern.Store(true);defer ma2417Modern.Store(false)
 defer ma2444GroupMode.Store(false)
 for _,f:=range []struct{name string;g,limit int}{{"dense",64,16},{"unique",32768,1000}}{
  for _,interval:=range []int{10,24}{
   t.Run(f.name+"/"+strconv.Itoa(interval),func(t *testing.T){
    s:=ma2417Uploads(0)
    for i:=range 32768{
     id:=fmt.Sprintf("u-%08d",i);k:=fmt.Sprintf("root/%05d/%05d",i%f.g,i)
     if i%9==0{k=fmt.Sprintf("root/%05d-flat",i)}
     s.uploads[id]=&multipartUpload{bucket:"b",key:k,uploadID:id}
    }
    a:=&multipartUpload{bucket:"other",key:"bef",uploadID:"writer"}
    b:=&multipartUpload{bucket:"other",key:"aft",uploadID:"writer"}
    s.uploads["writer"]=a
    ma2444GroupMode.Store(false)
    stock,e:=s.ListMultipartUploads("b","root/","/","","",f.limit);mustOK(t,e)
    ma2444GroupMode.Store(true)
    trial,e:=s.ListMultipartUploads("b","root/","/","","",f.limit);mustOK(t,e)
    if !ma2447Exact(stock,trial){t.Fatal("initial exact response mismatch")}
    for r:=range 4 {for k:=range 2 {
     modern:=(r+k)%2==1
     ma2444GroupMode.Store(modern)
     const nw=480;const nr=36
     acq:=make([]time.Duration,nw);dispatch:=make([]time.Duration,nw);schedule:=make([]time.Duration,nw);rt:=make([]time.Duration,nr)
     start:=time.Now().Add(20*time.Millisecond)
     done:=make(chan struct{})
     go func(){
      defer close(done)
      for j:=range nw {
       at:=start.Add(time.Duration(j)*2*time.Millisecond+time.Millisecond)
       ma2447At(at)
       before:=time.Now();s.mu.Lock();after:=time.Now()
       if j%2==0{s.uploads["writer"]=b}else{s.uploads["writer"]=a}
       s.mu.Unlock()
       acq[j]=after.Sub(before);dispatch[j]=before.Sub(at);schedule[j]=after.Sub(at)
      }
     }()
     exact:=true
     for j:=range nr {
      at:=start.Add(time.Duration(j*interval)*time.Millisecond);ma2447At(at)
      got,e:=s.ListMultipartUploads("b","root/","/","","",f.limit)
      rt[j]=time.Since(at)
      exact=exact&&e==nil&&ma2447Exact(got,stock)
     }
     <-done
     if !exact{t.Fatal("page drift during writer replay")}
     n:=0
     for _,v:=range acq{if v>100*time.Microsecond{n++}}
     t.Logf("MA2447 row lane=%s interval_ms=%d rep=%d bounded=%v acquire_p95=%d acquire_p99=%d long=%d dispatch_p95=%d scheduled_p99=%d list_p95=%d",f.name,interval,r,modern,ma2447Q(acq,95),ma2447Q(acq,99),n,ma2447Q(dispatch,95),ma2447Q(schedule,99),ma2447Q(rt,95))
    }}
   })
  }
 }
}
