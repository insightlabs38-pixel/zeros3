package main

import (
 "bytes"
 "context"
 "fmt"
 "testing"
)

func TestLR910FrameReadGeometry(t *testing.T) {
 defer ma3344Mode.Store(0)
 defer lr910FailGroup.Store(false)
 for _,family:=range []string{"json","reloc","no-lzrc"} {
  t.Run(family,func(t *testing.T){
   l:=newAuthLab(t)
   older,base,target:=df16History(29,1<<20)
   bases:=[][]byte{base,older}
   if family=="reloc" {var tgt []byte;base,tgt=df25Reloc(29,600<<10);target=tgt;bases=[][]byte{base}}
   for _,b:=range bases{_,e:=g1Pin(l.s,b);mustOK(t,e)}
   blob:=df29Encode(t,bases,target,family!="no-lzrc")
   h,more,e:=xdParseHeader(blob)
   if more||e!=nil{t.Fatal("header",more,e)}
   rec:=&authRecord{SHA:sha256Sum(target),Size:int64(len(target)),Form:authFormDelta,Gen:1,Depth:1,Bases:h.bases}
   rec.Pieces,e=l.s.authWritePieces(context.Background(),blob);mustOK(t,e)
   mustOK(t,l.s.authPublish(rec))
   t.Logf("LR910 source family=%s envelope_bytes=%d frames=%d pieces=%d",family,len(blob),len(h.frames),len(rec.Pieces))
   for _,c:=range []struct{tag string; off,n int64; sparse bool}{
    {"whole",0,int64(len(target)),false},
    {"ranged",0,min(int64(len(target)),512<<10),true},
    {"isolated",17,4096,true},
   }{
    var incumbent,grouped int64
    for _,arm:=range []int{2,3,4}{
     ma3344Mode.Store(3);if arm==2{ma3344Mode.Store(2)}
     lr910FailGroup.Store(arm==4)
     ctx:=l.s.newAuthScanCtx()
     ctx.sparse,ctx.ranged=c.sparse,c.sparse
     body,e:=ctx.newDelta(rec,1)
     if e!=nil{ctx.close();t.Fatal(e)}
     dst:=make([]byte,c.n)
     baseCalls,baseBytes:=ctx.st.pieceReads.Load(),ctx.st.pieceBytes.Load()
     ma3344Reads.Store(0)
     lr910Declined.Store(0)
     n,e:=body.ReadAt(dst,c.off)
     reads,fetches,fetchBytes:=ma3344Reads.Load(),ctx.st.pieceReads.Load()-baseCalls,ctx.st.pieceBytes.Load()-baseBytes
     ctx.close()
     if e!=nil||n!=len(dst)||!bytes.Equal(dst,target[c.off:c.off+c.n]){t.Fatal("native payload changed",c.tag,arm,n,e)}
     if arm==2{incumbent=reads}
     if arm==3{
      grouped=reads
      if reads>incumbent{t.Fatal("combined path added reads",c.tag,incumbent,reads)}
     }
     if arm==4&&grouped<incumbent&&lr910Declined.Load()==0{t.Fatal("did not exercise advisory fallback",c.tag)}
     t.Logf("LR910 sample family=%s mode=%s arm=%d envelope_prefetch_reads=%d CAS_piece_fetches=%d CAS_fetched_bytes=%d stopped_groups=%d",family,c.tag,arm,reads,fetches,fetchBytes,lr910Declined.Load())
    }
   }
  })
 }
 t.Log("LR910 exact native complete, range and advisory-group fallback bytes")
}
