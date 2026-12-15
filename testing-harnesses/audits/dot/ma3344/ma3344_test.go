package main

import (
 "bytes"
 "context"
 "fmt"
 "testing"
)

func TestMA3344NativePrefetchScratch(t *testing.T){
 defer ma3344Mode.Store(0)
 for _,lz:=range []bool{false,true}{
  t.Run(fmt.Sprint(lz),func(t *testing.T){
   l:=newAuthLab(t)
   older,base,target:=df16History(29,1<<20)
   for _,b:=range [][]byte{older,base}{_,e:=g1Pin(l.s,b);mustOK(t,e)}
   blob:=df29Encode(t,[][]byte{base,older},target,lz)
   hdr,more,e:=xdParseHeader(blob)
   if more||e!=nil{t.Fatal(more,e)}
   rec:=&authRecord{SHA:sha256Sum(target),Size:int64(len(target)),Form:authFormDelta,Gen:1,Depth:1,Bases:hdr.bases}
   rec.Pieces,e=l.s.authWritePieces(context.Background(),blob);mustOK(t,e)
   mustOK(t,l.s.authPublish(rec))
   var pick int64
   eligible:=0
   for _,f:=range hdr.frames{
    if f.mode&xdModeLZRC!=0&&f.mode&xdModeDict==0&&f.span>=4096{
      pick=f.tpos
      eligible++
    }
   }
   if lz&&eligible<2||!lz&&eligible!=0{t.Fatal("fixture lacks intended eligible geometry",eligible)}
   for _,c:=range []struct{name string; off,n int64}{{"one-frame",pick,4096},{"whole",0,int64(len(target))}}{
    var stockRead,stockSearch int64
    for mode:=range int32(3){
     ctx:=l.s.newAuthScanCtx()
     b,e:=ctx.newDelta(rec,1)
     if e!=nil{ctx.close();t.Fatal(e)}
     dst:=make([]byte,c.n)
     ma3344Mode.Store(mode);ma3344Reads.Store(0);ma3344Search.Store(0)
     n,e:=b.ReadAt(dst,c.off)
     reads, searches:=ma3344Reads.Load(),ma3344Search.Load()
     ctx.close()
     if e!=nil||int64(n)!=c.n||!bytes.Equal(dst,target[c.off:c.off+c.n]){t.Fatal("read bytes differ",mode,c.name,e,n)}
     if mode==0{stockRead,stockSearch=reads,searches}
     if !lz&&reads!=0||!lz&&mode>0&&searches!=0||!lz&&mode==0&&searches==0{
      t.Fatal("ineligible controls failed",mode,reads,searches)
     }
     if lz&&c.name=="one-frame"&&(mode==2&&reads!=0||mode!=2&&reads!=1){
      t.Fatal("single-frame speculative payload count",mode,reads)
     }
     if lz&&c.name=="whole"&&mode>0&&(searches!=1||reads>stockRead||stockSearch<=1){
      t.Fatal("did not reduce redundant last-frame search",mode,searches,stockSearch,reads,stockRead)
     }
     t.Logf("MA3344 sample lzrc=%v range=%s mode=%d payload_reads=%d end_searches=%d",lz,c.name,mode,reads,searches)
    }
   }
  })
 }
 t.Log("MA3344 exact native cold range and complete authoritative bodies")
}
