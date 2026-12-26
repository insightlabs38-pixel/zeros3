package main
import("crypto/sha256";"encoding/binary";"math/rand/v2";"runtime";"testing";"time")
func TestBacklogCompiledHintMemory1559(t *testing.T){
 for _,shared:=range []bool{false,true}{
  runtime.GC();var a,b,c runtime.MemStats;runtime.ReadMemStats(&a)
  h:=rgCompiledHints{budget:8<<20};rnd:=rand.New(rand.NewPCG(1559,195));var common [64]uint64
  for j:=range common{common[j]=(rnd.Uint64()&((1<<42)-1))<<6|10}
  admitted:=0;st:=time.Now()
  for i:=0;i<16000;i++{var id [8]byte;binary.LittleEndian.PutUint64(id[:],uint64(i));k:=kinSketch{sha:sha256.Sum256(id[:]),lvl:10,fps:make([]uint64,64)}
   for j:=range k.fps{if shared&&j<60{k.fps[j]=common[j]}else{k.fps[j]=(rnd.Uint64()&((1<<42)-1))<<6|10}}
   if h.add(int32(i),k,.35){admitted++}
  }
  dt:=time.Since(st);runtime.ReadMemStats(&b);runtime.GC();runtime.ReadMemStats(&c)
  live:=int64(c.HeapAlloc)-int64(a.HeapAlloc)
  if h.used>h.budget||admitted==0||admitted>=16000{t.Fatal("budget admission")}
  k:=kinSketch{lvl:10,fps:common[:]};var x,y runtime.MemStats;runtime.ReadMemStats(&x);st=time.Now();for i:=0;i<128;i++{_ = h.bases(k,.35,2)};queryNS:=time.Since(st).Nanoseconds();runtime.ReadMemStats(&y)
  t.Logf("mem1559 shared=%t admitted=%d accounted=%d unique_keys=%d live_bytes=%d build_alloc=%d build_ns=%d query128_ns=%d query_alloc=%d",shared,admitted,h.used,len(h.posts),live,b.TotalAlloc-a.TotalAlloc,dt.Nanoseconds(),queryNS,y.TotalAlloc-x.TotalAlloc)
  if live>h.budget{t.Fatal("retained heap estimate exceeded stated charge budget in labeled control",live,h.budget)}
  runtime.KeepAlive(h)
 }
}
