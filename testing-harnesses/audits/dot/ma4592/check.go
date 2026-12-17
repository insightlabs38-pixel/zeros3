package main

import (
 "bytes"
 "fmt"
 "runtime"
 "strings"
 "testing"
 "time"
)
func TestMA4592RegistryRoster(t *testing.T){
 id:=func(n int)string{return fmt.Sprintf("20261216-120000-%016x",n)}
 newSet:=func(n,r int)*remoteRegistry{
  g:=&remoteRegistry{Format:remoteRegistryVersion,Repository:strings.Repeat("a",32),StoreID:"local-fixture",
   Bucket:"remote",Generation:1,OwnerEpoch:1,Instance:strings.Repeat("b",32),
   Roots:make([]remoteRootRef,n),Released:make([]remoteReleased,r)}
  digest:=strings.Repeat("c",64)
  for i:=range g.Roots{g.Roots[i]=remoteRootRef{ID:id(i*2),ManifestSHA256:digest,ManifestBytes:120,InventorySHA256:digest,Objects:1,ObjectBytes:29,Created:"2026-12-16T12:00:00Z",Source:"store"}}
  for i:=range g.Released{g.Released[i]=remoteReleased{ID:id((n-r+i)*2+1),Released:"2026-12-16T12:01:00Z"}}
  return g
 }
 modes:=[]struct{name string;f func(*remoteRegistry)error}{
  {"stock",(*remoteRegistry).validate},
  {"merge",(*remoteRegistry).validate_merge4592},
  {"adaptive",(*remoteRegistry).validate_adaptive4592},
 }
 for _,c:=range [][2]int{{256,0},{4096,1},{4096,4096},{32768,0},{32768,1},{32768,4096},{32768,32768}}{
  g:=newSet(c[0],c[1])
  wire,e:=g.encode();if e!=nil||len(wire)>remoteRegistryMaxBytes{t.Fatal("fixture",e,len(wire))}
  back,e:=decodeRemoteRegistry(wire);if e!=nil{t.Fatal(e)}
  again,e:=back.encode();if e!=nil||!bytes.Equal(wire,again){t.Fatal("wire roundtrip",e)}
  for round:=0;round<3;round++{
   for j:=range modes{
    mode:=modes[(j+round)%len(modes)]
    runtime.GC();var x,y runtime.MemStats;runtime.ReadMemStats(&x)
    start:=time.Now()
    for range 16{if e:=mode.f(g);e!=nil{t.Fatal("valid roster",mode.name,e)}}
    elapsed:=time.Since(start);runtime.ReadMemStats(&y)
    t.Logf("MA4592 mode=%s roots=%d released=%d wire=%d alloc_per=%d ns_per=%d",mode.name,c[0],c[1],len(wire),(y.TotalAlloc-x.TotalAlloc)/16,elapsed.Nanoseconds()/16)
   }
  }
 }
 checks:=[]func(*remoteRegistry){
  func(g *remoteRegistry){g.Released[0].ID=g.Roots[0].ID},
  func(g *remoteRegistry){g.Released[1].ID=g.Released[0].ID},
  func(g *remoteRegistry){g.Roots[1].ID=g.Roots[0].ID},
  func(g *remoteRegistry){g.Roots[2].ManifestBytes=0},
  func(g *remoteRegistry){g.Roots[0].InventorySHA256="noncanonical"},
  func(g *remoteRegistry){g.Generation=2},
  func(g *remoteRegistry){g.Released[0].ID="short"},
 }
 for i,apply:=range checks{
  g:=newSet(32,2);apply(g)
  expect:=g.validate();if expect==nil{t.Fatal("invalid control accepted",i)}
  for _,mode:=range modes[1:]{
   if actual:=mode.f(g);actual==nil||actual.Error()!=expect.Error(){t.Fatal("refusal difference",i,mode.name,actual,expect)}
  }
 }
}
