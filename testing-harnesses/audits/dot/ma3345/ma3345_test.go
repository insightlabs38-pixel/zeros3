package main

import (
 "reflect"
 "slices"
 "testing"
 "time"
)

func TestMA3345ProtectedSelector(t *testing.T) {
 older:=time.Date(2024,1,1,0,0,0,0,time.UTC)
 edge:=older.Add(time.Hour)
 young:=edge.Add(time.Hour)
 a:=&historyVersionEntry{seq:1,archivedAt:older}
 b:=&historyVersionEntry{seq:2,archivedAt:edge}
 c:=&historyVersionEntry{seq:3,archivedAt:young}
 rows:=[]*historyVersionEntry{c,a,b}
 for _,cut:=range []*time.Time{nil,&edge,&young}{
  for _,keep:=range []int{3,4,1000000}{
   if got:=selectPruneVersions(rows,&keep,cut);got!=nil {t.Fatal("protected row selected",keep,cut,got)}
  }
 }
 for _,test:=range []struct{keep *int;cut *time.Time;want []*historyVersionEntry}{
  {new(0),nil,[]*historyVersionEntry{a,b,c}},{new(1),&edge,[]*historyVersionEntry{a}},
  {new(2),nil,[]*historyVersionEntry{a}},{nil,&young,[]*historyVersionEntry{a,b}},
 }{
  got:=selectPruneVersions(rows,test.keep,test.cut)
  if !slices.Equal(got,test.want)||!slices.Equal(rows,[]*historyVersionEntry{c,a,b}){t.Fatal("selector changed normal behavior",got)}
 }
 if n:=testing.AllocsPerRun(50,func(){if selectPruneVersions(rows,new(3),nil)!=nil{panic("protected selected")}});n!=0{t.Fatal("protected path allocated",n)}
 t.Log("MA3345 exact protected zero-allocation and still sorts and filters selected rows")
}

func TestMA3345ProtectedApply(t *testing.T) {
 dir,s:=pruneFixture(t,[]string{"a","b"},5)
 initial:=append([]string(nil),pruneHistoryIDs(t,s,"b","a")...)
 seq:=s.journal.nextSeq
 for _,cut:=range []time.Duration{0,time.Hour}{
  opt:=historyPruneOptions{Bucket:"b",KeepLast:pruneKeep(30),OlderThan:cut,Now:time.Now().Add(24*time.Hour)}
  res:=mustPrunePlan(t,s,opt)
  if res.HistoricalSelected!=0||len(res.Versions)!=0{t.Fatal("protected native plan changed",res)}
  mustOK(t,s.ApplyHistoryPrune(&res))
  if s.journal.nextSeq!=seq||!reflect.DeepEqual(pruneHistoryIDs(t,s,"b","a"),initial){t.Fatal("protected apply changed journal or history")}
 }
 s.Close()
 got,e:=OpenStore(dir);mustOK(t,e);defer got.Close()
 if got.journal.nextSeq!=seq||!reflect.DeepEqual(pruneHistoryIDs(t,got,"b","a"),initial){t.Fatal("no-op changed recovered history/sequence")}
 t.Log("MA3345 exact zero-frame protected apply and recovery")
}
