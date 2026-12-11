package progress

import(
 "bytes"
 "fmt"
 "runtime"
 "io"
 "sync"
 "sync/atomic"
 "testing"
)

type progressSink struct {
 mu sync.Mutex
 total int64
 atom atomic.Int64
}
type remoteLike struct {r *bytes.Reader; maximum int}
func (r *remoteLike) Read(p []byte)(int,error){return r.r.Read(p[:min(len(p),r.maximum)])}
type meter struct{r *remoteLike; sink *progressSink; accumulated, mark int64; useMutex bool}
func (m *meter) flush(){
 if m.accumulated==0{return}
 if m.useMutex{
  m.sink.mu.Lock();m.sink.total+=m.accumulated;m.sink.mu.Unlock()
 }else{m.sink.atom.Add(m.accumulated)}
 m.accumulated=0
}
func (m *meter) Read(p []byte)(int,error){
 n,e:=m.r.Read(p)
 m.accumulated+=int64(n)
 if m.accumulated>=m.mark{m.flush()}
 return n,e
}

func TestExactAccounting(t *testing.T){
 for _,width:=range []int{16<<10,4096<<10,6153<<10}{
  p:=bytes.Repeat([]byte("valid-range/"),width/12+1)[:width]
  for _,step:=range []int64{64<<10,256<<10,1<<20}{
   for _,mu:=range []bool{true,false}{
    r:=remoteLike{bytes.NewReader(p),13579}
    var s progressSink
    m:=meter{r:&r,sink:&s,mark:step,useMutex:mu}
    q:=make([]byte,width)
    got,e:=io.ReadFull(&m,q)
    m.flush()
    if e!=nil||got!=width||!bytes.Equal(p,q)||s.total+s.atom.Load()!=int64(width){
     t.Fatal("exact read/credit differs",width,step,mu,got,e)
    }
   }
  }
 }
}

func BenchmarkProgressOverhead(b *testing.B){
 for _,tag:=range []string{"16K","4M"}{
  w:=16<<10;if tag=="4M"{w=4<<20}
  p:=make([]byte,w)
  modes:=[]string{"stock","mu256K","atomic256K","mu1M","atomic1M"}
  for pair:=range 3{for j:=range modes{
   mode:=modes[(j+pair*2)%len(modes)]
   b.Run(fmt.Sprintf("%s/%d/%s",tag,pair,mode),func(b *testing.B){
    b.StopTimer()
    b.ReportAllocs()
    b.SetBytes(int64(w))
    var sink progressSink
    b.SetParallelism(4)
    var alloc atomic.Uint32
    type task struct{src remoteLike;out []byte; m meter}
    tasks:=make([]task,runtime.GOMAXPROCS(0)*4)
    mark:=int64(256<<10)
    if mode=="mu1M"||mode=="atomic1M"{mark=1<<20}
    for i:=range tasks{
     t:=&tasks[i]
     t.src=remoteLike{bytes.NewReader(p),32<<10}
     t.out=make([]byte,w)
     for pos:=0;pos<w;pos+=4096{t.out[pos]=byte(i+1)}
     t.m=meter{r:&t.src,sink:&sink,mark:mark,useMutex:mode=="mu256K"||mode=="mu1M"}
    }
    b.StartTimer()
    b.RunParallel(func(pb *testing.PB){
     t:=&tasks[alloc.Add(1)-1]
     src,out,m:=&t.src,t.out,&t.m
     for pb.Next(){
      src.r.Reset(p)
      var e error
      if mode=="stock"||w<256<<10{_,e=io.ReadFull(src,out)}else{
       _,e=io.ReadFull(m,out);m.flush()
      }
      if e!=nil{b.Error(e);return}
     }
    })
   })
  }}
 }
}
