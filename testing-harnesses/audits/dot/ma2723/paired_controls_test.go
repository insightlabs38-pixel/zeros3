package main

import (
 "os"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

func TestMA2723TimedControlProcess(t *testing.T) {
 shape,mode:=os.Getenv("MA2723_SHAPE"),os.Getenv("MA2723_MODE")
 if shape==""||mode=="" {t.Skip("subprocess control only")}
 rounds:=384
 if shape=="dense-small"{rounds=12}
 all,sel:=ma2720Input(32768,3,shape)
 var expected RepackResult
 want:=ma2720StockConsolidate(all,slices.Clone(sel),1<<20,8,&expected)
 var f func([]packUsage,[]packUsage,int64,int,*RepackResult)[]packUsage
 switch mode {
 case "stock":f=ma2720StockConsolidate
 case "indices":f=ma2723IndexConsolidate
 case "presized":f=consolidateSmallPacks
 default:t.Fatal("bad control",mode)
 }
 cpu:=func()int64{var u syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&u);e!=nil{t.Fatal(e)};return u.Utime.Nano()+u.Stime.Nano()}
 var res RepackResult
 var got []packUsage
 runtime.GC()
 var a,b runtime.MemStats
 runtime.ReadMemStats(&a)
 startCPU,start:=cpu(),time.Now()
 for i:=0;i<rounds;i++{
  res=RepackResult{}
  got=f(all,slices.Clone(sel),1<<20,8,&res)
 }
 wall,cp:=time.Since(start),cpu()-startCPU
 runtime.ReadMemStats(&b)
 if !slices.Equal(want,got)||expected.ConsolidatedPacks!=res.ConsolidatedPacks||expected.ConsolidatedBytes!=res.ConsolidatedBytes{t.Fatal("report changed")}
 t.Logf("MA2723 PAIR shape=%s mode=%s block=%s n=%d wall_ns=%d cpu_ns=%d allocated=%d",shape,mode,os.Getenv("MA2723_BLOCK"),rounds,wall.Nanoseconds(),cp,b.TotalAlloc-a.TotalAlloc)
}
