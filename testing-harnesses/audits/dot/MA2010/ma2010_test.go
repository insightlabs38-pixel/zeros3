package main

import (
 "bytes"
 "cmp"
 "os"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
 "unsafe"
)

func(r *ma2009LegacyIndex) find(off uint64) (remoteReadEntry,bool) {
 i,ok:=slices.BinarySearchFunc(r.entries,off,func(e remoteReadEntry,off uint64)int{return cmp.Compare(e.off,off)})
 if !ok{return remoteReadEntry{},false}
 return r.entries[i],true
}
func ma2010CPU()time.Duration{var r syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)};return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
func TestMA2010CleanIndexProjectionPhase(t *testing.T){
 raw,_:=df38Store(t,5)
 old:=smallObjectSegments;smallObjectSegments=false;defer func(){smallObjectSegments=old}()
 blocked:=t.TempDir()
 ss,e:=OpenStore(blocked);if e!=nil{t.Fatal(e)}
 b5PutAll(t,ss,map[string][]byte{"a":b5Text(816,3<<20),"b":b5Text(817,1<<20)})
 if e=ss.Close();e!=nil{t.Fatal(e)}
 b5Repack(t,blocked,repackOptions{BlockLog:14})
 for _,lane:=range []struct{name,dir string}{{"raw",raw},{"blocked",blocked}}{
  t.Run(lane.name,func(t *testing.T){
   s,e:=OpenStore(lane.dir);if e!=nil{t.Fatal(e)}
   defer s.Close()
   var tested int
   for _,p:=range s.packSnap().packs{
    if p.open||p.size<64<<10||p.size>8<<20{continue}
    f,e:=os.Open(p.path);if e!=nil{t.Fatal(e)}
    data,e:=buildRemoteReadIndex(f,p.size,p.id,155);f.Close()
    if e!=nil{t.Fatal(e)}
    if len(data)==0{continue}
    wire:=make([]byte,len(data));copy(wire,data)
    before,e:=ma2009LegacyParse(wire);if e!=nil{t.Fatal(e)}
    after,e:=parseRemoteReadIndex(wire);if e!=nil{t.Fatal(e)}
    var queries []uint64
    for _,x:=range before.entries{queries=append(queries,x.off,x.off+1)}
    for _,x:=range queries{
     a,ok:=before.find(x);b,ok2:=after.find(x)
     if ok!=ok2||a.off!=b.off||a.kind!=b.kind||!bytes.Equal(a.data,b.data){t.Fatal("exact wire projection mismatch")}
    }
    memA:=len(wire)+cap(before.entries)*int(unsafe.Sizeof(remoteReadEntry{}))+int(unsafe.Sizeof(*before))
    memB:=len(wire)+cap(after.starts)*int(unsafe.Sizeof(int(0)))+int(unsafe.Sizeof(*after))
    for r:=range 4{for k:=range 2{
     next:=(r+k)%2!=0
     runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=ma2010CPU()
     var total int
     for range 1000{
      if next{x,e:=parseRemoteReadIndex(wire);if e!=nil{t.Fatal(e)};total+=len(x.starts)
      }else{x,e:=ma2009LegacyParse(wire);if e!=nil{t.Fatal(e)};total+=len(x.entries)}
     }
     elapsed:=ma2010CPU()-start;runtime.ReadMemStats(&b)
     if total!=len(before.entries)*1000{t.Fatal("equivalent number of parses")}
     start=ma2010CPU();total=0
     for i:=range 50000{
      x:=queries[i%len(queries)]
      var r remoteReadEntry;var ok bool
      if next{r,ok=after.find(x)}else{r,ok=before.find(x)}
      if ok{total+=len(r.data)}
     }
     lookup:=ma2010CPU()-start
     t.Logf("MA2010 row %s fixture=%d rep=%d compact=%t entries=%d wire=%d estimate_old=%d estimate_new=%d parse_cpu_ns=%d parse_alloc=%d lookup_cpu_ns=%d proof=%d",
      lane.name,tested,r,next,len(before.entries),len(wire),memA,memB,elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,lookup.Nanoseconds(),total)
    }}
    tested++
    if tested==2{break}
   }
   if tested==0{t.Fatal("no actual source read indexes")}
  })
 }
}
