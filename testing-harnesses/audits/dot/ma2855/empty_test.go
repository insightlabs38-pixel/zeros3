package main

import (
 "crypto/sha256"
 "fmt"
 "os"
 "reflect"
 "runtime"
 "testing"
 "time"
)

func TestMA2855EmptyNativeLoad(t *testing.T) {
 root:=os.Getenv("MA2855_FIXTURE")
 if root==""{t.Skip("native release fixture absent")}
 files,e:=listPackInventory(root,storeFormatVersionTiers-1);mustOK(t,e)
 if len(files)!=32 {t.Fatal("wrong archive packs", len(files))}
 raw:=ma2777SourceCorpus(t,os.Getenv("MA2777_ARCHIVES"))
 probe:=func(x,y *packState){
  if !reflect.DeepEqual(x.packs,y.packs)||len(x.levels)!=len(y.levels)||!reflect.DeepEqual(x.clash,y.clash){t.Fatal("pack states differ")}
  hits:=0
  for i:=range 768{
   k:=(i*131+11)%ma2777ArchiveN
   h:=sha256.Sum256(raw[64*k:64*(k+1)])
   a,b:=x.best(&h),y.best(&h)
   if a!=nil{hits++}
   if !reflect.DeepEqual(a,b){t.Fatalf("lookup differs at %d",k)}
  }
  if hits==0{t.Fatal("no exact hits")}
 }
 for _,n:=range []int{3,32}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   in:=files[:n]
   rs:=newLocRunSet(t.TempDir(),"ma2855",false);defer rs.close()
   _,cloned,e:=rs.ma2855Bind(in);mustOK(t,e)
   cloned[0].hint=-10
   if in[0].hint==-10{t.Fatal("caller inventory aliased")}
   _,u,e:=rs.ma2855Bind(make([]packInventoryFile,0));mustOK(t,e)
   if u!=nil{t.Fatal("empty slice changed nil behavior")}
   x,e:=rs.loadState(in);mustOK(t,e)
   y,e:=rs.ma2855LoadState(in);mustOK(t,e)
   probe(x,y)
   for pair:=range 7{
    for order:=range 2{
     candidate:=(pair+order)%2==1
     load:=rs.loadState;arm:="stock"
     if candidate{load=rs.ma2855LoadState;arm="empty-fast"}
     runtime.GC()
     var a,z runtime.MemStats;runtime.ReadMemStats(&a)
     c,w:=df72CPU(),time.Now()
     for rep:=0;rep<3;rep++{
      st,e:=load(in);mustOK(t,e)
      if len(st.packs)!=n{t.Fatal("unexpected loaded pack count")}
     }
     cpu,wall:=df72CPU()-c,time.Since(w);runtime.ReadMemStats(&z)
     t.Logf("MA2855 packs=%d pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d",n,pair,arm,cpu.Nanoseconds(),wall.Nanoseconds(),z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs)
    }
   }
  })
 }
 wx:=newLocRunSet(t.TempDir(),"x",true);defer wx.close()
 wy:=newLocRunSet(t.TempDir(),"y",true);defer wy.close()
 x,e:=wx.loadState(files);mustOK(t,e)
 wy.man.Runs=[]string{"r000000000000ffff.zlr"}
 y,e:=wy.ma2855LoadState(files);mustOK(t,e)
 if len(wx.man.Runs)==0||!reflect.DeepEqual(wx.man.Runs,wy.man.Runs){t.Fatalf("writable fallback did not create same runs: %v %v",wx.man.Runs,wy.man.Runs)}
 probe(x,y)
 t.Logf("MA2855 writable runs=%d exact archive probes=2304",len(wy.man.Runs))
}
