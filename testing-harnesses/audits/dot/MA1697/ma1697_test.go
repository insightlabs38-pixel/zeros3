package main

import (
 "fmt"
 "maps"
 "reflect"
 "testing"
)

func TestMA1697CurrentBaseOverlayProjection(t *testing.T){
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 for _,bucket:=range []string{"b","c"}{mustOK(t,s.CreateBucket(bucket))}
 key:=func(i int)string{return fmt.Sprintf("k-%04d",i)}
 put:=func(b string,i int,v string){
  _,err:=s.PutObject(b,key(i),[]byte(fmt.Sprintf("contents %d/%s",i,v)),"application/octet-stream",nil)
  mustOK(t,err)
 }
 for i:=range 129{put("b",i,"original");if i%2==0{put("c",i,"other")}}
 mustOK(t,s.nsConsolidate(true))
 for i:=range 18{put("b",i,"new value")}
 mustOK(t,s.DeleteObject("b",key(50)))
 put("c",533,"new key")
 s.sealSegments()
 legacy,e:=s.snapshotNamespace();mustOK(t,e)
 direct,e:=s.currentReachSteps();mustOK(t,e)
 if len(legacy)!=len(direct)||cap(direct)!=len(direct){t.Fatal("current-root capacity mismatch",len(legacy),len(direct),cap(direct))}
 for i,o:=range legacy{
  r:=reachStep{kind:stepManifest,scope:scopeCurrent,bucket:o.bucket,key:o.key,uuid:o.entry.manifestUUID,sha:o.entry.manifestSHA256,size:o.entry.size}
  if !reflect.DeepEqual(r,direct[i]){t.Fatal("current root changed",i,r,direct[i])}
 }
 observed:=0
 a,e:=s.computeReachabilityObserved(false,func(_ rootScope,_,_ string,_ []chunkRef){observed++});mustOK(t,e)
 b,e:=s.computeReachability(false);mustOK(t,e)
 if !a.OK()||!b.OK()||observed!=a.CurrentRootCount+a.HistoricalRootCount||!maps.Equal(a.ManifestSHA,b.ManifestSHA)||!maps.Equal(a.ChunkLength,b.ChunkLength){t.Fatal("exact observed and unobserved roots differ",observed,a.CurrentRootCount,a.HistoricalRootCount)}
}
