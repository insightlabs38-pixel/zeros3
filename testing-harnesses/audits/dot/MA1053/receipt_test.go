package main

import("testing";"bytes";"compress/gzip";"io";"os";"fmt";"context";"time";"runtime";"crypto/sha256";"sync/atomic";"slices")
var ma1053Mode,ma1053Frames,ma1053Logical,ma1053PackCalls,ma1053PackBytes,ma1053Views atomic.Int64
func ma1053Load(t *testing.T,f string) []byte {
 d,e:=os.Open(f);if e!=nil{t.Fatal(e)}
 g,e:=gzip.NewReader(d);if e!=nil{t.Fatal(e)}
 b,e:=io.ReadAll(io.LimitReader(g,11<<20));g.Close();d.Close();if e!=nil{t.Fatal(e)}
 return b
}
func ma1053Reset(mode int64) {
 ma1053Mode.Store(mode)
 for _,z:=range []*atomic.Int64{&ma1053Frames,&ma1053Logical,&ma1053PackCalls,&ma1053PackBytes,&ma1053Views}{z.Store(0)}
}
func TestMA1053PackedPages(t *testing.T) {
 oldA,oldB:=authWindowMin,authWindowSize
 defer func(){authWindowMin,authWindowSize=oldA,oldB}()
 authWindowMin,authWindowSize=1<<20,1<<20
 for _,f:=range []string{"git","libarchive","random"} {
  var a,b []byte
  if f=="random" {
   ab:=authHistory(11531,2,9<<20);a,b=ab[0],ab[1]
  } else {
   a=ma1053Load(t,"../../ma808/inputs/"+f+".tar.gz")
   b=slices.Clone(a)
   for j:=17836;j<len(b);j+=50051 {
    for k:=j;k<min(len(b),j+6128);k+=29 {b[k]^=byte(j+k)}
   }
  }
  l:=newAuthLab(t);l.s.writeBinaryManifests=true;l.put("base",a);l.put("target",b)
  ma1053Reset(0)
  ma1053Materialize(t,l,a,b)
  if _,e:=l.s.finishAuthorityArchive(context.Background(),0);e!=nil{t.Fatal(e)}
  l.close()
  for round:=range 3 {
   for _,mode:=range [][]int64{{0,16,32,128,0},{0,128,32,16,0},{0,32,16,128,0}}[round] {
    l.open();read:=gf2SignedReader(t,l);ma1053Reset(mode)
    var m,n runtime.MemStats;runtime.ReadMemStats(&m);at:=time.Now()
    rec,e:=l.s.authLoad(sha256.Sum256(b));if e!=nil||rec==nil{t.Fatal("materialized record missing",e)}
    if _,_,e=l.s.authProve(rec,0);e!=nil{t.Fatal("packed authority proof differs",e)}
    dt:=time.Since(at);runtime.ReadMemStats(&n)
    fr,vs,br,c,p:=ma1053Frames.Load(),ma1053Views.Load(),ma1053Logical.Load(),ma1053PackCalls.Load(),ma1053PackBytes.Load()
    if fr==0||vs!=1||c==0{t.Fatalf("missing packed window base case %s f=%d views=%d c=%d",f,fr,vs,c)}
    t.Logf("MA1053 shape=%s round=%d kib=%d frames=%d logical=%d calls=%d pack=%d allocated=%d ns=%d",f,round,mode,fr,br,c,p,n.TotalAlloc-m.TotalAlloc,dt.Nanoseconds())
    ma1053Reset(mode)
    if !bytes.Equal(read("target",0,0),b){t.Fatal("signed whole response bytes differ")}
    for _,off:=range []int{5,1<<20-111,len(b)-5199} {
     if !bytes.Equal(read("target",off,4096),b[off:off+4096]){t.Fatal("signed range response bytes differ")}
    }
    if ma1053Views.Load()!=0{t.Fatal("sparse path unexpectedly used whole page view")}
    l.close()
   }
  }
  if e:=os.RemoveAll(l.dir);e!=nil{t.Fatal(e)}
 }
}
var _=fmt.Sprintf

func ma1053Materialize(t *testing.T,l *authLab,a,b []byte) {
 // The natural candidate need not win admission. For this read-path
 // attribution, explicitly publish a native verified windowed fixture.
 t.Helper()
 sa,sb:=sha256.Sum256(a),sha256.Sum256(b)
 if e:=l.s.authEnsurePin(&authObj{sha:sa,man:l.man("base")});e!=nil{t.Fatal(e)}
 p:=dwDcoreDefaultWParams();p.Window=1<<20;p.Segment=32<<10;p.Anchor.MaxAnchors=1<<19
 p.Coded,p.Resid,p.Demote=true,true,true;p.Workers=4
 r,y:=bytes.NewReader(a),bytes.NewReader(b)
 x,e:=dwDcoreBuildWIndex(r,int64(len(a)),p.Anchor,p.Workers,&sa);if e!=nil{t.Fatal(e)}
 out:=l.s.newAuthPieceWriter();defer out.abort()
 if _,e=dwDcoreWEncode(out,y,int64(len(b)),r,int64(len(a)),x,p);e!=nil{t.Fatal(e)}
 pieces,e:=out.finish();if e!=nil{t.Fatal(e)}
 rec:=&authRecord{SHA:sb,Size:int64(len(b)),Gen:1,Form:authFormDelta,Depth:1,Bases:[]xdBaseRef{{sa,int64(len(a))}},Pieces:pieces}
 if _,_,e=l.s.authProve(rec,2);e!=nil{t.Fatal(e)}
 if e=l.s.authPublish(rec);e!=nil{t.Fatal(e)}
}
