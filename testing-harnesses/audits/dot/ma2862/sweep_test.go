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

func ma2862CheckBind(t *testing.T, rs *locRunSet, in []packInventoryFile, bits int) {
 t.Helper()
 x,xr,e:=rs.bind(in);mustOK(t,e)
 y,yr,e:=rs.ma2862Bind(in,bits);mustOK(t,e)
 if !reflect.DeepEqual(x.packs,y.packs)||!reflect.DeepEqual(xr,yr)||len(x.levels)!=len(y.levels){t.Fatalf("pack inventory mismatch %d/%d %d/%d %d/%d",len(x.packs),len(y.packs),len(xr),len(yr),len(x.levels),len(y.levels))}
 for i:=range x.levels{
  a,b:=x.levels[i].run,y.levels[i].run
  if a.run!=b.run||a.dropped!=b.dropped||!reflect.DeepEqual(a.bind,b.bind)||!reflect.DeepEqual(a.paths,b.paths){t.Fatalf("ordered bind mismatch at run %d",i)}
 }
}

func TestMA2862NativeSweep(t *testing.T) {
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
 for _,lane:=range []struct{name string; coverage int}{{"dense",n},{"half",n/2},{"sparse",128}}{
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
   for _,bits:=range []int{0,1,12}{ma2862CheckBind(t,rs,all,bits)}
   if lane.coverage>0{
    changed:=append(append([]packInventoryFile{},all[1:lane.coverage]...),all[lane.coverage:]...)
    duplicate:=changed[0];duplicate.path=filepath.Join(locRoot,"absent")
    changed=append(changed,duplicate)
    for _,bits:=range []int{0,1,12}{ma2862CheckBind(t,rs,changed,bits)}
    changed[len(changed)-1]=changed[1]
    for _,bits:=range []int{0,1,12}{ma2862CheckBind(t,rs,changed,bits)}
   }
   duplicate:=make([]packInventoryFile,0,len(all)+1)
   duplicate=append(duplicate,all[0],all[0])
   duplicate[1].path=filepath.Join(locRoot,"sorted-absent")
   duplicate=append(duplicate,all[1:]...)
   ma2862CheckBind(t,rs,duplicate,12)
   duplicate[1].path=duplicate[0].path
   ma2862CheckBind(t,rs,duplicate,12)
   invalid:=append([]packInventoryFile(nil),all...)
   invalid[0].name="A"+invalid[0].name[1:]
   for _,bits:=range []int{1,12}{ma2862CheckBind(t,rs,invalid,bits)}
   for _,mode:=range []string{"warm","fresh-identity"}{
    for pair:=range 7{
     for order:=range 3{
      candidate:=(pair+order)%3
      bind:=rs.bind;arm:="stock"
      if candidate==1{bind=func(q []packInventoryFile)(*packState,[]packInventoryFile,error){return rs.ma2857Bind(q,12)};arm="fence"}
      if candidate==2{bind=func(q []packInventoryFile)(*packState,[]packInventoryFile,error){return rs.ma2862Bind(q,12)};arm="sweep"}
      runtime.GC()
      var a,z runtime.MemStats;runtime.ReadMemStats(&a)
      start,w:=df72CPU(),time.Now()
      for rep:=0;rep<4;rep++{
       if mode=="fresh-identity"{rs.ident=make(map[locPackKey]packIndexIdentity)}
       st,u,e:=bind(all);mustOK(t,e)
       if len(st.packs)!=lane.coverage||len(u)!=n-lane.coverage{t.Fatal("bind count",len(st.packs),len(u))}
      }
      cpu,wall:=df72CPU()-start,time.Since(w);runtime.ReadMemStats(&z)
      t.Logf("MA2862 lane=%s mode=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d",lane.name,mode,pair,arm,cpu.Nanoseconds(),wall.Nanoseconds(),z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs)
     }
    }
   }
  })
 }
}
