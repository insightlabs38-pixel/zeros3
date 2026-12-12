//go:build linux

package main

import (
 "bytes"
 "encoding/binary"
 "io"
 "math/rand/v2"
 "os"
 "runtime"
 "syscall"
 "testing"
 "time"
 "unsafe"
)
func ma2186CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}

func ma2186Owned(r *remoteReadIndex,b []byte) int {
 return cap(b)+cap(r.entries)*int(unsafe.Sizeof(remoteReadEntry{}))+4*cap(r.starts)+8*cap(r.search)+int(unsafe.Sizeof(*r))
}

func TestMA2186RemoteReadIndexViews(t *testing.T) {
 defer ma2186Mode.Store(0)
 r:=newDF22Remote(t)
 dir,bodies:=df22Store(t,8,1_700_000)
 s:=df23Offload(t,dir,r,"")
 defer s.Close()
 var native []byte
 for _,pack:=range s.packSnap().packs{
    b:=remoteBodyAt(pack.path)
    if b==nil||b.side.ReadIndexBytes==0 || b.side.ReadIndexBytes<=int64(len(native)) {continue}
    f,e:=os.Open(pack.path);mustOK(t,e)
    native=make([]byte,b.side.ReadIndexBytes)
    _,e=io.ReadFull(io.NewSectionReader(f,packHeaderSize,b.side.ReadIndexBytes),native);f.Close();mustOK(t,e)
 }
 if len(native)==0 {t.Fatal("real index missing")}
 const readBytes=4096
 df23Ranges(t,s,bodies,4,readBytes)
 ref,e:=parseRemoteReadIndex(native);mustOK(t,e)
 var payload []byte
 head:=append([]byte(nil),native[:remoteReadIndexHeader]...)
 const scale=4096
 binary.LittleEndian.PutUint32(head[8:12],uint32(scale))
 for i:=range scale {
   old:=ref.entries[i%len(ref.entries)]
   head=binary.LittleEndian.AppendUint64(head,uint64(32+i*40))
   head=append(head,old.kind,0,0,0)
   head=binary.LittleEndian.AppendUint32(head,uint32(len(old.data)))
   payload=append(payload,old.data...)
 }
 probeScale:=append(head,payload...)
 for shape,b:=range [][]byte{native,probeScale}{
   ma2186Mode.Store(0)
   orig,e:=parseRemoteReadIndex(b);mustOK(t,e)
   rng:=rand.New(rand.NewPCG(1433,uint64(shape)))
   keys:=make([]uint64,2000)
   for i:=range keys{keys[i]=orig.entries[rng.IntN(len(orig.entries))].off}
   for i:=0;i<len(keys);i+=7{keys[i]++}
   for rep:=range 7{
    for arm:=range 4{
      mode:=(rep+arm)%4
      ma2186Mode.Store(int32(mode))
      v,e:=parseRemoteReadIndex(b);mustOK(t,e)
      for _,p:=range orig.entries{
        got,ok:=v.find(p.off)
        if !ok||got.kind!=p.kind||got.off!=p.off||!bytes.Equal(got.data,p.data)||cap(got.data)!=len(got.data){t.Fatal("exact bounded index view",mode,p.off)}
      }
      for _,key:=range keys {
        a,ok:=orig.find(key)
        b,got:=v.find(key)
        if got!=ok||b.kind!=a.kind||b.off!=a.off||!bytes.Equal(a.data,b.data){t.Fatal("identical hit/miss",key,mode)}
      }
      runtime.GC()
      var x,y runtime.MemStats
      runtime.ReadMemStats(&x)
      ts,c0:=time.Now(),ma2186CPU(t)
      for range 70 {
        x,e:=parseRemoteReadIndex(b);if e!=nil||x.count!=len(orig.entries){t.Fatal("parse",e)}
      }
      pWall,pCPU:=time.Since(ts).Nanoseconds(),ma2186CPU(t)-c0
      runtime.ReadMemStats(&y)
      ts,c0=time.Now(),ma2186CPU(t)
      sum:=0
      for range 25 {for _,key:=range keys{a,_:=v.find(key);sum+=len(a.data)}}
      wall,cpu:=time.Since(ts).Nanoseconds(),ma2186CPU(t)-c0
      if sum==0{t.Fatal("mixed native lookup")}
      t.Logf("MA2186 row shape=%d entries=%d index_bytes=%d rep=%d mode=%d own=%d parse_alloc=%d parse_cpu=%d parse_wall=%d lookup_cpu=%d lookup_wall=%d",shape,len(orig.entries),len(b),rep,mode,ma2186Owned(v,b),y.TotalAlloc-x.TotalAlloc,pCPU,pWall,cpu,wall)
    }
   }
 }
}
