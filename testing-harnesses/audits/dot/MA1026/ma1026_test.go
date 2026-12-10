package main
import(
 "bytes"
 "math/rand/v2"
 "os"
 "sort"
 "sync/atomic"
 "testing"
 "time"
)
var ma1026Guard,ma1026PackCalls,ma1026PackBytes atomic.Int64
func ma1026P95(x []int64)int64{
 sort.Slice(x,func(i,j int)bool{return x[i]<x[j]})
 return x[(len(x)*95+99)/100-1]
}
func TestMA1026NativeTranslationTradeoff(t *testing.T){
 g1CDCSpecific(t,"cdcref")
 for _,f:=range []struct{family,base,target string}{
  {"jq","jq-1.7.tar.gz","jq-1.8.1.tar.gz"},
  {"nginx","release-1.26.3.tar.gz","release-1.29.4.tar.gz"},
 }{
  t.Run(f.family,func(t *testing.T){
   dir:="../../ma849/archives/"
   base,e:=os.ReadFile(dir+f.base);mustOK(t,e)
   target,e:=os.ReadFile(dir+f.target);mustOK(t,e)
   cases:=[]struct{mode string;guard int64}{{"relative",0},{"direct",0},{"relative",16},{"relative",64},{"relative",0}}
   for round:=range 3{for j:=range cases{
    arm:=(j+round)%len(cases)
    c:=cases[arm];ma1026Guard.Store(c.guard)
    l:=newAuthLab(t);l.s.writeBinaryManifests=true
    l.put("base",base);l.put("target",target)
    mustOK(t,l.s.ensureFeature(agFeature))
    q,e:=prepareCompiledAuthority(t.Context(),l.man("base"),l.man("target"),base,target,c.mode);mustOK(t,e)
    rep,e:=unmarshalRep(q.records[q.root.Rep],repProdLimits);mustOK(t,e)
    pp,e:=parseDeflateTranslate(rep.Recipe);mustOK(t,e)
    var trans int
    for _,x:=range pp.index.Frames{if !x.Raw{trans++}}
    mustOK(t,l.s.stageCompiledAuthority(t.Context(),q,0))
    rec:=&authRecord{SHA:q.root.ObjSHA,Size:q.root.ObjSize,Gen:1,Form:authFormRep,Root:q.root}
    _,_,e=l.s.authProve(rec,8);mustOK(t,e)
    mustOK(t,l.s.authPublish(rec))
    _,e=l.s.finishAuthorityArchive(t.Context(),0);mustOK(t,e)
    l.close()
    total,packs,_:=fb13Allocation(t,l.dir)
    if packs==0{t.Fatal("packed files not present")}
    l.open()
    read:=gf2SignedReader(t,l)
    if got:=read("target",0,0);!bytes.Equal(got,target){t.Fatal("packed translation root differs")}
    t.Logf("MA1026 storage=%s round=%d arm=%d translated=%d frames=%d total=%d packs=%d id=%x",f.family,round,arm,trans,len(pp.index.Frames),total,packs,q.root.Rep)
    for _,n:=range []int{100,4096,65536}{
     const draws=48
     rng:=rand.New(rand.NewPCG(913,uint64(n)))
     ps,bs,lat:=make([]int64,0,draws),make([]int64,0,draws),make([]int64,0,draws)
     for i:=range draws{
      off:=rng.IntN(len(target)-n+1)
      if i%4==0{off=(len(target)-n)*i/draws}
      a,b:=ma1026PackCalls.Load(),ma1026PackBytes.Load()
      route:=l.s.rep.rangeReads.Load()
      start:=time.Now()
      out:=read("target",off,n)
      lat=append(lat,time.Since(start).Nanoseconds())
      if !bytes.Equal(out,target[off:off+n])||l.s.rep.rangeReads.Load()!=route+1{t.Fatal("native exact range failed")}
      ps=append(ps,ma1026PackCalls.Load()-a)
      bs=append(bs,ma1026PackBytes.Load()-b)
     }
     t.Logf("MA1026 signed=%s round=%d arm=%d size=%d p95_calls=%d p95_pack_bytes=%d p95_time=%d",f.family,round,arm,n,ma1026P95(ps),ma1026P95(bs),ma1026P95(lat))
    }
    l.close()
    mustOK(t,os.RemoveAll(l.dir)) // this arm's disposable test store only
   }}
  })
 }
 ma1026Guard.Store(0)
}
