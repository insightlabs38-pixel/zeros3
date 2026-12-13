package main

import (
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "testing"
 "time"
)

func ma2854CheckBind(t *testing.T, rs *locRunSet, in []packInventoryFile) {
 t.Helper()
 x,xr,e:=rs.bind(in);mustOK(t,e)
 y,yr,e:=rs.ma2854Bind(in);mustOK(t,e)
 if !reflect.DeepEqual(x.packs,y.packs)||!reflect.DeepEqual(xr,yr)||len(x.levels)!=len(y.levels){t.Fatalf("pack inventory mismatch %d/%d %d/%d %d/%d",len(x.packs),len(y.packs),len(xr),len(yr),len(x.levels),len(y.levels))}
 for i:=range x.levels{
  a,b:=x.levels[i].run,y.levels[i].run
  if a.run!=b.run||a.dropped!=b.dropped||!reflect.DeepEqual(a.bind,b.bind)||!reflect.DeepEqual(a.paths,b.paths){t.Fatalf("ordered bind mismatch at run %d",i)}
 }
}

func TestMA2854NativeBind(t *testing.T) {
 if os.Getenv("MA2777_ARCHIVES")==""{t.Skip("release data absent")}
 useLooseLayout(t,"one record per physical pack to price bind metadata")
 const n=4096
 raw:=ma2777SourceCorpus(t,os.Getenv("MA2777_ARCHIVES"))
 root:=t.TempDir()
 s,e:=OpenStore(root);mustOK(t,e)
 mustOK(t,s.ensureFeature(packHeaderV2Feature))
 dst:=tierPackDir(root,tierHot);mustOK(t,os.MkdirAll(dst,0755))
 for i:=0;i<n;i++{
  b,e:=s.newPackBuilder(tierHot,nil,1);mustOK(t,e)
  p:=raw[i*64:(i+1)*64];b.Add(sha256.Sum256(p),p)
  f,r,e:=b.Finish();mustOK(t,e)
  if len(r)!=1||!r[0].v2{t.Fatal("bad native pack geometry")}
  mustOK(t,os.Rename(f,filepath.Join(dst,fmt.Sprintf("%x",b.sum)+packFileSuffix)))
 }
 mustOK(t,s.Close())
 all,e:=listPackInventory(root,storeFormatVersionTiers-1);mustOK(t,e)
 if len(all)!=n{t.Fatal("wrong inventory",len(all))}
 for i:=range all{all[i].hint=1}
 for _,lane:=range []struct{name string; coverage int}{{"dense",n},{"sparse",128},{"empty",0}}{
  t.Run(lane.name,func(t *testing.T){
   locRoot:=t.TempDir()
   seed:=newLocRunSet(locRoot,"ma2854",true)
   if lane.coverage>0{
    half:=lane.coverage/2
    mustOK(t,seed.build(all[:half]));mustOK(t,seed.build(all[half:lane.coverage]))
    if len(seed.man.Runs)!=2{t.Fatal("expected two native runs")}
   }
   seed.close()
   rs:=newLocRunSet(locRoot,"ma2854",false)
   defer rs.close()
   ma2854CheckBind(t,rs,all)
   if lane.coverage>0{
    changed:=append(append([]packInventoryFile{},all[1:lane.coverage]...),all[lane.coverage:]...)
    duplicate:=changed[0];duplicate.path=filepath.Join(locRoot,"absent")
    changed=append(changed,duplicate)
    ma2854CheckBind(t,rs,changed)
    changed[len(changed)-1]=changed[1]
    ma2854CheckBind(t,rs,changed)
   }
   for _,mode:=range []string{"warm","fresh-identity"}{
    for pair:=range 7{
     for order:=range 2{
      candidate:=(pair+order)%2==1
      bind:=rs.bind;arm:="stock"
      if candidate{bind=rs.ma2854Bind;arm="ordinal"}
      runtime.GC()
      var a,z runtime.MemStats;runtime.ReadMemStats(&a)
      start,w:=df72CPU(),time.Now()
      for rep:=0;rep<4;rep++{
       if mode=="fresh-identity"{rs.ident=make(map[locPackKey]packIndexIdentity)}
       st,u,e:=bind(all);mustOK(t,e)
       if len(st.packs)!=lane.coverage||len(u)!=n-lane.coverage{t.Fatal("bind count",len(st.packs),len(u))}
      }
      cpu,wall:=df72CPU()-start,time.Since(w);runtime.ReadMemStats(&z)
      t.Logf("MA2854 lane=%s mode=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d",lane.name,mode,pair,arm,cpu.Nanoseconds(),wall.Nanoseconds(),z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs)
     }
    }
   }
  })
 }
}
