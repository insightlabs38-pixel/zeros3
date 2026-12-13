package main

import(
 "fmt"
 "maps"
 "testing"
)

func TestMA2515SameSetContracts(t *testing.T){
 for _,lane:=range []string{"disjoint","one-overlap","all-overlap","all-warm"}{
  t.Run(lane,func(t *testing.T){
   p:=newDF86ReplPeers(t,12)
   bodies:=df86ReplObjects(t,p.src,24)
   objects,_,e:=namespaceReplicationObjects(p.cfg);mustOK(t,e)
   session:=newSyncSession()
   src,e:=session.discover(p.cfg.Source);mustOK(t,e)
   dst,e:=session.discover(p.cfg.Dest);mustOK(t,e)
   first,second:=&nativeReplWindow{objects:objects[:12]},&nativeReplWindow{objects:objects[12:]}
   if lane=="all-overlap"||lane=="all-warm" {
    bodies=map[string][]byte{}
    for i:=0;i<24;i++{
     key:=fmt.Sprintf("objects/%03d",i)
     data:=genRandomBytes(int64(700+i%12),13000)
     bodies[key]=data
     _,e=p.src.store.PutObject("source",key,data,"application/octet-stream",nil);mustOK(t,e)
    }
   }else if lane=="one-overlap" {
    state:=bodies[objects[0].Key]
    key:=objects[12].Key
    bodies[key]=state
    _,e=p.src.store.PutObject("source",key,state,"text/plain",nil);mustOK(t,e)
   }
   mustOK(t,planNativeReplWindow(p.cfg,first))
   result:=nsReplicateResult{Discovered:len(objects)}
   if lane!="all-warm"{mustOK(t,planNativeReplWindow(p.cfg,second))}
   delivered,e:=runNativeReplWindow(p.cfg,src,dst,4,first,nil,&result);mustOK(t,e)
   if lane=="all-warm"{mustOK(t,planNativeReplWindow(p.cfg,second))}
   firstSaved,secondSaved:=maps.Clone(first.missing),maps.Clone(second.missing)
   want:=maps.Clone(second.missing)
   intersections:=0
   for key:=range delivered{if want[key]{intersections++;delete(want,key)}}
   if (lane=="disjoint"&&intersections!=0)||(lane=="one-overlap"&&intersections!=1)||
      (lane=="all-overlap"&&(intersections==0||len(want)!=0))||(lane=="all-warm"&&len(second.want)!=0){
     t.Fatalf("wrong fixture: lane=%s second wants=%d intersections=%d",lane,len(second.want),intersections)
   }
   actual,e:=runNativeReplWindow(p.cfg,src,dst,4,second,delivered,&result);mustOK(t,e)
   if !maps.Equal(actual,want)||!maps.Equal(firstSaved,first.missing)||!maps.Equal(secondSaved,second.missing)||!result.OK()||
     result.Replicated!=24||len(delivered)+len(actual)!=result.Stats.UniqueChunksUploaded{
      t.Fatalf("membership or accounting differs: %+v",result)
   }
   df86CheckReplica(t,p.dst,bodies)
   t.Logf("MA2515 lane=%s prev=%d second=%d transferred=%d",lane,len(delivered),len(second.want),len(actual))
  })
 }
}
