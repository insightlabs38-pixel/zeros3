//go:build linux

package main
import(
 "os"
 "path/filepath"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func ma2066CPU(t *testing.T)int64{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{t.Fatal(e)}
 return r.Utime.Nano()+r.Stime.Nano()
}
func TestMA2066PlannerBookkeepingControls(t *testing.T){
 defer ma2051Mode.Store(0)
 root:=os.Getenv("MA2066_STORES")
 modes:=[]int64{0,15,7,23}
 for j,family:=range []string{"curl","nginx"}{
  s,e:=OpenStore(filepath.Join(root,family));if e!=nil{t.Fatal(e)}
  for _,policy:=range []string{"incumbent","alt-layout"}{
   p:=df24NoCache(OptimizePolicy{Discovery:"region",Profile:"archive",
      AuthPolicy:AuthPolicy{Order:"oldest",Candidates:4,MaxBases:2,MaxDepth:1}})
   if policy=="alt-layout"{p.FrameSpan=16<<10;p.FrameProgram=12<<10;p.DeltaCoding=true;p.FrameAltSpan=48<<10;p.FrameAltProgram=32<<10}
   ma2051Mode.Store(0)
   stock:=df24Graph(t,s,p);want,wantN:=df24Sig(stock),stock.encs
   for rep:=range 5{
    for i:=range modes{
     mode:=modes[(i+rep+j)%len(modes)]
     ma2051Mode.Store(mode)
     runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
     cpu0:=ma2066CPU(t);now:=time.Now()
     g:=df24Graph(t,s,p)
     cpu,wall:=ma2066CPU(t)-cpu0,time.Since(now)
     runtime.ReadMemStats(&b)
     sig:=df24Sig(g)
     if sig!=want||g.encs!=wantN||g.encs==0{t.Fatal("same graph and encoder work required")}
     t.Logf("MA2066 row family=%s policy=%s pair=%d mode=%d sig=%x encodes=%d cpu=%d wall=%d alloc=%d",family,policy,rep,mode,sig,g.encs,cpu,wall.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
    }
   }
  }
  if e=s.Close();e!=nil{t.Fatal(e)}
 }
}
