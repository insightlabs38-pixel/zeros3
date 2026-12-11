package main

import (
 "fmt"
 "maps"
 "runtime"
 "testing"
)

func ma1240Project(st *packState,live *liveSet,mode int) map[string]bool {
 got:=map[string]bool{}
 if mode==0{
  for _,u:=range packUsagesForState(st,live){
   if u.LiveManifestRecords>0{got[u.ID]=true}
  }
  return got
 }
 add:=func(loc packLoc){
  if st.packs[loc.pack].open||st.isGone(uint32(loc.pack))||loc.codec==packCodecDict||loc.codec==packCodecNativeDict{return}
  got[st.packs[loc.pack].id]=true
 }
 if mode==1{
  for _,sum:=range live.manifests.keys{if loc,ok:=st.lookup(sum);ok{add(loc)}}
 }else{
  var refs [locBatch]*locRec
  for at:=0;at<live.manifests.len();at+=len(refs){
   keys:=live.manifests.keys[at:min(at+len(refs),live.manifests.len())]
   st.bestMany(keys,refs[:len(keys)])
   for _,r:=range refs[:len(keys)]{if r!=nil{add(r.loc())}}
  }
 }
 return got
}
func TestMA1240MetadataProjectionCrossover(t *testing.T){
 const records=40_000
 root:=t.TempDir()
 inventory:=df18Fixture(t,root,df18Spec{Records:records,PackRecords:1000,DupPermille:90,Seed:1240})
 for _,capRows:=range []int{0,1000}{t.Run(fmt.Sprint(capRows),func(t *testing.T){
  df21Resident(t,capRows)
  s:=df21Open(t,root);defer s.Close()
  st:=s.packSnap();ls:=s.LocatorStats()
  if capRows!=0&&ls.Runs==0||capRows==0&&ls.Runs!=0{t.Fatal("locator control not exercised",ls)}
  for _,stride:=range []int{128,8,2,1}{
   live:=&liveSet{chunks:newDigestTable(records),manifests:newDigestTable(records/stride+8)}
   for i:=range records{
    d:=df18Digest(i)
    live.chunks.put(d,0)
    if i%stride==0{live.manifests.put(d,0)}
   }
   for i:=range 8{live.manifests.put(df18Digest(records+i+13),0)}
   want:=ma1240Project(st,live,0)
   if len(want)==0{t.Fatal("no synthetic metadata found")}
   for pair:=range 5{for arm:=range 3{
    mode:=(pair+arm)%3
    runtime.GC()
    before:=s.LocatorStats()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    cpu:=fb13CPU()
    var got map[string]bool
    for range 8{got=ma1240Project(st,live,mode)}
    elapsed:=fb13CPU()-cpu
    runtime.ReadMemStats(&b);after:=s.LocatorStats()
    if !maps.Equal(want,got){t.Fatal("projected pack set differs",stride,mode)}
    t.Logf("inventory=%s resident_cap=%d runs=%d stride=%d manifest_keys=%d packs=%d pair=%d mode=%d cpu=%d alloc=%d rows=%d row_batches=%d",
      inventory,capRows,ls.Runs,stride,live.manifests.len(),len(got),pair,mode,elapsed,b.TotalAlloc-a.TotalAlloc,after.RowsRead-before.RowsRead,after.RowBatches-before.RowBatches)
   }}
  }
 })}
}
