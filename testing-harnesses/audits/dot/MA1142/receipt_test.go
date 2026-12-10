package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "runtime"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)

var ma1142Loads,ma1142Running,ma1142Peak atomic.Int64

type ma1142Case struct {key string; data []byte}
func ma1142Publish(t *testing.T,s *Store,n int)ma1142Case{
 t.Helper()
 key:=fmt.Sprintf("fanout-%05d",n)
 const size=4096
 bank:=make([]byte,size*16)
 refs:=make([]repChunkRef,16)
 for i:=range refs{
  chunk:=bank[i*size:(i+1)*size]
  for j:=0;j<size;j+=32{
   z:=sha256.Sum256([]byte(fmt.Sprintf("%d/%d",i,j)))
   copy(chunk[j:],z[:])
  }
  id,e:=s.casWrite(chunk);mustOK(t,e)
  refs[i]=repChunkRef{SHA:id,Len:size}
 }
 d:=&repDesc{Size:int64(n*size),Refs:make([]repChunkRef,n)}
 data:=make([]byte,n*size)
 for i:=range d.Refs{d.Refs[i]=refs[i%len(refs)];copy(data[i*size:],bank[(i%16)*size:(i%16+1)*size])}
 if _,e:=s.PutObject("b",key,data,"x",nil);e!=nil{t.Fatal(e)}
 entry,m:=repManifestOf(t,s,"b",key)
 id:=sha256.Sum256(data);if m.ObjectSHA256!=fmt.Sprintf("%x",id){t.Fatal("manifest digest differs")}
 obj:=&repObject{Kind:repKindConcat,Size:d.Size,Members:[]repMember{{Role:repStored,SHA:id,Size:d.Size}}}
 wire,e:=obj.marshal();mustOK(t,e)
 rep,e:=s.casWrite(wire);mustOK(t,e)
 mustOK(t,s.publishRepRoot(&repRoot{ManifestUUID:entry.manifestUUID,ObjSHA:id,ObjSize:d.Size,Rep:rep,Descs:map[[32]byte]*repDesc{id:d}}))
 return ma1142Case{key,data}
}

func TestMA1142ColdSignedRootFanout(t *testing.T){
 useLooseLayout(t,"real packed store manifest")
 l:=newAuthLab(t);defer l.close()
 l.s.setRepMode(repModePrefer)
 bank:=[]ma1142Case{ma1142Publish(t,l.s,128),ma1142Publish(t,l.s,8192)}
 l.reclaim();l.s.setRepMode(repModePrefer)
 ps:=l.s.newRepSource(nil,nil);packs:=len(ps.snapshot().packs);ps.close()
 if packs==0{t.Fatal("fixture lost packs")}
 read:=gf2SignedReader(t,l)
 c:=l.s.repCache()
 before:=l.s.rep.fallbacks.Load()
 for ii,x:=range bank{
  for _,clients:=range []int{1,4,16}{
   for _,cold:=range []bool{true,false}{
    for r:=0;r<6;r++{
     c.purge()
     if !cold{if b:=read(x.key,211,4096);!bytes.Equal(b,x.data[211:211+4096]){t.Fatal("warm exact")}}
     ma1142Peak.Store(0)
     start:=make(chan struct{})
     var w,ready sync.WaitGroup
     w.Add(clients);ready.Add(clients)
     for j:=0;j<clients;j++{go func(j int){
      defer w.Done()
      ready.Done()
      <- start
      p:=(r*407103+j*31613)%(len(x.data)-4096)
      if b:=read(x.key,p,4096);!bytes.Equal(b,x.data[p:p+4096]){t.Errorf("signed bytes differ %d %d",r,j)}
     }(j)}
     ready.Wait()
     var m1,m2 runtime.MemStats
     runtime.ReadMemStats(&m1)
     first:=ma1142Loads.Load()
     now:=time.Now();close(start);w.Wait();dt:=time.Since(now)
     runtime.ReadMemStats(&m2)
     loads:=ma1142Loads.Load()-first
     if (!cold&&loads!=0)||(cold&&(loads<1||loads>int64(clients))){t.Fatal("root cache not reached",cold,loads)}
     t.Logf("shape=%d clients=%d cold=%v round=%d signed=%d loads=%d peak=%d wall=%d alloc=%d",ii,clients,cold,r,clients,loads,ma1142Peak.Load(),dt.Nanoseconds(),m2.TotalAlloc-m1.TotalAlloc)
    }
   }
  }
 }
 if l.s.rep.fallbacks.Load()!=before{t.Fatal("manifest reader fell back")}
 l.verifyOK("same-root cold burst")
}
