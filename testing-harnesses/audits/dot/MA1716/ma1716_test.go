package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "testing"
)
func TestMA1716ReconstructionNativeHeaderGeometry(t *testing.T){
 const window=int64(1)<<reconWindow
 for _,v2:=range []bool{false,true}{
  t.Run(fmt.Sprint(v2),func(t *testing.T){
   format:="1";if v2{format=""};t.Setenv("ZEROS3_PACK_FORMAT",format)
   diffs:=0
   for _,off:=range []int64{-48,-42,-28,-16,-1,0,1,8,16,28,39,44}{
    s,e:=OpenStore(t.TempDir());mustOK(t,e)
    if s.packFormatV2()!=v2{t.Fatal("wrong native writer")}
    filler:=bytes.Repeat([]byte{117},int(window+off-packHeaderSize-packRecHdr(v2)))
    payload:=bytes.Repeat([]byte{13},1024)
    x,y:=sha256.Sum256(filler),sha256.Sum256(payload)
    b,e:=s.newPackBuilder(tierHot,nil,2);mustOK(t,e)
    b.Add(x,filler);b.Add(y,payload)
    path,entries,e:=b.Finish();mustOK(t,e)
    p,e:=s.publishPack(tierHot,path,entries);mustOK(t,e)
    _,checked,e:=verifyPackFile(p.path);mustOK(t,e)
    if len(checked)!=2{t.Fatal("unexpected audited pack")}
    st:=s.packSnap()
    loc,ok:=st.lookup(y);if !ok{t.Fatal("no exact native locator")}
    body,e:=st.readPacked(y,loc);mustOK(t,e);if !bytes.Equal(body,payload){t.Fatal("pack replay differs")}
    target:=entries[1]
    inFile:=int64(target.off)-target.recHdr()
    realWindows:=float64(((int64(target.off)+int64(target.stored)-1)>>reconWindow)-(inFile>>reconWindow)+1)
    f:=&reconFamily{pieces:map[[32]byte]*reconPiece{x:{},y:{}},probes:[][][32]byte{{y}}}
    order:=[][32]byte{x,y}
    now,plan:=s.reconEstimate(f,order)
    fixedNow,fixedPlan:=s.ma1716Estimate(f,order)
    if fixedNow!=realWindows||fixedPlan!=realWindows{t.Fatalf("v2=%v offset=%d: want %g actual %g/%g",v2,off,realWindows,fixedNow,fixedPlan)}
    if now!=realWindows||plan!=realWindows{diffs++}
    mustOK(t,s.Close())
    t.Logf("MA1716 row v2=%v near_boundary=%d native=%g stock_current=%g stock_plan=%g",v2,off,realWindows,now,plan)
   }
   if v2!=(diffs>0){t.Fatalf("wrong geometry sensitivity: %d",diffs)}
  })
 }
}
