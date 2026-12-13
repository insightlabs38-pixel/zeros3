package main

import (
 "bytes"
 "errors"
 "net/http"
 "sync/atomic"
 "testing"
)

func TestMA2634AuthorityImportRejectsRestoredGeneration(t *testing.T){
 src,cur,newDest:=df88AuthNamespace(t,3)
 dst:=newDest(true)
 const target="cur/c01"
 original,body,e:=dst.s.GetObject("b",target);mustOK(t,e)
 if bytes.Equal(cur[target],body){t.Fatal("qualified authority base equals desired representation")}
 var restored atomic.Uint64
 var intercepted atomic.Bool
 res,imports:=df88ReplicateCur(t,src,dst,3,func(_ http.ResponseWriter,r *http.Request,key string)bool{
  if key!=target || r.URL.Path!=zeros3AuthImportPath || intercepted.Swap(true){return false}
  if _,e:=dst.s.PutObject("b",target,[]byte("independent temporary publication"),"text/plain",nil);e!=nil{t.Error(e);return false}
  history,_,e:=dst.s.ListVersions("b",target)
  if e!=nil{t.Error(e);return false}
  for _,h:=range history{
   if h.manifestUUID!=original.manifestUUID{continue}
   next,_,e:=dst.s.RestoreObjectVersion("b",target,h.versionID)
   if e!=nil{t.Error(e);return false}
   if next.seq<=original.seq || next.manifestUUID!=original.manifestUUID || next.etag!=original.etag{
    t.Error("restore did not reuse bytes and advance publication")
   }
   restored.Store(next.seq)
   return false
  }
  t.Error("missing archive record")
  return false
 })
 current,got,e:=dst.s.GetObject("b",target);mustOK(t,e)
 t.Logf("MA2634 imports=%v target_seen=%t observed=%d restored=%d final=%d",imports,intercepted.Load(),original.seq,restored.Load(),current.seq)
 if !intercepted.Load() || current.seq!=restored.Load() || !bytes.Equal(body,got) || res.Failed!=1 || res.Replicated!=len(cur)-1 || res.Failures[0].Key!=target || !errors.Is(res.Failures[0].Err,errSyncRemoteConflict){
  t.Fatalf("unexpected authority restore result: %+v",res)
 }
 for k,want:=range cur {
  if k==target{continue}
  _,got,e:=dst.s.GetObject("b",k);mustOK(t,e)
  if !bytes.Equal(got,want){t.Fatal("unexpected neighbor",k)}
 }
}
