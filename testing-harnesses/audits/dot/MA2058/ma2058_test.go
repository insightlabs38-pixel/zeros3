//go:build linux

package main

import (
 "os"
 "path/filepath"
 "runtime"
 "syscall"
 "testing"
 "time"
)

func ma2058CPU(t *testing.T)int64{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{t.Fatal(e)}
 return r.Utime.Nano()+r.Stime.Nano()
}
func TestMA2058PlannerGraph(t *testing.T){
 root,role:=os.Getenv("MA2058_ROOT"),os.Getenv("MA2058_ROLE")
 if root==""||(role!="stock"&&role!="candidate"){t.Fatal("dedicated archive seeded stores and arm needed")}
 for _,family:=range []string{"curl","nginx"}{
  s,e:=OpenStore(filepath.Join(root,family));if e!=nil{t.Fatal(e)}
  for _,mode:=range []string{"incumbent","windowdict","alt-layout"}{
   p:=df24NoCache(OptimizePolicy{Discovery:"region",Profile:"archive",
      AuthPolicy:AuthPolicy{Order:"oldest",Candidates:4,MaxBases:2,MaxDepth:1}})
   switch mode{
   case "windowdict":p.FrameSpan=16<<10;p.FrameProgram=12<<10;p.DeltaCoding=true;p.DeltaDictWindow=true
   case "alt-layout":p.FrameSpan=16<<10;p.FrameProgram=12<<10;p.DeltaCoding=true;p.FrameAltSpan=48<<10;p.FrameAltProgram=32<<10
   }
   runtime.GC()
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a)
   c:=ma2058CPU(t);start:=time.Now()
   g:=df24Graph(t,s,p)
   cpu:=ma2058CPU(t)-c;wall:=time.Since(start)
   runtime.ReadMemStats(&b)
   if g.encs==0||g.disc.Features==0{t.Fatal("optimizer did no real work",family,mode)}
   t.Logf("MA2058 row family=%s mode=%s role=%s graph=%x features=%d encodes=%d cpu=%d wall=%d alloc=%d",family,mode,role,df24Sig(g),g.disc.Features,g.encs,cpu,wall.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
  }
  if e:=s.Close();e!=nil{t.Fatal(e)}
 }
}
