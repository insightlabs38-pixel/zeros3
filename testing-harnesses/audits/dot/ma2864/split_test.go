package main

import (
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "slices"
 "testing"
)

func TestMA2864NativeSplitRunBinding(t *testing.T){
 useLooseLayout(t,"native mixed-tier persisted locator binding")
 root:=t.TempDir()
 s,e:=OpenStore(root);mustOK(t,e)
 mustOK(t,s.ensureFeature(packHeaderV2Feature))
 const count=32
 keys:=make([][32]byte,count)
 var packID string
 for _,tier:=range []tier{tierHot,tierWarm}{
  dir:=tierPackDir(root,tier);mustOK(t,os.MkdirAll(dir,0755))
  b,e:=s.newPackBuilder(tier,nil,count);mustOK(t,e)
  for i:=range count{
   x:=[]byte(fmt.Sprintf("split run physical identity %d",i))
   keys[i]=sha256.Sum256(x);b.Add(keys[i],x)
  }
  p,r,e:=b.Finish();mustOK(t,e)
  if len(r)!=count||!r[0].v2{t.Fatal("wrong native pack shape")}
  id:=fmt.Sprintf("%x",b.sum)
  if packID!=""&&packID!=id{t.Fatal("physical placement changed the pack ID")}
  packID=id
  mustOK(t,os.Rename(p,filepath.Join(dir,id+packFileSuffix)))
 }
 mustOK(t,s.Close())
 files,e:=listPackInventory(root,storeFormatVersionTiers);mustOK(t,e)
 if len(files)!=2||files[0].t!=tierHot||files[1].t!=tierWarm||files[0].name!=files[1].name{t.Fatal("wrong mixed tier file inventory",files)}
 rs:=newLocRunSet(t.TempDir(),"ma2864",true);defer rs.close()
 mustOK(t,os.MkdirAll(rs.dir,0755))
 var worker packIndexWorker
 add:=func(f packInventoryFile, lo,hi int){
  t.Helper()
  recs:=make([]locRec,count)
  info,a,b,e:=worker.load(f.path,recs,0,f.t);mustOK(t,e)
  if b-a!=count{t.Fatal("wrong loaded locator slice",a,b)}
  v,_,e:=rs.identity(f.t,packID,f.path);mustOK(t,e)
  rows:=recs[a+lo:a+hi]
  groupLocRecs(rows,0)
  name:=rs.newName()
  r,e:=rs.writeRun(name,len(rows),[]locRunPack{{info:info,indexCRC:v.indexCRC,rows:len(rows)}},func(emit func(*locRec)error)error{
   for i:=range rows{if e:=emit(&rows[i]);e!=nil{return e}}
   return nil
  },&rs.man.Clash)
  mustOK(t,e);rs.open[name]=r;rs.man.Runs=append(rs.man.Runs,name)
 }
 // Put actual warm data first, then put the same hot pack in two later runs.
 add(files[1],0,count)
 add(files[0],0,count/2)
 add(files[0],count/2,count)
 compare:=func(in []packInventoryFile,wantP,wantU int){
  t.Helper()
  x,u,e:=rs.bind(in);mustOK(t,e)
  if len(x.packs)!=wantP||len(u)!=wantU{t.Fatalf("unexpected stock coverage %d/%d wanted %d/%d",len(x.packs),len(u),wantP,wantU)}
  for _,bits:=range []int{0,12}{
   y,z,e:=rs.bind(in);mustOK(t,e)
   if bits==12 {
    lookup:=locRunFileFence(in)
    if lookup==nil{continue}
    var runs []*locRun
    for _,name:=range rs.man.Runs{r,e:=rs.runAt(name);mustOK(t,e);runs=append(runs,r)}
    y,z,e=rs.bindFencedRuns(in,runs,lookup);mustOK(t,e)
   }
   if !reflect.DeepEqual(x.packs,y.packs)||!reflect.DeepEqual(u,z)||len(x.levels)!=len(y.levels){t.Fatal("physical membership differs",bits)}
   for i:=range x.levels{
    a,b:=x.levels[i].run,y.levels[i].run
    if a.run!=b.run||a.dropped!=b.dropped||!reflect.DeepEqual(a.bind,b.bind)||!reflect.DeepEqual(a.paths,b.paths){t.Fatal("run ordering differs",bits,i)}
   }
   for _,k:=range keys{if !reflect.DeepEqual(x.best(&k),y.best(&k)){t.Fatal("resolved locator differs",bits,k)}}
  }
 }
 compare(files,2,0)
 reversed:=slices.Clone(files);slices.Reverse(reversed);compare(reversed,2,0)
 stale:=slices.Clone(files);stale[0].path=filepath.Join(root,"nonexistent");compare(stale,1,1)
 add(files[1],0,count)
 compare(files,1,1)
 t.Logf("MA2864 exact native split runs=%d physical same-ID tiers=2 cases=4",len(rs.man.Runs))
}

func TestMA2864FenceScope(t *testing.T){
 files:=make([]packInventoryFile,4096)
 runs:=[]*locRun{{packs:make([]locRunPack,2048)},{packs:make([]locRunPack,2048)}}
 if !locRunFenceWorth(files,runs)||locRunFenceWorth(files,runs[:1])||locRunFenceWorth(files[:4095],runs)||locRunFenceWorth(files,nil){
  t.Fatal("profitability gate widened or missed dense case")
 }
 id:=fmt.Sprintf("%064x",10)
 x:=packInventoryFile{t:tierHot,name:id+packFileSuffix}
 y:=x;y.t=tierWarm
 direct:=locRunFileFence([]packInventoryFile{x,x,y})
 if direct==nil {t.Fatal("sorted two-tier inventory rejected")}
 i,ok:=direct(locPackKey{tierHot,id});if !ok||i!=1{t.Fatal("wrong duplicate ordinal",i,ok)}
 i,ok=direct(locPackKey{tierWarm,id});if !ok||i!=2{t.Fatal("wrong tier ordinal",i,ok)}
 if _,ok=direct(locPackKey{tierCold,id});ok{t.Fatal("unexpected full-key match")}
 if locRunFileFence([]packInventoryFile{y,x})!=nil{t.Fatal("unordered result was not handed to fallback")}
}
