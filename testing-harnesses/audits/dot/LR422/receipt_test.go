package main

import (
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "runtime"
 "runtime/metrics"
 "testing"
)

func lr422GC() (live, scan uint64){
 s:=[]metrics.Sample{{Name:"/gc/heap/live:bytes"},{Name:"/gc/scan/heap:bytes"}}
 metrics.Read(s)
 return s[0].Value.Uint64(),s[1].Value.Uint64()
}
func lr422Root(t *testing.T,groups,refs int)[]byte{
 t.Helper()
 chunk:=max(4096,repDirectMax/refs+1)
 r:=&repRoot{ManifestUUID:"01020304050607080910111213141516",ObjSize:int64(groups*refs*chunk),Descs:map[[32]byte]*repDesc{}}
 for i:=0;i<groups;i++{
  d:=&repDesc{Size:int64(refs*chunk)}
  // The root parser sees realistic validated descriptor shape and non-repeating digest records.
  for j:=0;j<refs;j++{
   var b [16]byte;binary.LittleEndian.PutUint64(b[:8],uint64(i));binary.LittleEndian.PutUint64(b[8:],uint64(j))
   d.Refs=append(d.Refs,repChunkRef{SHA:sha256.Sum256(b[:]),Len:uint32(chunk)})
  }
  var row [8]byte;binary.LittleEndian.PutUint64(row[:],uint64(i))
  r.Descs[sha256.Sum256(row[:])]=d
 }
 b,e:=r.marshal();mustOK(t,e)
 return b
}
func TestLR422RootCharge(t *testing.T){
 for _,p:=range [][2]int{{1,8},{1,128},{4,32},{32,4},{64,2},{32,32}}{
  t.Run(fmt.Sprintf("d%dx%d",p[0],p[1]),func(t *testing.T){
   raw:=lr422Root(t,p[0],p[1])
   for repetition:=0;repetition<3;repetition++{
    const nr=640
    keep:=make([]*repRoot,nr)
    runtime.GC();runtime.GC()
    live0,scan0:=lr422GC()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    for i:=range keep{
     root,e:=unmarshalRepRoot(raw);mustOK(t,e);keep[i]=root
    }
    runtime.ReadMemStats(&b);runtime.GC()
    live1,scan1:=lr422GC()
    if len(keep[0].Descs)!=p[0]||keep[nr-1].ObjSize!=int64(p[0]*p[1]*max(4096,repDirectMax/p[1]+1)){t.Fatal("parsed root changed")}
    t.Logf("wire=%d heuristic=%d roots=%d live_per=%.1f scan_per=%.1f alloc_per=%.1f",len(raw),6*len(raw)+512,nr,float64(int64(live1)-int64(live0))/nr,float64(int64(scan1)-int64(scan0))/nr,float64(b.TotalAlloc-a.TotalAlloc)/nr)
    runtime.KeepAlive(keep)
   }
  })
 }
}
