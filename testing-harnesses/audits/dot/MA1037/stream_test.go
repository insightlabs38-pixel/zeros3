package main

import ("io";"sync";"sync/atomic";"crypto/sha256";"math/bits")

type ma1037Error struct{ err error }
type ma1037Anchors struct {
 h []uint64
 rel []uint32
 abs []int64
 read int64
 start int64
}
type ma1037Worker struct {
 msg chan ma1037Anchors
 ack chan struct{}
}
var ma1037Roll16=func()(tab [256]uint64){
 for i,x:=range dwDcore_bzT {tab[i]=bits.RotateLeft64(x,16)}
 return
}()

// mode 1: packed relative offsets; mode 2: pre-rotate the default window.
func ma1037Build(base io.ReaderAt,size int64,p dwDcoreParams,workers int,known *[32]byte,mode int)(*dwDcoreWIndex,error){
 if !p.valid() || workers<1 || workers>256 {return nil,dwDcoreErrParams}
 if size<0||size>dwDcore_maxTotal{return nil,dwDcoreErrTooLarge}
 x:=&dwDcoreWIndex{p:p,size:size}
 for x.nbits=uint(p.MinSampleBits);size>>x.nbits>int64(p.MaxAnchors);x.nbits++{}
 est:=int(size>>x.nbits)+64
 tbits:=uint(4)
 for 1<<tbits<est*3/2 {tbits++}
 x.table=make([]uint64,1<<tbits)
 x.tmask=1<<tbits-1;x.tshift=64-tbits

 const chunk=1<<20
 nchunks:=(size+chunk-1)/chunk
 nworkers:=min(workers,int(nchunks))
 lanes:=make([]ma1037Worker,nworkers)
 var wg sync.WaitGroup
 var first atomic.Pointer[ma1037Error]
 done:=make(chan struct{})
 fail:=func(e error){if first.CompareAndSwap(nil,&ma1037Error{e}){close(done)}}
 for j:=range lanes {
  lane:=ma1037Worker{make(chan ma1037Anchors),make(chan struct{})}
  lanes[j]=lane
  wg.Add(1)
  go func(){
   defer wg.Done()
   buf:=make([]byte,chunk+p.Window-1)
   var a ma1037Anchors
   for c:=int64(j);c<nchunks;c+=int64(nworkers) {
    if first.Load()!=nil{return}
    start:=c*chunk
    end:=min(start+chunk+int64(p.Window)-1,size)
    b:=buf[:end-start]
    if _,e:=dwDcore_readFull(base,b,start);e!=nil{fail(e);return}
    a.h=a.h[:0];a.rel=a.rel[:0];a.abs=a.abs[:0];a.start=start;a.read=int64(len(b))
    if len(b)>=p.Window {
     h:=dwDcore_rollInit(b[:p.Window])
     owned:=min(int64(chunk),size-int64(p.Window)+1-start)
     for i:=int64(0);i<owned;i++ {
      if x.sampled(h) {
       a.h=append(a.h,h)
       if mode&1!=0 {a.rel=append(a.rel,uint32(i))} else {a.abs=append(a.abs,start+i)}
      }
      if i+1<owned {
       if mode&2!=0&&p.Window==16 {
        h=bits.RotateLeft64(h,1)^ma1037Roll16[b[i]]^dwDcore_bzT[b[i+int64(p.Window)]]
       } else {h=dwDcore_rollNext(h,b[i],b[i+int64(p.Window)],p.Window)}
      }
     }
    }
    select{case lane.msg<-a:case <-done:return}
    select{case <-lane.ack:case <-done:return}
   }
  }()
 }
 if known!=nil {x.SHA=*known} else {
  wg.Add(1)
  go func(){
   defer wg.Done()
   hh:=sha256.New()
   buf:=make([]byte,chunk)
   for off:=int64(0);off<size;{
    if first.Load()!=nil{return}
    n:=min(int64(len(buf)),size-off)
    if _,e:=dwDcore_readFull(base,buf[:n],off);e!=nil{fail(e);return}
    hh.Write(buf[:n]);off+=n
   }
   hh.Sum(x.SHA[:0])
  }()
 }
ingest:
 for c:=int64(0);c<nchunks;c++ {
  lane:=lanes[int(c)%nworkers]
  var a ma1037Anchors
  select{case a=<-lane.msg:case <-done:break ingest}
  x.BuildReads+=a.read
  if mode&1!=0 {
   for i,h:=range a.h {if x.insertSeq(h,a.start+int64(a.rel[i])){x.Anchors++}}
  } else {
   for i,h:=range a.h {if x.insertSeq(h,a.abs[i]){x.Anchors++}}
  }
  select{case lane.ack<-struct{}{}:case <-done:break ingest}
 }
 wg.Wait()
 if e:=first.Load();e!=nil{return nil,e.err}
 return x,nil
}
