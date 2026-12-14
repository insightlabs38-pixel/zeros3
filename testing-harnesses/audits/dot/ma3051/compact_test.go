package main

import (
 "bytes"
 "compress/gzip"
 "io"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "syscall"
 "testing"
 "time"
)

func ma3051CPU()int64{var r syscall.Rusage;if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{panic("rusage")};return r.Utime.Nano()+r.Stime.Nano()}
func ma3051Load(t *testing.T,path string,gzipped bool)[]byte{
 t.Helper()
 f,e:=os.Open(path);if e!=nil{t.Fatal(e)};defer f.Close()
 var r io.Reader=f
 if gzipped{z,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer z.Close();r=z}
 b,e:=io.ReadAll(io.LimitReader(r,600<<10));if e!=nil||len(b)!=600<<10{t.Fatalf("input %q bytes=%d %v",path,len(b),e)}
 return b
}
var ma3051Kept *dwDcoreIndex

func TestMA3051Boundaries(t *testing.T){
 ma3051SixBytes=true;defer func(){ma3051SixBytes=false}()
 xx:=dwDcoreIndex{table6:make([]byte,18)}
 xx.setTableCell(1,0xfedcba,0xffffff)
 if xx.tableCell(1)!=(0xfedcba<<dwDcore_posBits|0xffffff)||xx.tableCell(0)!=0||xx.tableCell(2)!=0{t.Fatal("cells adjacent to max offset")}
 small:=bytes.Repeat([]byte{8,9,10},1<<15)
 wide,e:=dwDcoreBuildIndex([][]byte{small},dwDcoreDefaultParams())
 if e!=nil||len(wide.table)==0||len(wide.table6)!=0{t.Fatalf("small should not compact: %v",e)}
 buf:=make([]uint64,1<<21)
 keep:=&buf[0]
 big:=bytes.Repeat([]byte{12,13,14},184320)
 wide,e=dwDcoreBuildIndexInto([][]byte{big},dwDcoreDefaultParams(),&buf)
 if e!=nil||wide.table6!=nil||len(wide.table)==0||&wide.table[0]!=keep{t.Fatalf("pool should remain wide: %v",e)}
 t.Log("MA3051 exact offsets and wide fallback controls=3")
}
func TestMA3051ReleaseCellsAndMatches(t *testing.T){
 defer func(){ma3051SixBytes=false}()
 rows:=0
 for _,pair:=range [][2]string{{"libarchive-3.8.7.tar.gz","libarchive-3.8.8.tar.gz"},{"libarchive-3.8.8.tar.gz","libarchive-3.8.9.tar.gz"}} {
  for _,g:=range []bool{true,false}{
   dir:=os.Getenv("MA2777_ARCHIVES")
   base,target:=ma3051Load(t,filepath.Join(dir,pair[0]),g),ma3051Load(t,filepath.Join(dir,pair[1]),g)
   mixed:=bytes.Clone(base)
   for i:=197;i+99<len(mixed);i+=877{copy(mixed[i:i+99],target[i:i+99])}
   prm:=dwDcoreDefaultParams()
   ma3051SixBytes=false;a,e:=dwDcoreBuildIndex([][]byte{base},prm);if e!=nil{t.Fatal(e)}
   ma3051SixBytes=true;b,e:=dwDcoreBuildIndex([][]byte{base},prm);if e!=nil{t.Fatal(e)}
   if b.tableBytes()*4!=a.tableBytes()*3||b.Anchors!=a.Anchors||b.Dropped!=a.Dropped {t.Fatal("table totals")}
   for i:=range a.table {if a.tableCell(uint64(i))!=b.tableCell(uint64(i)){t.Fatalf("changed slot %d",i)};rows++}
   for _,tc:=range []struct{name string;target []byte}{{"release",target},{"controlled-edit",mixed}}{for _,l:=range []int{0,32,256}{
    want:=a.MatchLocal(tc.target,l)
    if !reflect.DeepEqual(want,b.MatchLocal(tc.target,l)){t.Fatalf("changed ops %v l=%d",pair,l)}
    for run:=0;run<5;run++{
     order:=[]*dwDcoreIndex{a,b,a};if run%2!=0{order=[]*dwDcoreIndex{b,a,a}}
     for _,idx:=range order{
      c,st:=ma3051CPU(),time.Now()
      var ops []dwDcoreOp
      for r:=0;r<4;r++ {ops=idx.MatchLocal(tc.target,l)}
      cpu,wall:=ma3051CPU()-c,time.Since(st).Nanoseconds()
      if !reflect.DeepEqual(want,ops){t.Fatal("timed mismatch")}
      t.Logf("MA3051 match release=%s members=%t shape=%s loc=%d run=%d six=%t cpu=%d wall=%d",pair[0],g,tc.name,l,run,idx==b,cpu,wall)
     }
    }
   }}
   for run:=0;run<5;run++{
    for _,z:=range []bool{false,true,false}{
     ma3051Kept=nil;runtime.GC()
     ma3051SixBytes=z
     var m0,m1 runtime.MemStats
     runtime.ReadMemStats(&m0)
     c,st:=ma3051CPU(),time.Now()
     ma3051Kept,e=dwDcoreBuildIndex([][]byte{base},prm)
     cpu,wall:=ma3051CPU()-c,time.Since(st).Nanoseconds()
     runtime.ReadMemStats(&m1)
     if e!=nil||ma3051Kept.Anchors!=a.Anchors||ma3051Kept.Dropped!=a.Dropped{t.Fatal(e)}
     t.Logf("MA3051 build release=%s members=%t run=%d six=%t cpu=%d wall=%d alloc=%d",pair[0],g,run,z,cpu,wall,m1.TotalAlloc-m0.TotalAlloc)
    }
   }
  }
 }
 ma3051Kept=nil
 t.Logf("MA3051 exact anchor cells=%d",rows)
}
