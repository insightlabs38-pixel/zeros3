package main

import (
 "bytes"
 "encoding/binary"
 "fmt"
 "math"
 "os"
 "runtime"
 "sort"
 "syscall"
 "testing"
 "time"
 "unsafe"
)

type lr640Compact struct {
 raw []byte
 starts []uint32
}
func lr640Parse(b []byte)(*lr640Compact,error){
 if len(b)<remoteReadIndexHeader||len(b)>math.MaxUint32||string(b[:4])!=remoteReadIndexMagic||b[4]!=remoteReadIndexVersion{
  return nil,fmt.Errorf("probe unsupported read-index shape")
 }
 rawLog:=b[5]
 align:=int64(binary.LittleEndian.Uint32(b[12:16]))
 if rawLog<packBlockMinLog||rawLog>packBlockMaxLog||b[6]!=0||b[7]!=0||align>=1<<rawLog{
  return nil,fmt.Errorf("bad raw block size")
 }
 count:=uint64(binary.LittleEndian.Uint32(b[8:12]))
 if count==0||count>uint64(len(b)-remoteReadIndexHeader)/remoteReadIndexEntry{return nil,fmt.Errorf("bad entry count")}
 starts:=make([]uint32,count);at:=remoteReadIndexHeader+int(count)*remoteReadIndexEntry
 var prev uint64
 for i:=range starts{
  e:=b[remoteReadIndexHeader+i*remoteReadIndexEntry:]
  off,kind,n:=binary.LittleEndian.Uint64(e),e[8],int(binary.LittleEndian.Uint32(e[12:16]))
  if kind>remoteReadRecord||e[9]|e[10]|e[11]!=0||i>0&&off<=prev||n>len(b)-at{return nil,fmt.Errorf("entry %d",i)}
  starts[i]=uint32(at);at+=n;prev=off
 }
 if at!=len(b){return nil,fmt.Errorf("index length")}
 return &lr640Compact{b,starts},nil
}
func(r *lr640Compact) key(i int)uint64{return binary.LittleEndian.Uint64(r.raw[remoteReadIndexHeader+i*remoteReadIndexEntry:])}
func(r *lr640Compact) find(off uint64)(remoteReadEntry,bool){
 i:=sort.Search(len(r.starts),func(j int)bool{return r.key(j)>=off})
 if i==len(r.starts)||r.key(i)!=off{return remoteReadEntry{},false}
 e:=r.raw[remoteReadIndexHeader+i*remoteReadIndexEntry:]
 at:=int(r.starts[i]);end:=at+int(binary.LittleEndian.Uint32(e[12:16]))
 return remoteReadEntry{off:off,kind:e[8],data:r.raw[at:end:end]},true
}
func lr640CPU()time.Duration{var r syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)};return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
func TestLR640ExactWireProjectionForColdIndexes(t *testing.T){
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
    before,e:=parseRemoteReadIndex(wire);if e!=nil{t.Fatal(e)}
    after,e:=lr640Parse(wire);if e!=nil{t.Fatal(e)}
    var queries []uint64
    for _,x:=range before.entries{queries=append(queries,x.off,x.off+1)}
    for _,x:=range queries{
     a,ok:=before.find(x);b,ok2:=after.find(x)
     if ok!=ok2||a.off!=b.off||a.kind!=b.kind||!bytes.Equal(a.data,b.data){t.Fatal("exact wire projection mismatch")}
    }
    memA:=len(wire)+cap(before.entries)*int(unsafe.Sizeof(remoteReadEntry{}))+int(unsafe.Sizeof(*before))
    memB:=len(wire)+cap(after.starts)*4+int(unsafe.Sizeof(*after))
    for r:=range 4{for k:=range 2{
     next:=(r+k)%2!=0
     runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=lr640CPU()
     var total int
     for range 1000{
      if next{x,e:=lr640Parse(wire);if e!=nil{t.Fatal(e)};total+=len(x.starts)
      }else{x,e:=parseRemoteReadIndex(wire);if e!=nil{t.Fatal(e)};total+=len(x.entries)}
     }
     elapsed:=lr640CPU()-start;runtime.ReadMemStats(&b)
     if total!=len(before.entries)*1000{t.Fatal("equivalent number of parses")}
     start=lr640CPU();total=0
     for i:=range 50000{
      x:=queries[i%len(queries)]
      var r remoteReadEntry;var ok bool
      if next{r,ok=after.find(x)}else{r,ok=before.find(x)}
      if ok{total+=len(r.data)}
     }
     lookup:=lr640CPU()-start
     t.Logf("LR640 row %s fixture=%d rep=%d compact=%t entries=%d wire=%d estimate_old=%d estimate_new=%d parse_cpu_ns=%d parse_alloc=%d lookup_cpu_ns=%d proof=%d",
      lane.name,tested,r,next,len(before.entries),len(wire),memA,memB,elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,lookup.Nanoseconds(),total)
    }}
    tested++
    if tested==2{break}
   }
   if tested==0{t.Fatal("no actual source read indexes")}
  })
 }
}
