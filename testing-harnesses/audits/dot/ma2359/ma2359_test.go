//go:build linux

package main

import (
 "fmt"
 "maps"
 "runtime"
 "testing"
)

func ma2359Full(st *packState,l *liveSet)map[string]bool{
 r:=map[string]bool{}
 for _,u:=range packUsagesForState(st,l){if u.LiveManifestRecords>0{r[u.ID]=true}}
 return r
}
func ma2359MetadataSweep(st *packState,l *liveSet)map[string]bool{
 r:=map[string]bool{}
 if !l.anyManifests(){return r}
 for sum,loc:=range st.primaries(){
  p:=st.packs[loc.pack]
  if !p.open&&loc.codec!=packCodecDict&&loc.codec!=packCodecNativeDict&&l.hasManifest(*sum)&&!st.isGone(uint32(loc.pack)){r[p.id]=true}
 }
 return r
}
func ma2359MetadataBatch(st *packState,l *liveSet)map[string]bool{
 r:=map[string]bool{}
 sums:=l.manifests.keys
 var locs [64]*locRec
 for len(sums)>0{
  n:=min(len(locs),len(sums))
  st.bestMany(sums[:n],locs[:n])
  for _,rec:=range locs[:n]{
   if rec==nil{continue}
   loc:=rec.loc();p:=st.packs[loc.pack]
   if !p.open&&loc.codec!=packCodecDict&&loc.codec!=packCodecNativeDict&&!st.isGone(uint32(loc.pack)){r[p.id]=true}
  }
  sums=sums[n:]
 }
 return r
}
func TestMA2359PersistedMetadataPlanner(t *testing.T){
 g1CDCSpecific(t,"layout")
 const n=1<<16
 dir:=t.TempDir()
 inv:=df18Fixture(t,dir,df18Spec{Records:n, PackRecords:1024,DupPermille:60,Seed:2359})
 t.Logf("MA2359 inventory=%s rows=%d",inv,n)
 df21Resident(t,0)
 modes:=[]func(*packState,*liveSet)map[string]bool{ma2359Full,func(s *packState,l *liveSet)map[string]bool{return ma2354ManifestPacks(s,l.manifests)},ma2359Full,ma2359MetadataSweep,ma2359MetadataBatch}
 for _,persist:=range []bool{false,true}{
  if persist{locResidentRecords=4096}
  t.Run(fmt.Sprintf("persisted-%t",persist),func(t *testing.T){
   s:=df21Open(t,dir);defer s.Close()
   stats:=s.LocatorStats()
   if (stats.Runs!=0)!=persist{t.Fatalf("no requested locator layout: %+v",stats)}
   st:=s.packSnap()
   live:=&liveSet{chunks:newDigestTable(n)}
   for i:=range n{live.chunks.put(df18Digest(i),8)}
   for _,cnt:=range []int{0,n/1024,n/16,n/2}{
    live.manifests=newDigestTable(cnt)
    for i:=range cnt{live.manifests.put(df18Digest((1733*i+3003)&(n-1)),0)}
    want:=ma2359Full(st,live)
    if len(want)==0&&cnt!=0{t.Fatal("metadata fixture unexpectedly empty")}
    for rep:=range 5{
     for arm:=range len(modes){
      m:=(arm+rep)%len(modes)
      var a,b runtime.MemStats;runtime.ReadMemStats(&a)
      t0:=df72CPU()
      for range 4{
       got:=modes[m](st,live)
       if !maps.Equal(got,want){t.Fatal("retained pack set changed",persist,cnt,m)}
      }
      elapsed:=df72CPU()-t0
      runtime.ReadMemStats(&b)
      t.Logf("MA2359 row persisted=%t runs=%d manifests=%d kept=%d rep=%d mode=%d rounds=4 cpu=%d alloc=%d allocs=%d",persist,stats.Runs,cnt,len(want),rep,m,elapsed,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
     }
    }
   }
  })
 }
}
