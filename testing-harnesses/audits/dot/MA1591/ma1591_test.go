package main
import("bytes";"compress/flate";"compress/gzip";"io";"os";"path/filepath";"runtime";"syscall";"testing";"time";"unsafe")
type ma1588Case struct{ want,src,dict []byte }
func ma1588CPU(t *testing.T)int64{var u syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func TestMA1591PadSizing(t *testing.T){
 defer func(){ma1588Split,ma1591Adaptive=false,false}()
 root:=os.Getenv("MA1591_WORKSPACE")
 for _,file:=range []string{"libpng-1.6.51.tar.gz","jq-1.8.1.tar.gz"}{
  f,e:=os.Open(filepath.Join(root,"lr442/inputs",file));mustOK(t,e)
  gz,e:=gzip.NewReader(f);mustOK(t,e)
  body,e:=io.ReadAll(io.LimitReader(gz,2<<20));mustOK(t,e);mustOK(t,gz.Close());mustOK(t,f.Close())
  if len(body)<1<<20{t.Fatal("release is truncated")}
  for _,cl:=range []struct{name string;ns []int}{
   {"tiny",[]int{121,389,1024,2048}},
   {"wide-small",[]int{121,2048,4096,8192}},
   {"large",[]int{16384,32768,65536,131072}},
   {"mixed",[]int{2048,8192,16384,131072}},
  }{
   var cases []ma1588Case
   for i:=range 4{for _,n:=range cl.ns{
    lo:=65536+i*230171+n*3
    want:=body[lo:lo+n];var d []byte
    if i%2!=0{d=body[lo-32768:lo]}
    var enc bytes.Buffer
    w,e:=flate.NewWriterDict(&enc,6,d);mustOK(t,e)
    _,e=w.Write(want);mustOK(t,e);mustOK(t,w.Close())
    cases=append(cases,ma1588Case{want,enc.Bytes(),d})
   }}
   buf:=make([]byte,131072)
   decode:=func(){
    for _,c:=range cases{
     out:=buf[:len(c.want)]
     mustOK(t,inflateExact(out,c.src,c.dict))
     if !bytes.Equal(out,c.want){t.Fatal("valid input decoded differently",file,cl.name,len(c.want))}
    }
   }
   for pair:=range 6{for a:=range 3{
    arm:=(pair+a)%3
    ma1588Split,ma1591Adaptive=arm==1,arm==2
    // Two GCs clear old pool victim objects. A cold iteration then
    // takes one state (and, on small records, its optional scratch).
    runtime.GC();runtime.GC()
    var m0,m1 runtime.MemStats
    runtime.ReadMemStats(&m0);decode();runtime.ReadMemStats(&m1)
    cold:=m1.TotalAlloc-m0.TotalAlloc
    st,c:=time.Now(),ma1588CPU(t);before:=m1
    for range 40{decode()}
    wall,cpu:=time.Since(st).Nanoseconds(),ma1588CPU(t)-c
    runtime.ReadMemStats(&m1)
    t.Logf("MA1591 exact corpus=%s lane=%s pair=%d arm=%d streams=%d cold_alloc=%d warm_alloc=%d cpu_ns=%d wall_ns=%d baseline_state=%d core=%d padding=%d",file,cl.name,pair,arm,len(cases)*41,cold,m1.TotalAlloc-before.TotalAlloc,cpu,wall,unsafe.Sizeof(infState{}),unsafe.Sizeof(ma1588Core{}),unsafe.Sizeof(ma1588Pads{}))
   }}
  }
 }
}
