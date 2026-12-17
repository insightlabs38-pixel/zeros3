package main

import (
 "fmt"
 "slices"
 "strings"
 "testing"
)

func TestMA4620TombstoneRetryRetention(t *testing.T){
 id:=func(n int)string{return fmt.Sprintf("20261216-120000-%016x",n)}
 has:=func(s []remoteReleased,key string)bool{
  _,ok:=slices.BinarySearchFunc(s,key,func(r remoteReleased,k string)int{return strings.Compare(r.ID,k)})
  return ok
 }
 for _,extra:=range []int{1,3}{
  for _,when:=range []string{"2026-12-16T12:00:00Z","2026-12-16T12:01:00Z","2026-12-16T12:02:00Z"}{
   g:=make([]remoteReleased,remoteReleasedKeep+extra)
   for i:=range g{
    g[i]=remoteReleased{ID:id(i),Released:"2026-12-16T12:01:00Z"}
   }
   g[0].Released=when
   // An earlier release of a newer backup loses to the just-acknowledged ID.
   g[1].Released="2026-12-16T11:59:00Z"
   want:=id(0)
   reference:=slices.Delete(slices.Clone(g),0,extra)
   if has(reference,want){t.Fatal("legacy ID ordering did not exercise the intended trim")}
   got:=trimReleased(g,remoteReleasedKeep,want)
   if len(got)!=remoteReleasedKeep||!has(got,want)||has(got,id(1))||!has(got,id(len(g)-1)){
    t.Fatal("bounded retry retention",extra,when,len(got))
   }
   for i:=1;i<len(got);i++{
    if got[i-1].ID>=got[i].ID{t.Fatal("lost lookup order",i)}
   }
  }
 }
 small:=[]remoteReleased{{ID:id(7),Released:"2026-12-16T12:00:00Z"}}
 if !slices.Equal(small,trimReleased(slices.Clone(small),remoteReleasedKeep,id(7))){
  t.Fatal("changed sufficiently small roster")
 }
}
