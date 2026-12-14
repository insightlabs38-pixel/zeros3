package main

import (
    "bytes"
    "testing"
)

func TestMA3083CheckedFlight(t *testing.T){
    srv,_:=df68Store(t,450,3083);s:=srv.store
    if err:=s.nsConsolidate(true);err!=nil{t.Fatal(err)}
    tab:=s.ns.obj;g:=tab.g
    if tab.pages()<2{t.Fatal("fixture needs distinct physical pages")}
    x,y:=0,1
    want,err:=tab.readPage(x,nil);if err!=nil{t.Fatal(err)}
    other,err:=tab.readPage(y,nil);if err!=nil{t.Fatal(err)}
    g.cache=newNSPageCache()
    key:=nsPageKey{g.id,uint32(x),false}
    data,lead,owner:=g.cache.beginFill(key)
    if data!=nil || lead==nil || !owner{t.Fatal("failed to reserve first verified fill")}
    data, follower,owner:=g.cache.beginFill(key)
    if data!=nil || follower!=lead || owner{t.Fatal("same page has two leaders")}
    type result struct{data []byte;err error}
    one:=make(chan result,1)
    go func(){b,e:=tab.firstListPage(x);one<-result{b,e}}()
    before:=g.reads.Load()
    if got,e:=tab.firstListPage(y);e!=nil||!bytes.Equal(got,other){t.Fatal("different page serialized or changed",e)}
    // A real page was checked by the reservation's owner before satisfying its waiters.
    b,e:=tab.readPage(x,nil);if e!=nil{t.Fatal(e)}
    g.reads.Add(1);g.cache.put(key,b);g.cache.finishFill(key,lead,b)
    got:=<-one
    if got.err!=nil||!bytes.Equal(got.data,want)||g.reads.Load()-before!=2{t.Fatalf("same-page fill duplicated or changed: %v",got.err)}
    g.cache=newNSPageCache()
    _,lead,owner=g.cache.beginFill(key);if !owner{t.Fatal("failed to reserve new fill")}
    two:=make(chan result,1)
    go func(){raw,e:=tab.firstListPage(x);two<-result{raw,e}}()
    g.cache.finishFill(key,lead,nil)
    got=<-two
    if got.err!=nil||!bytes.Equal(got.data,want){t.Fatal("failed leader poisoned independent read",got.err)}
    g.cache=&nsPageCache{}
    before=g.reads.Load()
    for range 2 {
        got,err:=tab.firstListPage(x)
        if err!=nil||!bytes.Equal(got,want){t.Fatal("no-admission read changed",err)}
    }
    if g.reads.Load()-before!=2{t.Fatal("no-admission pages unexpectedly shared")}
    t.Log("MA3083 exact checked page fills, failure fallback and disabled cache")
}

func TestMA3083BoundedPending(t *testing.T){
   c:=newNSPageCache()
   slots:=make(map[*nsPageShard][]nsPageKey)
   for i:=0;i<4096;i++{k:=nsPageKey{1,uint32(i),false};sh:=c.shard(k);slots[sh]=append(slots[sh],k)}
   for _,keys:=range slots{
      for i,k:=range keys[:6]{
         _,p,leader:=c.beginFill(k)
         if i<4 && (!leader||p==nil){t.Fatal("bounded leader missing")}
         if i>=4 && (p!=nil||leader){t.Fatal("per-shard fill table exceeded cap")}
      }
   }
   t.Log("MA3083 exact pending fill bound across all shards")
}
