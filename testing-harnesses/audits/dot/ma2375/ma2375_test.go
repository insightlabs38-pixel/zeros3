//go:build linux

package main

import (
 "bytes"
 "slices"
 "testing"
 "time"
)

func TestMA2375PrefetchAcrossBundleMembers(t *testing.T) {
 g1CDCSpecific(t,"layout")
 oldCap,oldSeg:=remoteCacheBytes,smallObjectSegments
 smallObjectSegments=false
 defer func(){remoteCacheBytes=oldCap;smallObjectSegments=oldSeg;ma2375Mode.Store(0)}()
 backend:=newDF22Remote(t)
 dir,objects:=df22Store(t,24,750000)
 s:=df23Offload(t,dir,backend,"");defer s.Close()
 goldenRemote,e:=remoteStoreFor(dir);mustOK(t,e)
 by:=map[string][]*remoteBody{}
 for _,p:=range s.packSnap().packs{
  if b:=remoteBodyAt(p.path);b!=nil{by[b.side.Key]=append(by[b.side.Key],b)}
 }
 keys:=make([]string,0,len(by));for k:=range by{keys=append(keys,k)};slices.Sort(keys)
 var nearA,nearB,other *remoteBody
 for _,k:=range keys{
  x:=by[k]
  slices.SortFunc(x,func(a,b *remoteBody)int{if a.side.Offset<b.side.Offset{return -1};if a.side.Offset>b.side.Offset{return 1};return 0})
  if len(x)>=2&&x[0].side.Offset+x[0].side.Size==x[1].side.Offset&&nearA==nil{nearA,nearB=x[0],x[1]}
 }
 if nearA==nil{t.Fatal("no actual adjacent packed members in a remote bundle")}
 for _,k:=range keys{if k!=nearA.side.Key{other=by[k][0];break}}
 if other==nil{t.Fatal("expected another separately verified object")}
 type span struct{b *remoteBody;lo,hi int64;want []byte}
 makeSpan:=func(b *remoteBody,lo,hi int64)span{
  t.Helper()
  _,_,data,e:=backend.store.GetObjectRange(backend.bucket,goldenRemote.fullKey(b.side.Key),byteRange{b.side.Offset+lo,b.side.Offset+hi-1})
  mustOK(t,e)
  if int64(len(data))!=hi-lo{t.Fatal("golden data unavailable")}
  return span{b,lo,hi,data}
 }
 pairs:=[]span{makeSpan(nearA,nearA.side.Size-remotePageBytes,nearA.side.Size),makeSpan(nearB,0,remotePageBytes)}
 split:=[]span{pairs[0],makeSpan(other,0,remotePageBytes)}
 for _,lane:=range []struct{name string;spans []span;cap int64;canMerge bool}{
  {"adjacent",pairs,8<<20,true},{"pressure-fallback",pairs,4*remotePageBytes,false},{"different-keys",split,8<<20,false},
 }{
  t.Run(lane.name,func(t *testing.T){
   remoteCacheBytes=lane.cap
   for rep:=range 5{
    for arm:=range 3{
     mode:=(rep+arm)%3;ma2375Mode.Store(uint32(mode))
     closeRemoteStore(dir);r,e:=remoteStoreFor(dir);mustOK(t,e)
     before:=r.snapshot();m0:=ma2375Merged.Load()
     var plan remotePlan
     for _,p:=range lane.spans{plan.add(p.b,p.lo,p.hi)}
     plan.flush()
     if len(plan.ranges)!=0{t.Fatal("flush left planned work")}
     limit:=time.Now().Add(time.Second)
     for r.ahead.Load()!=0&&time.Now().Before(limit){time.Sleep(time.Millisecond)}
     if r.ahead.Load()!=0{t.Fatal("prefetch didn't settle")}
     stage:=remoteStatsDelta(r.snapshot(),before)
     m:=ma2375Merged.Load()-m0
     if (m==1)!=(lane.canMerge&&mode==1){t.Fatal("incorrect grouping decision",lane.name,mode,m)}
     for _,p:=range lane.spans{
      out:=make([]byte,p.hi-p.lo)
      mustOK(t,r.readAt(p.b.side.Key,p.b.side.ObjectSize,out,p.b.side.Offset+p.lo,true))
      if !bytes.Equal(out,p.want){t.Fatal("duplicate-body routed bytes changed")}
     }
     done:=remoteStatsDelta(r.snapshot(),before)
     t.Logf("MA2375 row lane=%s rep=%d mode=%d groups=%d pregets=%d prebytes=%d totalgets=%d totalbytes=%d",lane.name,rep,mode,m,stage.Gets,stage.GetBytes,done.Gets,done.GetBytes)
    }
   }
  })
 }
 df22ReadAll(t,s,objects)
}
