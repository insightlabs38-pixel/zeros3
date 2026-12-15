package main
import(
 "bytes"
 "context"
 "testing"
)
func TestMA3357SharedPublicationWindow(t *testing.T){
 defer ma3344Mode.Store(0)
 defer func(){ma3357FirstPayload=nil}()
 l:=newAuthLab(t)
 older,base,target:=df16History(29,1<<20)
 for _,b:=range [][]byte{older,base}{_,e:=g1Pin(l.s,b);mustOK(t,e)}
 blob:=df29Encode(t,[][]byte{base,older},target,true)
 h,more,e:=xdParseHeader(blob)
 if more||e!=nil{t.Fatal("bad native header",more,e)}
 rec:=&authRecord{SHA:sha256Sum(target),Size:int64(len(target)),Form:authFormDelta,Gen:1,Depth:1,Bases:h.bases}
 rec.Pieces,e=l.s.authWritePieces(context.Background(),blob);mustOK(t,e)
 mustOK(t,l.s.authPublish(rec))
 for _,m:=range []int32{0,2,4}{
  first,peer:=l.s.newAuthScanCtx(),l.s.newAuthScanCtx()
  fp:=newAuthPiecePool(64<<20);first.fp,peer.fp=fp,fp
  a,e:=first.newDelta(rec,1);mustOK(t,e)
  b,e:=peer.newDelta(rec,1);mustOK(t,e)
  d,other:=a.(*authDeltaBody),b.(*authDeltaBody)
  if len(d.pf)<8{t.Fatal("fixture lacks eight eligible independent programs",len(d.pf))}
  once:=0
  ma3357FirstPayload=func(){
    once++
    if once!=1{return}
    // Put real decoded frames into the shared pool between the
    // first selected read and the actual acquisition of its payload.
    for _,i:=range other.pf[1:]{
      _,e:=other.loadFrame(i);mustOK(t,e)
      if !fp.hasFrame(authFrameKey{rec.SHA,rec.Gen,int32(i)}){t.Fatal("peer program not shared",i)}
    }
  }
  ma3344Mode.Store(m);ma3344Reads.Store(0)
  d.prefetchFrames(0,len(d.hdr.frames)-1)
  n:=ma3344Reads.Load()
  ma3357FirstPayload=nil
  expected:=int64(1)
  if m==2{expected=8}
  if n!=expected{t.Fatalf("wrong controlled acquisition count mode=%d got=%d want=%d",m,n,expected)}
  out:=make([]byte,len(target));k,e:=d.ReadAt(out,0)
  if e!=nil||k!=len(out)||!bytes.Equal(target,out){t.Fatal("returned bytes changed",m,k,e)}
  first.close();peer.close()
  t.Logf("MA3357 sample mode=%d acquired=%d peer_programs=%d",m,n,len(d.pf)-1)
 }
 t.Log("MA3357 exact real shared-pool publication and demand bytes")
}
