package main
import (
 "bytes"
 "context"
 "os"
 "path/filepath"
 "runtime"
 "sync/atomic"
 "testing"
 "time"
)
const ma3844Mode = 3
var ma3904Physical atomic.Bool

func TestMA3916PublicDenseCAR(t *testing.T) {
 defer ma3904Physical.Store(false)
 for _,name:=range []string{"sample-v1.car","sample-wrapped-v2.car","sample-v2-indexless.car"}{
  t.Run(name,func(t *testing.T){
   raw,e:=os.ReadFile(filepath.Join(os.Getenv("MA3916_ASSETS"),name));mustOK(t,e)
   l:=newAuthLab(t);l.put(name,raw)
   mc:=map[[32]byte][]byte{}
   root,_,e:=l.s.repConstructMem(l.man(name),bytes.NewReader(raw),nil,0,true,mc);mustOK(t,e)
   rep,e:=unmarshalRep(mc[root.Rep],repProdLimits);mustOK(t,e)
   if rep.Kind!=repKindCAR{t.Fatal("holdout did not choose native CAR")}
   mustOK(t,l.s.repStageMem(root,mc))
   h:=sha256Sum(raw);old,e:=l.s.authLoad(h);mustOK(t,e)
   gen:=uint64(1);if old!=nil{gen=old.Gen+1}
   rec:=&authRecord{SHA:h,Size:int64(len(raw)),Form:authFormRep,Gen:gen,Root:root}
   _,_,e=l.s.authProveContext(context.Background(),rec,nil,0);mustOK(t,e)
   mustOK(t,l.s.authPublish(rec))
   r,e:=l.s.reachabilityScan(false,nil);mustOK(t,e)
   if !r.OK(){t.Fatal("holdout liveness")}
   _,e=l.s.compactLive(r.liveSet(),compactOptions{TargetBytes:1<<20,MinBytes:1});mustOK(t,e)
   l.s.SetAuthorityCache(0)
   read:=gf2SignedReader(t,l)
   tr:=&packTrace{};l.s.packTrace=tr
   for _,whole:=range []bool{false,true}{
    rounds:=7;if testRace{rounds=2}
    for j:=range rounds{
     for i:=range 2{
      ma3904Physical.Store((j+i)%2==1)
      br,bb,bc:=tr.ReadAts.Load(),tr.StoredBytes.Load(),tr.Chunks.Load()
      var a,b runtime.MemStats
      runtime.ReadMemStats(&a);start:=time.Now()
      rr,fb:=l.s.auth.rangeReads.Load(),l.s.auth.fallbacks.Load()
      var got,want []byte
      if whole{got=read(name,0,0);want=raw}else{
        off:=len(raw)/3+17;got=read(name,off,128);want=raw[off:off+128]
      }
      ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
      if !bytes.Equal(got,want)||l.s.auth.fallbacks.Load()!=fb||(!whole&&l.s.auth.rangeReads.Load()-rr!=1){t.Fatal("signed native CAR bytes or routing changed")}
      if whole&&(tr.ReadAts.Load()==br||tr.StoredBytes.Load()==bb){t.Fatal("packed whole replay not measured")}
      t.Logf("MA3916 price name=%s whole=%t physical-sort=%t round=%d ns=%d alloc=%d calls=%d bytes=%d records=%d",name,whole,ma3904Physical.Load(),j,ns,b.TotalAlloc-a.TotalAlloc,tr.ReadAts.Load()-br,tr.StoredBytes.Load()-bb,tr.Chunks.Load()-bc)
     }
    }
   }
   t.Logf("MA3916 exact: %s native signed cold whole and clip",name)
  })
 }
}
