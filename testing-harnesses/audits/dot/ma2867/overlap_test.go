package main

import (
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestMA2867RepeatedDescriptorBind(t *testing.T) {
 if os.Getenv("MA2777_ARCHIVES")==""{t.Skip("release corpus absent")}
 useLooseLayout(t,"native packs with split persisted runs")
 raw:=ma2777SourceCorpus(t,os.Getenv("MA2777_ARCHIVES"))
 dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.ensureFeature(packHeaderV2Feature))
 const n=4096; const of=128;const width=32
 packDir:=tierPackDir(dir,tierHot);mustOK(t,os.MkdirAll(packDir,0755))
 for i:=range n{
  b,e:=s.newPackBuilder(tierHot,nil,width);mustOK(t,e)
  for j:=range width{p:=raw[(i*width+j)*64:(i*width+j+1)*64];b.Add(sha256.Sum256(p),p)}
  f,rr,e:=b.Finish();mustOK(t,e)
  if len(rr)!=width||!rr[0].v2{t.Fatal("native V2 fixture shape")}
  mustOK(t,os.Rename(f,filepath.Join(packDir,fmt.Sprintf("%x",b.sum)+packFileSuffix)))
 }
 mustOK(t,s.Close())
 files,e:=listPackInventory(dir,storeFormatVersionTiers-1);mustOK(t,e)
 if len(files)!=n{t.Fatal("wrong pack count",len(files))}
 for i:=range files{files[i].hint=width}
 for _,lane:=range []string{"single","split"}{
  t.Run(lane,func(t *testing.T){
   rs:=newLocRunSet(t.TempDir(),"ma2867",true);defer rs.close();mustOK(t,os.MkdirAll(rs.dir,0755))
   var sample [][32]byte
   if lane=="single"{mustOK(t,rs.build(files[:of]))}else{
    var worker packIndexWorker
    var recs [of][width]locRec
    pp:=make([]locRunPack,of)
    for i,f:=range files[:of]{
     info,a,b,e:=worker.load(f.path,recs[i][:],uint32(i),f.t);mustOK(t,e)
     if a!=0||b!=width{t.Fatal("unexpected indexed row subset",a,b)}
     id,_,e:=rs.identity(f.t,info.id,f.path);mustOK(t,e)
     pp[i]=locRunPack{info:info,indexCRC:id.indexCRC,rows:1}
     for _,r:=range recs[i]{sample=append(sample,r.sum)}
    }
    for slice:=range width{
     rows:=make([]locRec,of)
     for i:=range rows{rows[i]=recs[i][slice]}
     groupLocRecs(rows,0)
     name:=rs.newName()
     r,e:=rs.writeRun(name,len(rows),pp,func(emit func(*locRec)error)error{
      for i:=range rows{if e:=emit(&rows[i]);e!=nil{return e}}
      return nil
     },&rs.man.Clash);mustOK(t,e)
     rs.open[name]=r;rs.man.Runs=append(rs.man.Runs,name)
    }
    mustOK(t,rs.writeManifest(rs.man))
   }
   var runs []*locRun
   for _,name:=range rs.man.Runs{r,e:=rs.runAt(name);mustOK(t,e);runs=append(runs,r)}
   if locRunFenceWorth(files,runs)!=(lane=="split"){t.Fatal("wrong descriptor gate control")}
   compare:=func(){
    ma2867Allow.Store(false);x,u,e:=rs.bind(files);mustOK(t,e)
    ma2867Allow.Store(true);y,z,e:=rs.bind(files);mustOK(t,e)
    if len(x.packs)!=of||len(u)!=n-of||!reflect.DeepEqual(x.packs,y.packs)||!reflect.DeepEqual(u,z)||len(x.levels)!=len(y.levels){t.Fatal("covered inventory differs",len(x.packs),len(y.packs))}
    for i:=range x.levels{
     a,b:=x.levels[i].run,y.levels[i].run
     if a.run!=b.run||a.dropped!=b.dropped||!slices.Equal(a.bind,b.bind)||!slices.Equal(a.paths,b.paths){t.Fatal("ordered run bindings differ",i)}
    }
    for _,k:=range sample{if a,b:=x.best(&k),y.best(&k);a==nil||!reflect.DeepEqual(a,b){t.Fatal("resolved missing or different")}}
   }
   compare()
   for _,mode:=range []string{"warm","fresh-identity"}{
    for pair:=range 7{
     for order:=range 2{
      cand:=(pair+order)%2==1;ma2867Allow.Store(cand)
      arm:="stock";if cand{arm="gate"}
      runtime.GC();var a,z runtime.MemStats;runtime.ReadMemStats(&a)
      c,w:=df72CPU(),time.Now()
      for range 4{
       if mode=="fresh-identity"{rs.ident=make(map[locPackKey]packIndexIdentity)}
       p,u,e:=rs.bind(files);mustOK(t,e)
       if len(p.packs)!=of||len(u)!=n-of{t.Fatal("unexpected sparse coverage")}
      }
      cpu,wall:=df72CPU()-c,time.Since(w);runtime.ReadMemStats(&z)
      t.Logf("MA2867 lane=%s mode=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d",lane,mode,pair,arm,cpu.Nanoseconds(),wall.Nanoseconds(),z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs)
     }
    }
   }
  })
 }
 ma2867Allow.Store(false)
}
