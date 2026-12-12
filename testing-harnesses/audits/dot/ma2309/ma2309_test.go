//go:build linux

package main

import (
 "crypto/sha256"
 "fmt"
 "os"
 "time"
 "runtime"
 "slices"
 "testing"
)
func TestMA2309IndexEncoderBlockSize(t *testing.T){
 g1CDCSpecific(t,"layout")
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 mustOK(t,s.ensureFeature(packHeaderV2Feature))
 defer ma2309Mode.Store(0)
 objs:=df83Workload(t,"json",2298)
 type batch struct{name string;n int;v1 bool}
 for _,lane:=range []batch{{"small",31,false},{"medium",1024,false},{"many-v2",16384,false},{"many-v1",16384,true}}{
  t.Run(lane.name,func(t *testing.T){
   if lane.v1{t.Setenv("ZEROS3_PACK_FORMAT","1")}
   key:=make([][32]byte,lane.n)
   for i:=range key{key[i]=sha256.Sum256(objs[i].body)}
   var target [32]byte
   var expected []packEntry
   for _,barrier:=range []bool{true,false}{
   for rep:=range 10{for arm:=range 5{
    label:=(rep+arm)%5
    ma2309Mode.Store(int32(label))
    p,e:=s.newPackBuilder(tierHot,nil,lane.n);mustOK(t,e)
    for i,k:=range key{p.Add(k,objs[i].body)}
    if barrier{mustOK(t,p.w.Flush())}
    runtime.GC()
    var before,end runtime.MemStats;runtime.ReadMemStats(&before)
    cpu, wall:=df72CPU(),time.Now()
    path,entries,e:=p.Finish()
    cpu=df72CPU()-cpu;elapsed:=time.Since(wall).Nanoseconds();runtime.ReadMemStats(&end);mustOK(t,e)
    want,e:=os.ReadFile(path);mustOK(t,e);digest:=sha256.Sum256(want)
    _,rows,e:=verifyPackFile(path);mustOK(t,e)
    if e:=os.Remove(path);e!=nil{t.Fatal(e)}
    if !slices.Equal(entries,rows)||len(rows)!=lane.n{t.Fatal("verification changed index data")}
    if len(rows)!=0&&rows[0].v2==lane.v1{t.Fatal("wrong pack version",fmt.Sprint(rows[0].v2))}
    if barrier&&rep==0&&arm==0{target,expected=digest,slices.Clone(entries)}
    if digest!=target||!slices.Equal(entries,expected){t.Fatal("index serialization changed exact pack output")}
    t.Logf("MA2309 row lane=%s rep=%d mode=%d drained=%t n=%d cpu=%d wall=%d alloc=%d bytes=%d digest=%x",lane.name,rep,label,barrier,lane.n,cpu,elapsed,end.TotalAlloc-before.TotalAlloc,len(want),digest)
   }}}
  })
 }
}
