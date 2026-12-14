package main

import (
    "errors"
    "reflect"
    "runtime"
    "slices"
    "testing"
    "time"
)

func TestMA3075CapturedGeneration(t *testing.T){
    srv,keys:=df68Store(t,400,3075)
    s:=srv.store
    if err:=s.nsConsolidate(true);err!=nil{t.Fatal(err)}
    s.mu.Lock()
    cap,err:=s.nsCaptureObjects()
    s.mu.Unlock()
    if err!=nil{t.Fatal(err)}
    if cap.gen==nil {t.Fatal("no persisted view to pin")}
    defer cap.gen.release()
    // Mutation and generation publication complete while the old view
    // still has a reference to the old file and immutable overlays.
    if err:=s.DeleteObject("bkt",keys[0]);err!=nil{t.Fatal(err)}
    if _,err:=s.PutObject("bkt","/new-after-capture",[]byte("new"),"",nil);err!=nil{t.Fatal(err)}
    if err:=s.nsConsolidate(true);err!=nil{t.Fatal(err)}
    view,_:=cap.open(nsKey("bkt",""))
    var matched []string
    for view.next(){matched=append(matched,string(view.key[len("bkt")+1:]))}
    if view.err!=nil{t.Fatal(view.err)}
    slices.Sort(keys)
    if !reflect.DeepEqual(matched,keys){t.Fatalf("pinned generation changed: %d rows",len(matched))}
    pg,err:=s.ListObjectsV2("bkt","","","",1000)
    if err!=nil{t.Fatal(err)}
    var fresh []string
    for _,row:=range pg.contents {fresh=append(fresh,row.key)}
    if len(fresh)!=len(matched)||!slices.Contains(fresh,"/new-after-capture"){t.Fatal("fresh view ignored mutations")}
    t.Log("MA3075 exact pinned generation before fresh LIST")
}

func TestMA3075PageWaitOutsideLock(t *testing.T){
    srv,_:=df68Store(t,400,3076)
    s:=srv.store
    if err:=s.nsConsolidate(true);err!=nil{t.Fatal(err)}
    s.mu.Lock()
    tab:=s.ns.obj
    epoch:=s.ns.objMut.epoch
    p:=tab.pageFor(nsKey("bkt",""))
    shard:=tab.g.cache.shard(nsPageKey{tab.g.id,uint32(p),false})
    s.mu.Unlock()
    shard.mu.Lock()
    var released bool
    done:=make(chan error,1)
    go func(){
        out,err:=s.ListObjectsV2("bkt","","","",20)
        if err==nil&&len(out.contents)!=20{err=errors.New("incomplete LIST")}
        done<-err
    }()
    alreadyRead:=false
    defer func(){if !released {shard.mu.Unlock()};if !alreadyRead{<-done}}()
    limit:=time.Now().Add(10*time.Second)
    for {
        if s.mu.TryLock(){
            reached:=s.ns.objMut.epoch!=epoch
            s.mu.Unlock()
            if reached{break}
        }
        if time.Now().After(limit){t.Fatal("LIST kept mutation lock during the first page wait")}
        runtime.Gosched()
    }
    select {
    case err:=<-done: alreadyRead=true;t.Fatalf("LIST bypassed gated page: %v",err)
    default:
    }
    shard.mu.Unlock();released=true
    err:=<-done;alreadyRead=true
    if err!=nil{t.Fatal(err)}
    t.Log("MA3075 real first page wait left mutation lock available")
}
