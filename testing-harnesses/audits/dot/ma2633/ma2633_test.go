package main

import (
 "bytes"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "testing"
)

func TestMA2633NamespaceLostAcknowledgement(t *testing.T) {
 for _, name:=range []string{"unchanged_destination","intervening_writer"} {
  t.Run(name,func(t *testing.T) {
   p:=newDF86ReplPeers(t,4)
   bodies:=df86ReplObjects(t,p.src,6)
   host:=strings.TrimPrefix(p.cfg.Dest.Endpoint,"http://")
   var forwarded atomic.Bool
   const key="replica/000"
   writer:=[]byte("separate operator publication after completed native replication")
   p.intercept=func(w http.ResponseWriter,r *http.Request)bool {
    if r.Host!=host || r.URL.Path!=nativeBatchCommit || forwarded.Swap(true) { return false }
    answer:=httptest.NewRecorder()
    p.dst.ServeHTTP(answer,r)
    if answer.Code!=http.StatusOK { t.Error("native call did not complete",answer.Code) }
    _,body,e:=p.dst.store.GetObject("destination",key)
    if e!=nil || !bytes.Equal(body,bodies["objects/000"]) { t.Error("native publication not observed",e) }
    if name=="intervening_writer" {
     if _,e:=p.dst.store.PutObject("destination",key,writer,"text/plain",map[string]string{"owner":"operator"});e!=nil { t.Error(e) }
    }
    panic(http.ErrAbortHandler)
   }
   result,e:=replicateNamespace(p.cfg); mustOK(t,e)
   _,body,e:=p.dst.store.GetObject("destination",key); mustOK(t,e)
   hist,_,e:=p.dst.store.ListVersions("destination",key);mustOK(t,e)
   _,man,e:=p.dst.store.HeadObject("destination",key); mustOK(t,e)
   writerExact:=bytes.Equal(body,writer) && len(man.Metadata)==1 && man.Metadata[0]==(metadataKV{Key:"owner",Value:"operator"})
   for source,want:=range bodies {
    k:="replica/"+strings.TrimPrefix(source,"objects/")
    if k==key {continue}
    _,got,e:=p.dst.store.GetObject("destination",k);mustOK(t,e)
    if !bytes.Equal(got,want) {t.Fatal("unrelated copy changed",k)}
   }
   n:=p.count("destination "+zeros3SyncCommitPath)
   t.Logf("MA2633 lane=%s completed=%t point_posts=%d history_rows=%d target_is_writer=%t target_is_source=%t replicated=%d failed=%d",name,forwarded.Load(),n,len(hist),writerExact,bytes.Equal(body,bodies["objects/000"]),result.Replicated,result.Failed)
   if !forwarded.Load(){t.Fatal("did not exercise acknowledged-by-server native batch")}
   if name=="intervening_writer" && !writerExact {t.Error("fresh fallback superseded an intervening operator write")}
   if name=="unchanged_destination" && len(hist)!=0 {t.Error("fresh fallback added a second publication")}
  })
 }
}
