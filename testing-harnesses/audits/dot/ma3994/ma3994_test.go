package main

import (
 "fmt"
 "maps"
 "runtime"
 "slices"
 "testing"
 "time"
)

var ma3994Mode int

func TestMA3994ProjectionTypedSuffix(t *testing.T){
 defer func(){ma3994Mode=0}()
 for _,fmtMode:=range []string{"legacy","j2"}{
  t.Run(fmtMode,func(t *testing.T){
   j:=fmtMode
   if j=="legacy"{j=""}
   t.Setenv("ZEROS3_JOURNAL_FORMAT",j)
   if j==""{t.Setenv("ZEROS3_JOURNAL_COMPACT","off")}
   lab:=newAuthLab(t)
   if j=="j2"{mustOK(t,lab.s.ensureFeature(journalBinFeature));lab.s.writeBinaryJournal=true}
   from:=lab.s.projectionCursor()
   all:=map[string]bool{}
   chosen:=map[string]bool{}
   for i:=range 3072{
    prefix:="keep/deep/prefix/tree"
    if i%3==0{prefix="other/deep/prefix/tree"}
    key:=fmt.Sprintf("%s/%05d",prefix,i%768)
    _,e:=lab.s.PutObject("b",key,fmt.Appendf(nil,"revision-%07d",i),"application/octet-stream",nil);mustOK(t,e)
    all[key]=true
    if prefix=="keep/deep/prefix/tree"{chosen[key]=true}
   }
   for i:=range 128 {
      prefix:="keep/deep/prefix/tree"
      if i%3==0{prefix="other/deep/prefix/tree"}
      mustOK(t,lab.s.DeleteObject("b",fmt.Sprintf("%s/%05d",prefix,i)))
   }
   tip:=lab.s.projectionCursor()
   if tip.seq<=from.seq||tip.offset<=from.offset{t.Fatal("fixture did not append journal")}
   for _,tc:=range []struct{prefix string;want []string}{
    {"",slices.Sorted(maps.Keys(all))},
    {"keep/deep/prefix/tree",slices.Sorted(maps.Keys(chosen))},
    {"none/absent/path",nil},
   }{
    scope:=projectionScope{bucket:"b",prefix:tc.prefix}
    n:=7;if testRace{n=1}
    for round:=range n{
     for k:=range 2{
      m:=(round+k)%2;ma3994Mode=m
      var a,b runtime.MemStats
      runtime.ReadMemStats(&a);start:=time.Now()
      got,e:=projectionChangedKeys(lab.s.journal.log,scope,from,tip);ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
      mustOK(t,e)
      if !slices.Equal(got,tc.want)||(got==nil)!=(tc.want==nil){t.Fatal("changed exact selected keys or nilness")}
      t.Logf("MA3994 price format=%s scope=%q rows=%d round=%d arm=%d ns=%d alloc=%d calls=%d",fmtMode,tc.prefix,len(got),round,m,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
     }
    }
    t.Logf("MA3994 exact: %s %q journal suffix selection",fmtMode,tc.prefix)
   }
  })
 }
}
