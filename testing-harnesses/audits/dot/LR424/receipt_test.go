package main

import (
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "runtime"
 "reflect"
 "runtime/metrics"
 "testing"
)

func lr424GC() (live, scan uint64){
 s:=[]metrics.Sample{{Name:"/gc/heap/live:bytes"},{Name:"/gc/scan/heap:bytes"}}
 metrics.Read(s)
 return s[0].Value.Uint64(),s[1].Value.Uint64()
}
func lr424Root(t *testing.T,groups,refs int)[]byte{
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
func TestLR424SizeClassTransitions(t *testing.T){
 for _,p:=range [][2]int{{1,128},{1,193},{1,194},{1,195},{1,400},{1,401},{1,456},{1,457},{1,512}}{
  t.Run(fmt.Sprintf("d%dx%d",p[0],p[1]),func(t *testing.T){
   raw:=lr424Root(t,p[0],p[1])
   for repetition:=0;repetition<3;repetition++{
    const nr=640
    keep:=make([]*repRoot,nr)
    runtime.GC();runtime.GC()
    live0,scan0:=lr424GC()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    for i:=range keep{
     root,e:=unmarshalRepRoot(raw);mustOK(t,e);keep[i]=root
    }
    runtime.ReadMemStats(&b);runtime.GC()
    live1,scan1:=lr424GC()
    if len(keep[0].Descs)!=p[0]||keep[nr-1].ObjSize!=int64(p[0]*p[1]*max(4096,repDirectMax/p[1]+1)){t.Fatal("parsed root changed")}
    stock:=int64(6*len(raw)+512);candidate:=stock;initial:=stock
    row:=keep[0]
    for _,d:=range row.Descs{
     if len(row.Descs)==1&&len(raw)>=4096&&len(d.Refs)>=128&&len(d.Refs)<=512&&len(d.offs)==len(d.Refs)+1{
      nominal:=1024+int64(len(row.ManifestUUID))+int64(reflect.TypeOf(repDesc{}).Size())+
       int64(cap(d.Refs))*int64(reflect.TypeOf(repChunkRef{}).Size())+int64(cap(d.offs))*8
      initial=nominal+max(int64(2048),nominal/4)
      candidate=nominal+max(int64(2048),nominal/4+256)
     }
    }
    live:=float64(int64(live1)-int64(live0))/nr
    if candidate!=stock&&float64(candidate)<live*1.15{t.Fatalf("capacity estimate lacks 15%% sample margin: %d for %.1f",candidate,live)}
    if (p[0]!=1||p[1]<128||p[1]>512)&&candidate!=stock{t.Fatal("shape fence changed")}
    t.Logf("wire=%d stock=%d initial=%d proposed=%d roots=%d live_per=%.1f scan_per=%.1f alloc_per=%.1f",len(raw),stock,initial,candidate,nr,live,float64(int64(scan1)-int64(scan0))/nr,float64(b.TotalAlloc-a.TotalAlloc)/nr)
    runtime.KeepAlive(keep)
   }
  })
 }
}
