package main

import (
 "fmt"
 "reflect"
 "testing"
 "time"
)
func TestMA3380PublishedAgeDensity(t *testing.T) {
 cutoff:=time.Date(2026,10,19,0,0,0,0,time.UTC)
 keys:=make([]string,96)
 for i:=range keys{keys[i]=fmt.Sprintf("age/%04d",i)}
 dir,s:=pruneFixture(t,keys,8)
 for i,key:=range keys{
  s.mu.Lock()
  rows,e:=s.histFind("b",key)
  if e!=nil||len(rows)!=8{s.mu.Unlock();t.Fatal("missing aged test data",e,len(rows))}
  changed:=make([]*historyVersionEntry,len(rows))
  for j,r:=range rows{
   v:=*r
   v.archivedAt=cutoff.Add(time.Duration(j%3)*time.Minute)
   if (i%4==1&&j==7)||(i%4==2&&j<6)||i%4==3{
    v.archivedAt=cutoff.Add(-time.Nanosecond).In(time.FixedZone("legacy",-6*3600))
   }
   changed[j]=&v
  }
  s.histSet("b",key,changed)
  s.mu.Unlock()
 }
 var expect []HistoryPruneResult
 controls:=[]historyPruneOptions{
  {Bucket:"b",Prefix:"age/",Now:cutoff.Add(time.Hour),OlderThan:time.Hour},
  {Bucket:"b",Prefix:"age/",Now:cutoff.Add(time.Hour),OlderThan:time.Hour,KeepLast:pruneKeep(2)},
  {Bucket:"b",Prefix:"age/",KeepLast:pruneKeep(9)},
  {Bucket:"b",Key:keys[3],Now:cutoff.Add(time.Hour),OlderThan:time.Hour,KeepLast:pruneKeep(2)},
 }
 for _,o:=range controls{expect=append(expect,mustPrunePlan(t,s,o))}
 if expect[0].HistoricalSelected!=360||expect[1].HistoricalSelected!=288||expect[2].HistoricalSelected!=0||expect[3].HistoricalSelected!=6{
   t.Fatal("incorrect incidental fixture density",expect[0].HistoricalSelected,expect[1].HistoricalSelected,expect[3].HistoricalSelected)
 }
 mustOK(t,s.nsConsolidate(true));mustOK(t,s.Close())
 s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
 if s.ns.gen==nil||!s.ns.gen.meta.Published{t.Fatal("native published namespace missing")}
 for i,o:=range controls{
  if got:=mustPrunePlan(t,s,o);!reflect.DeepEqual(got,expect[i]){t.Fatal("metadata fields/order changed after reopen",i)}
 }
 t.Log("MA3380 exact published age density, keep suffix, ties and point field/order")
}
func TestMA3380StoredOrderAndErrors(t *testing.T){
 old:=time.Date(2026,3,1,0,0,0,0,time.UTC)
 g:=&nsGen{}
 for _,seqs:=range [][2]uint64{{5,5},{^uint64(0)-2,1},{1,2}}{
   src:=[]*historyVersionEntry{
      {seq:seqs[0],archivedAt:old,manifestUUID:"one",versionID:"old-one",etag:"legacy-etag",size:8},
      {seq:seqs[1],archivedAt:old.Add(time.Hour),manifestUUID:"two",versionID:"two",size:12},
   }
   dict:=newNSDict(nil)
   row,e:=dict.appendHistory(nil,src);mustOK(t,e)
   g.strs=dict.strs
   decoded,e:=g.decodeHistory(row);mustOK(t,e)
   got,n,ok:=selectStoredHistoryAge(row,g.strs,nil,old.Add(time.Hour))
   if seqs[1]<=seqs[0]{if ok{t.Fatal("unordered row bypassed fallback",seqs)};continue}
   if !ok||n!=2||!reflect.DeepEqual(got,selectPruneVersions(decoded,nil,new(old.Add(time.Hour)))){t.Fatal("decoded selected bytes changed",got,n,ok)}
   for _,broken:=range [][]byte{row[:len(row)-1],append(append([]byte(nil),row...),0)}{
    if _,_,ok=selectStoredHistoryAge(broken,g.strs,nil,old.Add(time.Hour));ok{t.Fatal("missing structural error")}
    if _,err:=g.decodeHistory(broken);err==nil{t.Fatal("stored malformed control was valid")}
   }
 }
 t.Log("MA3380 exact shared-decoder fields, sequence and malformed fallbacks")
}
