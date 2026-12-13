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

func TestMA2858DirectoryScan(t *testing.T) {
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
 for lane:=range 3 {
  if lane>0 {
   from,to:=0,4096
   if lane==2{from,to=4096,16384}
   for i:=from;i<to;i++{
    name:=fmt.Sprintf("incomplete-stage-%05d.tmp",i)
    if i%8==0{
     // A valid-shaped name is still not a pack when it names a directory.
     name=fmt.Sprintf("%064x",i+150000)+packFileSuffix
     mustOK(t,os.Mkdir(filepath.Join(dst,name),0700))
    }else{
     mustOK(t,os.WriteFile(filepath.Join(dst,name),nil,0600))
    }
   }
  }
  format:=storeFormatVersionTiers-1
  all,e:=listPackInventory(root,format);mustOK(t,e)
  if len(all)!=n{t.Fatal("wrong pack count",len(all))}
  for arm:=1;arm<=3;arm++{v,e:=ma2858Inventory(root,format,arm);mustOK(t,e);if !reflect.DeepEqual(v,all){t.Fatal("inventory changed",lane,arm)}}
  for pair:=range 7{
   for step:=range 4{
    arm:=(pair+step)%4
    runtime.GC()
    var a,z runtime.MemStats;runtime.ReadMemStats(&a)
    c,w:=df72CPU(),time.Now()
    for rep:=range 4{
     var v []packInventoryFile;var e error
     if arm==0{v,e=listPackInventory(root,format)}else{v,e=ma2858Inventory(root,format,arm)}
     if e!=nil||len(v)!=n{t.Fatal("scan altered",lane,arm,rep,e,len(v))}
    }
    cpu,wall:=df72CPU()-c,time.Since(w);runtime.ReadMemStats(&z)
    t.Logf("MA2858 lane=%d pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d",lane,pair,[]string{"stock","reserve","filter","both"}[arm],cpu.Nanoseconds(),wall.Nanoseconds(),z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs)
   }
  }
 }
 missing:=t.TempDir()
 for arm:=1;arm<=3;arm++{
  x,e:=listPackInventory(missing,storeFormatVersionTiers-1);mustOK(t,e)
  y,e:=ma2858Inventory(missing,storeFormatVersionTiers-1,arm);mustOK(t,e)
  if !reflect.DeepEqual(x,y){t.Fatal("missing hot root behavior changed")}
 }
}
