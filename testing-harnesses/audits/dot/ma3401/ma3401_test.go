package main

import (
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "runtime/pprof"
 "testing"
 "time"
)

func TestMA3401ProfileReplay(t *testing.T){
 useProductionLayout(t)
 profdir:=os.Getenv("MA3401_PROFILES")
 if profdir==""{t.Fatal("missing profile workspace")}
 for _,lane:=range []struct{label string;every int}{{"dense",1},{"sparse",8}}{
   t.Run(lane.label,func(t *testing.T){
     d:=t.TempDir()
     s,e:=OpenStore(d);mustOK(t,e)
     mustOK(t,s.CreateBucket("b"))
     count:=1536
     for j:=0;j<12;j++{
      for i:=0;i<count;i++{
        _,e:=s.PutObject("b",fmt.Sprintf("k/%05d",i),[]byte(fmt.Sprintf("prefix-%d-%d",j,i)),"text/plain",nil);mustOK(t,e)
      }
     }
     mustOK(t,s.nsConsolidate(true))
     start,_:=df104Published(s)
     for i:=0;i<count;i+=lane.every{
        _,e:=s.PutObject("b",fmt.Sprintf("k/%05d",i),[]byte(fmt.Sprintf("suffix-%d",i)),"text/plain",nil);mustOK(t,e)
     }
     publishEnd:=s.journal.end.Load()
     want:=nsDump(t,s)
     mustOK(t,s.Close())
     // Verify exact output outside sampling to avoid attributing oracle work
     // to reopen. Iterations reopen the same immutable published state.
     check,e:=OpenStoreShared(d);mustOK(t,e)
     if got:=nsDump(t,check);got!=want{t.Fatal("warm exact control differs")}
     mustOK(t,check.Close())
     output,e:=os.Create(filepath.Join(profdir,lane.label+".pprof"));mustOK(t,e)
     runtime.GC()
     var before,after runtime.MemStats
     runtime.ReadMemStats(&before)
     mustOK(t,pprof.StartCPUProfile(output))
     started:=time.Now()
     var opens int
     for time.Since(started)<2600*time.Millisecond {
       reader,e:=OpenStoreShared(d);mustOK(t,e)
       e1,sz:=df104Published(reader)
       if e1!=start||sz<=0{t.Fatalf("checkpoint not adopted: %d",e1)}
       mustOK(t,reader.Close())
       opens++
     }
     elapsed:=time.Since(started)
     runtime.ReadMemStats(&after)
     pprof.StopCPUProfile()
     mustOK(t,output.Close())
     if opens<6{t.Fatalf("insufficient replay samples: %d",opens)}
     t.Logf("MA3401 exact lane=%s keys=%d opens=%d prefix=%d suffix=%d ns=%d allocB=%d",
       lane.label,count,opens,start,publishEnd-start,elapsed.Nanoseconds(),after.TotalAlloc-before.TotalAlloc)
   })
 }
}
