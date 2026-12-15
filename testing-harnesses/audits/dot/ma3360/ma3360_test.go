package main

import(
 "bytes"
 "context"
 "testing"
)

func TestMA3360VerifiedWholePayloads(t *testing.T){
 defer ma3344Mode.Store(0)
 observed:=0
 for _,family:=range []string{"json","reloc","no-lzrc"}{
  t.Run(family,func(t *testing.T){
   l:=newAuthLab(t)
   older,base,want:=df16History(29,1<<20)
   bases:=[][]byte{base,older}
   if family=="reloc"{base,want=df25Reloc(29,600<<10);bases=[][]byte{base}}
   for _,v:=range bases{_,e:=g1Pin(l.s,v);mustOK(t,e)}
   blob:=df29Encode(t,bases,want,family!="no-lzrc")
   h,more,e:=xdParseHeader(blob)
   if more||e!=nil{t.Fatal("invalid header",more,e)}
   rec:=&authRecord{SHA:sha256Sum(want),Size:int64(len(want)),Form:authFormDelta,Gen:1,Depth:1,Bases:h.bases}
   rec.Pieces,e=l.s.authWritePieces(context.Background(),blob);mustOK(t,e)
   mustOK(t,l.s.authPublish(rec))
   for _,sparse:=range []bool{false,true}{
    var stockN,stockB,stockF int64
    for _,m:=range []int32{2,5}{
     c:=l.s.newAuthScanCtx();c.sparse,c.ranged=sparse,sparse
     d,e:=c.newDelta(rec,1);mustOK(t,e)
     out:=make([]byte,len(want))
     ma3344Mode.Store(m);ma3344Reads.Store(0);ma3360Reused.Store(0);ma3360ScratchBytes.Store(0)
     b0,f0:=c.st.pieceBytes.Load(),c.st.pieceReads.Load()
     n,e:=d.ReadAt(out,0)
     pieces,fetch:=c.st.pieceReads.Load()-f0,c.st.pieceBytes.Load()-b0
     raw,used,scratch:=ma3344Reads.Load(),ma3360Reused.Load(),ma3360ScratchBytes.Load()
     c.close()
     if e!=nil||n!=len(out)||!bytes.Equal(out,want){t.Fatal("authoritative bytes changed",m,sparse,n,e)}
     if m==2{stockN,stockB,stockF=raw,fetch,pieces}
     if m==5&&(raw+used!=stockN||fetch!=stockB||pieces!=stockF){t.Fatal("unaccounted reads or CAS changes",raw,used,stockN,fetch,stockB,pieces,stockF)}
     if (m==2||sparse||family=="no-lzrc")&&used!=0{t.Fatal("borrow out of scope",m,sparse,family,used)}
     observed+=int(used)
     t.Logf("MA3360 sample family=%s sparse=%v mode=%d copied_reads=%d borrowed=%d scratch_bytes_avoided=%d received_bytes=%d piece_fetches=%d",family,sparse,m,raw,used,scratch,fetch,pieces)
    }
   }
  })
 }
 if observed==0{t.Fatal("no positive whole-piece coverage")}
 t.Log("MA3360 exact checks on borrowed native program payloads and scoped fallback")
}
