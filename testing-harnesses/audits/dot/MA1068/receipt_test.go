package main

import("testing";"bytes";"encoding/json";"context";"crypto/sha256";"runtime";"time";"os")
func TestMA1068PackedWindowReuse(t *testing.T) {
 oldA,oldB:=authWindowMin,authWindowSize
 defer func(){authWindowMin,authWindowSize=oldA,oldB}()
 authWindowMin,authWindowSize=1<<20,256<<10
 for _,price:=range []bool{false,true}{
  v:=authHistory(85649,3,6<<20)
  var want [32]byte
  for round:=range 3{
   for _,m:=range [][]int64{{0,8<<20,0},{8<<20,0,0},{0,0,8<<20}}[round]{
    l:=newAuthLab(t);l.s.writeBinaryManifests=true
    for i,b:=range v {l.put(string(rune('a'+i)),b)}
    if _,e:=l.s.finishAuthorityArchive(context.Background(),0);e!=nil{t.Fatal(e)}
    l.close();l.open()
    ma1068Limit.Store(m)
    ma1068Builds.Store(0);ma1068Sizing.Store(0);ma1068Writes.Store(0);ma1068Reused.Store(0);ma1068Staged.Store(0)
    var x,y runtime.MemStats;runtime.ReadMemStats(&x);at:=time.Now()
    rep:=l.migrate(AuthPolicy{Order:"oldest",MinSaving:.03,MaxDepth:1,Workers:2,WindowKiB:256,SegmentKiB:32,MaxReadAmp:-1,PriceCurrentStorage:price})
    dt:=time.Since(at);runtime.ReadMemStats(&y)
    var pieces [][]authPiece
    for _,b:=range v {
     r,e:=l.s.authLoad(sha256.Sum256(b));if e!=nil{t.Fatal(e)}
     if r!=nil&&r.Form==authFormDelta {pieces=append(pieces,r.Pieces)}
    }
    if len(pieces)<1||ma1068Sizing.Load()==0{t.Fatalf("fixture not admitted result=%+v",rep.Plans)}
    enc,e:=json.Marshal(pieces);if e!=nil{t.Fatal(e)};sha:=sha256.Sum256(enc)
    if want==([32]byte{}){want=sha}
    if sha!=want{t.Fatal("physical piece names or lengths changed")}
    if m>0&&ma1068Reused.Load()==0{t.Fatal("expected prepared reuse")}
    if _,e=l.s.finishAuthorityArchive(context.Background(),0);e!=nil{t.Fatal(e)}
    l.close();l.open();read:=gf2SignedReader(t,l)
    for i,b:=range v {if !bytes.Equal(read(string(rune('a'+i)),0,0),b)||!bytes.Equal(read(string(rune('a'+i)),49117,4096),b[49117:49117+4096]){t.Fatal("signed body differs")}}
    t.Logf("MA1068 price=%v r=%d limit=%d index=%d sizing=%d writes=%d staged=%d reuses=%d alloc=%d ns=%d hash=%x",price,round,m,ma1068Builds.Load(),ma1068Sizing.Load(),ma1068Writes.Load(),ma1068Staged.Load(),ma1068Reused.Load(),y.TotalAlloc-x.TotalAlloc,dt.Nanoseconds(),sha)
    l.close();if e=os.RemoveAll(l.dir);e!=nil{t.Fatal(e)}
   }
  }
 }
}
