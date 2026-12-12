//go:build linux

package main

import (
 "fmt"
 "maps"
 "os"
 "path/filepath"
 "runtime"
 "testing"
)

func TestMA2363SingletonSnapshot(t *testing.T){
 g1CDCSpecific(t,"layout")
 old:=smallObjectSegments;smallObjectSegments=false
 defer func(){smallObjectSegments=old;ma2363Mode.Store(0)}()
 type result struct{ size,verified,stubs int64; packs,objects,bundles int; sides map[string]string }
 measure:=func(t *testing.T,repIndex,mode,n,size int,bundle,expect bool)result{
  dir,bodies:=df22Store(t,n,size)
  remote:=newDF22Remote(t);df22Init(t,dir,remote,"ma2363")
  s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
  o:=DefaultRemoteOffloadOptions();o.Apply=true
  if bundle{o.BundleBelow,o.BundleTarget=2<<20,5<<20}else{o.BundleBelow=1}
  ma2363Mode.Store(uint32(mode))
  start:=ma2363Prepared.Load()
  var before,after runtime.MemStats;runtime.ReadMemStats(&before)
  cpu:=df72CPU()
  rep,e:=s.remoteOffload(o);mustOK(t,e)
  cpu=df72CPU()-cpu;runtime.ReadMemStats(&after)
  used:=ma2363Prepared.Load()-start
  if rep.Packs==0||rep.Objects==0||rep.VerifyBytes!=rep.ObjectBytes||rep.Remote.PutBytes==0{t.Fatalf("offload verification path absent: %+v",rep)}
  if !bundle && (used>0)!=(expect&&mode==1){t.Fatalf("wrong snapshot selection: %d %+v",used,rep)}
  if bundle && (rep.Bundles<1||used>=uint64(rep.Objects)){t.Fatal("no fallback bundle")}
  if !bundle&&rep.Bundles!=0{t.Fatal("singleton fixture bundled")}
  sides:=map[string]string{}
  paths,e:=filepath.Glob(filepath.Join(tierPackDir(dir,tierCold),"*"+remoteSidecarSuffix));mustOK(t,e)
  for _,f:=range paths{v,e:=os.ReadFile(f);mustOK(t,e);sides[filepath.Base(f)]=string(v)}
  if len(sides)!=rep.Packs{t.Fatal("sidecar count changed")}
  df22ReadAll(t,s,bodies)
  v,e:=s.Verify(true);mustOK(t,e);if !v.OK(){t.Fatalf("deep verify after offload: %+v",v)}
  t.Logf("MA2363 row rep=%d mode=%d n=%d payload=%d bundle=%t packs=%d bytes=%d prepared=%d cpu=%d alloc=%d allocs=%d",repIndex,mode,n,size,bundle,rep.Packs,rep.ObjectBytes,used,cpu,after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs)
  return result{rep.ObjectBytes,rep.VerifyBytes,rep.StubBytes,rep.Packs,rep.Objects,rep.Bundles,sides}
 }
 for _,c:=range []struct{name string;n,size,reps int;bundle,expect bool}{
  {"bounded-single",12,1200000,5,false,true},
  {"large-fallback",4,6_200_000,1,false,false},
  {"bundle-control",8,1200000,1,true,false},
 }{
  t.Run(c.name,func(t *testing.T){
   for rep:=range c.reps{
    var base result
    for a:=range 3{
     m:=(rep+a)%3
     got:=measure(t,rep,m,c.n,c.size,c.bundle,c.expect)
     if a==0{base=got;continue}
     if base.size!=got.size||base.verified!=got.verified||base.stubs!=got.stubs||base.packs!=got.packs||base.objects!=got.objects||base.bundles!=got.bundles||!maps.Equal(base.sides,got.sides){
      t.Fatal(fmt.Errorf("snapshot changed verified plans or sidecars in rep %d arm %d",rep,m))
     }
    }
   }
  })
 }
}
