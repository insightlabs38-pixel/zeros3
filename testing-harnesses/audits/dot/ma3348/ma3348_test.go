package main

import (
 "bytes"
 "context"
 "fmt"
 "io"
 "testing"
)

func TestMA3348NativeReadAt(t *testing.T){
  for _,lz:=range []bool{false,true}{
   t.Run(fmt.Sprint(lz),func(t *testing.T){
    l:=newAuthLab(t)
    older,base,target:=df16History(29,1<<20)
    for _,b:=range [][]byte{older,base}{_,e:=g1Pin(l.s,b);mustOK(t,e)}
    blob:=df29Encode(t,[][]byte{base,older},target,lz)
    h,more,e:=xdParseHeader(blob)
    if more||e!=nil{t.Fatal("header",more,e)}
    rec:=&authRecord{SHA:sha256Sum(target),Size:int64(len(target)),Form:authFormDelta,Gen:1,Depth:1,Bases:h.bases}
    rec.Pieces,e=l.s.authWritePieces(context.Background(),blob);mustOK(t,e)
    mustOK(t,l.s.authPublish(rec))
    for _,warm:=range []bool{false,true}{
     c:=l.s.newAuthScanCtx()
     c.pc,c.pcGen=l.s.xdprogs,l.s.xdprogs.generation()
     baseBody,e:=c.newDelta(rec,1);mustOK(t,e)
     d:=baseBody.(*authDeltaBody)
     if lz!=(len(d.pf)>=2){t.Fatal("invalid fixture",len(d.pf))}
     if lz {
        i:=d.pf[0];d.prefetchFrames(i,i)
        if len(d.frames)!=0{t.Fatal("single advisory frame changed cache")}
        // A retained first frame leaves one eligible frame in this two-frame range.
        if warm {_,e:=d.loadFrame(i);mustOK(t,e);d.prefetchFrames(i,d.pf[1]);if len(d.frames)!=1{t.Fatal("prefetch expanded singleton")}}
     }
     size:=int64(len(target))
     for _,rng:=range [][2]int64{{0,size},{1,4096},{h.frames[0].span-1,4096},{size-13,4096},{size,1},{0,0}}{
      off,n:=rng[0],rng[1]; dst:=make([]byte,n)
      k,e:=d.ReadAt(dst,off);want:=min(size-off,n)
      if int64(k)!=want||!bytes.Equal(dst[:k],target[off:off+want])||want==n&&e!=nil||want<n&&e!=io.EOF{
       t.Fatal("native range/EOF differs",warm,rng,k,e)
      }
     }
     c.close()
    }
   })
  }
  t.Log("MA3348 exact authoritative ranges and complete bytes with shared programs, cached singleton and EOF")
}
