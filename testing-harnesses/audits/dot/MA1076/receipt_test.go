package main

import (
 "bytes"
 "crypto/sha256"
 "os"
 "reflect"
 "runtime"
 "testing"
 "time"
)

func TestMA1076MixedValidProducers(t *testing.T) {
 _,pages:=ma1071Pages(t,"pa_lz4_raw")
 stream:=append([]ma1071Page(nil),pages[:8]...)
 // Mix alternate stock supported LZ4 producer variants into a known exact Arrow sequence.
 for k,p:= range pages[8:26] {
  b,_,e:=hcLz4z3Decode(p.z,int(p.want),hcLz4z3Limits{});mustOK(t,e)
  for _,id:=range []int{hcLz4z3PredDefault,hcLz4z3PredContinue,hcLz4z3PredDefault5,hcLz4z3PredPierrec}{
   z,ok:=hcLz4z3PredictBlock(id,b,1)
   if ok&&len(z)>0{stream=append(stream,ma1071Page{z,p.want})}
  }
  stream=append(stream,p,pages[k%8])
 }
 var first []ma1071Out
 for _,mode:=range []int64{0,2,8,0}{
  ma1071Mode.Store(mode)
  c:=repPQNewCompressor(repPQCodecLZ4Raw,repPQLimits{})
  ma1071MissL.Store(0);ma1071FastL.Store(0)
  var out []ma1071Out
  for _,p:=range stream {
   b,r,e:=c.Analyze(p.z,p.want);mustOK(t,e)
   z,e:=c.Replay(r,b);mustOK(t,e)
   if !bytes.Equal(z,p.z){t.Fatal("exact producer bytes changed")}
   out=append(out,ma1071Out{b,r})
  }
  if first==nil{first=out}
  if !reflect.DeepEqual(first,out){t.Fatalf("retained recipe changed across consecutive pages m%d",mode)}
  if cap(c.ma1076LZ4Scratch)>4096{t.Fatal("too much retained scratch")}
  t.Logf("mixed m=%d pages=%d hits=%d fallback=%d scratch_cap=%d",mode,len(stream),ma1071FastL.Load(),ma1071MissL.Load(),cap(c.ma1076LZ4Scratch))
 }
}

func TestMA1076NativeArchive(t *testing.T) {
 f,err:=os.ReadFile("../../ma863/source/testdata/p7/pa_lz4_raw.parquet")
 mustOK(t,err)
 rootHash:=sha256.Sum256(f)
 type result struct{logicalSize int64; root [32]byte; leaves [][32]byte}
 var want result
 order:=[][]int64{{0,2,8,0},{8,0,0,2},{2,0,8,0}}
 for round, modes:=range order{
  for _, mode:=range modes{
   l:=newAuthLab(t)
   l.put("arrow-ordered-lz4.parquet",f)
   ma1071Mode.Store(mode); ma1071FastL.Store(0);ma1071MissL.Store(0)
   var a,b runtime.MemStats
   runtime.GC();runtime.ReadMemStats(&a);start:=time.Now()
   p:=l.migrate(AuthPolicy{Strategy:"forced",AllowRep:true,MinSaving:-10,MinObject:1,MinRepGroup:1,HardCodecs:true})
   d:=time.Since(start);runtime.ReadMemStats(&b)
   if len(p.Plans)!=1||p.Plans[0].Form!="rep"{t.Fatalf("not native %v",p.Plans)}
   rec,err:=l.s.authLoad(rootHash);mustOK(t,err)
   src:=l.s.newRepSource(rec.Root.Descs,nil)
   c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(rec.Root.Rep);mustOK(t,e)
   if c.Rep.Kind!=repKindParquet{t.Fatalf("root kind %v",c.Rep.Kind)}
   rr:=result{root:rec.Root.Rep,logicalSize: p.Plans[0].AddedBytes}
   mustOK(t,(repSCparquetDecoder{}).Expand(c,func(id [32]byte){rr.leaves=append(rr.leaves,id)}));src.close()
   if want.leaves==nil{want=rr}
   if !reflect.DeepEqual(want,rr){t.Fatal("native physical component receipt differs")}
   l.exact("archive"); l.reclaim();l.exact("archive pack and reopen");l.verifyOK("archive")
   l.close()
   t.Logf("archive r=%d m=%d ns=%d alloc=%d leaves=%d root=%x hits=%d miss=%d",round,mode,d.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,len(rr.leaves),rr.root,ma1071FastL.Load(),ma1071MissL.Load())
  }
 }
}
