package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestMA2401SelectionOrder(t *testing.T) {
 defer func(){ma2401Local=false}()
 e:=&rgEval{sel:[]int32{9,7,2,1,8,5,4,3}}
 part:=[]int32{1,5,7}
 for _,mode:=range []bool{false,true}{
    ma2401Local=mode
    s:=snapshotSel(e,part)
    for k,v:=range part {if ma2401Selection(s,k,v)!=e.sel[v]{t.Fatal("selection differs",mode,k,v)}}
    if mode&&len(s)!=3||!mode&&len(s)!=len(e.sel){t.Fatal("snapshot scope",mode,len(s))}
 }
}

func TestMA2401MultiHistoryExact(t *testing.T) {
 defer func(){ma2401Local=false}()
 for _,families:=range []int{6,24}{
 var expected [][]byte
 var counts [2]uint64
 for _,arm:=range []int{0,1}{t.Run(fmt.Sprintf("%d/%d",families,arm),func(t *testing.T){
    ma2401Local=arm==1
    l:=newAuthLab(t)
    for i:=range families{
       key:=fmt.Sprintf("family-%02d/item",i)
       data:=genRandomBytes(int64(240100+i),112<<10)
       for v:=range 4{
          if v>0 {data=b5Mutate(data,uint64(i*10+v),5)}
          l.put(key,data)
       }
    }
    pol:=defaultServeOptimizePolicy()
    pol.Workers=2
    ma2401SnapshotSlots=0
    var before,after runtime.MemStats
    runtime.ReadMemStats(&before)
    wall:=time.Now()
    rep:=l.optimize(pol)
    elapsed:=time.Since(wall)
    runtime.ReadMemStats(&after)
    if rep.Failed>0||rep.Applied==0||rep.Partitions<2||ma2401SnapshotSlots==0{t.Fatalf("nonrepresentative solve: nodes=%d partitions=%d applied=%d failed=%d snapshots=%d",rep.Nodes,rep.Partitions,rep.Applied,rep.Failed,ma2401SnapshotSlots)}
    l.exact("partition-local selection");l.verifyOK("partition-local selection")
    actual:=df84Records(t,l.s)
    if arm==0 {expected=actual} else if !slices.EqualFunc(expected,actual,bytes.Equal){t.Fatal("serialized authority records differ")}
    h:=sha256.New()
    for _,record:=range actual {
       _,_ = h.Write(binary.AppendUvarint(nil,uint64(len(record))))
       _,_ = h.Write(record)
    }
    got:=h.Sum(nil)
    counts[arm]=ma2401SnapshotSlots
    t.Logf("MA2401 exact families=%d mode=%d nodes=%d partitions=%d largest=%d slots=%d alloc=%d wall_ns=%d sha=%x",families,arm,rep.Nodes,rep.Partitions,rep.LargestPartition,ma2401SnapshotSlots,after.TotalAlloc-before.TotalAlloc,elapsed.Nanoseconds(),got)
 })}
 if counts[1]>=counts[0]{t.Fatal("local snapshots copied no fewer slots",families,counts)}
 }
}

var ma2401SnapSink []int32
func BenchmarkMA2401Snapshots(b *testing.B){
 defer func(){ma2401Local=false}()
 for _,s:=range []int{1,64,4096,65536}{
  for _,local:=range []bool{false,true}{b.Run(fmt.Sprintf("%d/%v",s,local),func(b *testing.B){
     ma2401Local=local
     e:=&rgEval{sel:make([]int32,65536)}
     p:=make([]int32,s)
     for i:=range p{p[i]=int32(i*(65536/s))}
     b.ReportAllocs();b.ResetTimer()
     for i:=0;i<b.N;i++{ma2401SnapSink=snapshotSel(e,p)}
  })}
 }
}
