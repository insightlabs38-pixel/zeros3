package main
import("bytes";"compress/gzip";"fmt";"io";"net/http";"net/http/httptest";"os";"path/filepath";"runtime";"slices";"strconv";"sync";"sync/atomic";"syscall";"testing";"time")
func ma1590CPU(t *testing.T)int64{var u syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func TestMA1590SignedInflateScratch(t *testing.T){
 defer func(){ma1588Split=false}()
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 root:=os.Getenv("MA1590_WORKSPACE")
 for _,file:=range []string{"curl-8.14.1.tar.gz","nginx-1.28.0.tar.gz"}{
  z,e:=os.Open(filepath.Join(root,"lr430/inputs",file));mustOK(t,e)
  gz,e:=gzip.NewReader(z);mustOK(t,e)
  body,e:=io.ReadAll(io.LimitReader(gz,6<<20));mustOK(t,e);mustOK(t,gz.Close());mustOK(t,z.Close())
  if len(body)<4<<20{t.Fatal("truncated archive")}
  dir:=t.TempDir()
  s,e:=OpenStore(dir);mustOK(t,e)
  data:=map[string][]byte{}
  small,large:=[]string{},[]string{}
  for i:=range 32{
   off:=(i*141931+29001)%(len(body)-(132<<10))
   k:="small-"+strconv.Itoa(i);small=append(small,k);data[k]=body[off:off+2048+i*157]
   if i<16{k="large-"+strconv.Itoa(i);large=append(large,k);data[k]=body[off:off+(132<<10)]}
  }
  b5PutAll(t,s,data);mustOK(t,s.Close())
  _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierWarm,All:true,Apply:true});mustOK(t,e)
  b5Repack(t,dir,repackOptions{Tier:"warm"})
  for _,lane:=range []struct{name string;keys []string;whole bool}{
   {"small",small,true},{"large",large,true},{"mixed",append(append([]string{},small...),large...),false},
  }{
   for pair:=range 5{for a:=range 2{
    arm:=(pair+a)%2;ma1588Split=arm==1
  s,e=OpenStore(dir);mustOK(t,e)
  var left atomic.Int64
  s.packTrace=&packTrace{OnRecord:func(_ *[32]byte,_ int32,_ int64,_ uint32,_ uint32,_ byte,_,d int64){if d>0{left.Add(1)}}}
  handler,signer:=newTestServerAndSignerFor(t,s)

    runtime.GC();runtime.GC()
    var mem0,mem1 runtime.MemStats;runtime.ReadMemStats(&mem0)
    before,cs,ds:=ma1590BaseNew.Load(),ma1590CoreNew.Load(),ma1590PadNew.Load()
    reads0:=left.Load()
    now,cpu:=time.Now(),ma1590CPU(t)
    lat:=make([]int64,160)
    var wg sync.WaitGroup
    var failed atomic.Int64
    for client:=range 4{
     wg.Go(func(){
      for i:=range 40{
       k:=lane.keys[(i*17+client*11)%len(lane.keys)]
       want:=data[k]
       uri:="/b/"+k
       req:=httptest.NewRequest(http.MethodGet,uri,nil)
       status:=http.StatusOK
       if !lane.whole && len(want)>4096 && i%3!=0 {
        lo:=(i*1993+client*131)%(len(want)-4096)
        req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",lo,lo+4095))
        want=want[lo:lo+4096];status=http.StatusPartialContent
       }
       signTestRequest(t,req,signer,uri,"",nil,time.Now(),nil)
       got:=httptest.NewRecorder();t0:=time.Now()
       handler.ServeHTTP(got,req)
       lat[40*client+i]=time.Since(t0).Nanoseconds()
       if got.Code!=status||!bytes.Equal(got.Body.Bytes(),want){failed.Add(1)}
      }
     })
    }
    wg.Wait();w,c:=time.Since(now).Nanoseconds(),ma1590CPU(t)-cpu
    runtime.ReadMemStats(&mem1)
    if failed.Load()!=0{t.Fatal("signed responses were not exact",file,lane.name,failed.Load())}
    slices.Sort(lat)
    if left.Load()==reads0 {t.Fatal("pack decoder path absent",file,lane.name)}
    nb,nc,nd:=ma1590BaseNew.Load()-before,ma1590CoreNew.Load()-cs,ma1590PadNew.Load()-ds
    if arm==0&&nb==0||arm==1&&nc==0{t.Fatal("cold allocation not exercised",file,lane.name,arm)}
    t.Logf("MA1590 exact file=%s lane=%s pair=%d arm=%d signed=%d calls=%d new_base=%d new_core=%d new_pad=%d alloc=%d cpu_ns=%d wall_ns=%d p95_ns=%d",file,lane.name,pair,arm,len(lat),left.Load()-reads0,nb,nc,nd,mem1.TotalAlloc-mem0.TotalAlloc,c,w,lat[151])
    mustOK(t,s.Close())
   }}
  }
 }
}
