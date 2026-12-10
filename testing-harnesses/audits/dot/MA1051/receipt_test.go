package main

import("testing";"bytes";"compress/gzip";"io";"os";"fmt";"context";"time";"runtime";"crypto/sha256")
func ma1051Load(t *testing.T,f string) []byte {
 d,e:=os.Open("../../ma849/archives/"+f);if e!=nil{t.Fatal(e)}
 g,e:=gzip.NewReader(d);if e!=nil{t.Fatal(e)}
 b,e:=io.ReadAll(io.LimitReader(g,13<<20));g.Close();d.Close();if e!=nil{t.Fatal(e)}
 return b
}
func ma1051Reset(mode int64) {
 ma1051Mode.Store(mode);ma1051Frames.Store(0);ma1051Logical.Store(0);ma1051PackCalls.Store(0);ma1051PackBytes.Store(0);ma1051Sorts.Store(0)
}
func TestMA1051NativeWhole(t *testing.T) {
 oldA,oldB:=authWindowMin,authWindowSize
 defer func(){authWindowMin,authWindowSize=oldA,oldB}()
 authWindowMin,authWindowSize=1<<20,1<<20
 for _,f:=range [][3]string{{"nginx","release-1.26.3.tar.gz","release-1.29.4.tar.gz"},{"curl","curl-8_15_0.tar.gz","curl-8_17_0.tar.gz"},{"jq","jq-1.7.tar.gz","jq-1.8.1.tar.gz"}} {
  a,b:=ma1051Load(t,f[1]),ma1051Load(t,f[2])
  l:=newAuthLab(t);l.s.writeBinaryManifests=true;l.put("base",a);l.put("target",b)
  ma1051Reset(0)
  ma1051Materialize(t,l,a,b)
  if _,e:=l.s.finishAuthorityArchive(context.Background(),0);e!=nil{t.Fatal(e)}
  l.close()
  // Keep the same content, layout and pack bytes for all arms; reopen per
  // arm so body caches never decide the comparison.
  for round:=range 3 {
   for _,mode:=range [][]int64{{0,1,2,0},{2,0,0,1},{1,0,2,0}}[round] {
    l.open();read:=gf2SignedReader(t,l);ma1051Reset(mode)
    var m,n runtime.MemStats;runtime.ReadMemStats(&m);at:=time.Now()
    rec,e:=l.s.authLoad(sha256.Sum256(b));if e!=nil||rec==nil{t.Fatal("materialized record missing",e)}
    if _,_,e=l.s.authProve(rec,0);e!=nil{t.Fatal("packed authority proof differs",e)}
    dt:=time.Since(at);runtime.ReadMemStats(&n)
    frames,sorts,br,c,p:=ma1051Frames.Load(),ma1051Sorts.Load(),ma1051Logical.Load(),ma1051PackCalls.Load(),ma1051PackBytes.Load()
    if frames==0||c==0{t.Fatalf("missing packed window base case %s f=%d c=%d",f[0],frames,c)}
    t.Logf("MA1051 shape=%s round=%d mode=%d frames=%d sorts=%d logical=%d calls=%d pack=%d allocated=%d ns=%d",f[0],round,mode,frames,sorts,br,c,p,n.TotalAlloc-m.TotalAlloc,dt.Nanoseconds())
    ma1051Reset(mode)
    if !bytes.Equal(read("target",0,0),b){t.Fatal("signed whole response bytes differ")}
    for _,off:=range []int{5,1<<20-111,len(b)-5199} {
     if !bytes.Equal(read("target",off,4096),b[off:off+4096]){t.Fatal("signed range response bytes differ")}
    }
    if ma1051Sorts.Load()!=0{t.Fatal("partial path should not reorder")}
    l.close()
   }
  }
  if e:=os.RemoveAll(l.dir);e!=nil{t.Fatal(e)}
 }
}
var _=fmt.Sprintf

func ma1051Materialize(t *testing.T,l *authLab,a,b []byte) {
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
