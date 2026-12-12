//go:build linux

package main

import (
 "bufio"
 "crypto/sha256"
 "io"
 "os"
 "runtime"
 "slices"
 "testing"
)

func TestMA2304SealTailAllocation(t *testing.T){
 useProductionLayout(t)
 defer ma2304OneTail.Store(false)
 objs:=df83Workload(t,"json",2304)
 for _,lane:=range []struct{name string;n int;v1 bool}{{"tiny-v2",31,false},{"large-v2",16384,false},{"large-v1",16384,true}}{
  t.Run(lane.name,func(t *testing.T){
   if lane.v1{t.Setenv("ZEROS3_PACK_FORMAT","1")}
   var target [32]byte
   for rep:=range 6{for arm:=range 3{
    mode:=(rep+arm)%3;ma2304OneTail.Store(mode==1)
    s,dir:=p1cOpen(t)
    if s.segs==nil{t.Fatal("real segment manager unavailable")}
    seg,e:=s.segs.newSegment();mustOK(t,e)
    if seg.v2==lane.v1{t.Fatal("wrong segment version",seg.v2)}
    w:=bufio.NewWriterSize(io.NewOffsetWriter(seg.f,int64(packHeaderSize)),64<<10)
    rowHdr:=make([]byte,packRecordHeaderSize)
    for i:=range lane.n {
     data:=objs[i].body
     entry:=packEntry{sha:sha256.Sum256(data),off:uint64(seg.size+packRecHdr(seg.v2)),stored:uint32(len(data)),logical:uint32(len(data)),codec:packCodecRaw,v2:seg.v2}
     putPackRecordHeader(rowHdr,entry)
     _,e:=w.Write(rowHdr[:packRecHdr(seg.v2)]);mustOK(t,e)
     _,e=w.Write(data);mustOK(t,e)
     seg.entries=append(seg.entries,entry);seg.size=int64(entry.off)+int64(entry.stored)
    }
    mustOK(t,w.Flush());mustOK(t,segSync(seg.f));mustOK(t,s.segPublish(seg,seg.entries))
    runtime.GC()
    var before,after runtime.MemStats;runtime.ReadMemStats(&before)
    cpu:=df72CPU()
    e=s.segs.seal(seg)
    cpu=df72CPU()-cpu;runtime.ReadMemStats(&after);mustOK(t,e)
    packs:=packFiles(t,dir);if len(packs)!=1{t.Fatal("segment seal did not publish exactly one pack",len(packs))}
    if len(segFiles(t,dir))!=0{t.Fatal("sealed segment path remained")}
    _,entries,e:=verifyPackFile(packs[0]);mustOK(t,e)
    if !slices.Equal(entries,seg.entries){t.Fatal("sealed index changed")}
    b,e:=os.ReadFile(packs[0]);mustOK(t,e);digest:=sha256.Sum256(b)
    if rep==0&&arm==0{target=digest}
    if digest!=target{t.Fatal("whole sealed pack changed")}
    s.Close();mustOK(t,os.RemoveAll(dir))
    t.Logf("MA2304 row lane=%s rep=%d mode=%d n=%d bytes=%d digest=%x alloc=%d cpu=%d",lane.name,rep,mode,lane.n,len(b),digest,after.TotalAlloc-before.TotalAlloc,cpu)
   }}
  })
 }
}
