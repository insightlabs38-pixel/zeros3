package main

import (
 "bytes"
 "errors"
 "net/http"
 "net/http/httptest"
 "sync/atomic"
 "testing"
)

func TestMA2632AbsentRecoveryTradeoff(t *testing.T) {
 for _, name := range []string{"normal","reply_lost","not_delivered","different_writer"} {
  t.Run(name, func(t *testing.T) {
   root:=t.TempDir()
   files:=map[string][]byte{"a":genRandomBytes(263201,180000),"z":genRandomBytes(263202,210000)}
   writeDirSyncTree(t,root,files)
   p:=newDF86Peer(t,"b"); var hit atomic.Bool; var perFilePost atomic.Int32
   writer:=[]byte("other independently committed object")
   p.intercept=func(w http.ResponseWriter,r *http.Request) bool {
    if r.URL.Path==zeros3SyncCommitPath { perFilePost.Add(1) }
    if r.URL.Path!=nativeBatchCommit || hit.Swap(true) { return false }
    switch name {
     case "normal": return false
     case "reply_lost": p.srv.ServeHTTP(httptest.NewRecorder(),r)
     case "different_writer":
      if _,e:=p.srv.store.PutObject("b","a",writer,"text/plain",nil); e!=nil { t.Error(e) }
      p.srv.ServeHTTP(httptest.NewRecorder(),r)
    }
    panic(http.ErrAbortHandler)
   }
   result,err:=syncDirectory(root,"b","",p.cfg()); mustOK(t,err)
   t.Logf("MA2632 mode=%s hit=%t sync=%d failed=%d replay_posts=%d",name,hit.Load(),result.Synced,result.Failed,perFilePost.Load())
   if !hit.Load() || perFilePost.Load()!=0 { t.Fatalf("wrong lane: %+v",result) }
   for _,k:=range []string{"a","z"} {
    switch {
     case name=="not_delivered":
      _,e:=p.srv.store.lookupObject("b",k)
      if !errors.Is(e,errNoSuchKey) { t.Fatalf("%s: unexpected lookup: %v",k,e) }
     case name=="different_writer" && k=="a":
      if !bytes.Equal(getSyncObjectBytes(t,p.ts,p.creds,p.region,"b","a"),writer) || df88VersionCount(t,p,"b","a")!=1 { t.Fatal("different writer changed") }
     default:
      if !bytes.Equal(getSyncObjectBytes(t,p.ts,p.creds,p.region,"b",k),files[k]) || df88VersionCount(t,p,"b",k)!=1 { t.Fatal("wrong object or extra version",k) }
    }
   }
   switch name {
   case "not_delivered":
    if result.Synced!=0 || result.Failed!=2 { t.Fatalf("%+v",result) }
    for _,fail:=range result.Failures { if !errors.Is(fail.Err,errSyncAbsentCommitUnresolved) { t.Fatalf("%+v",fail) } }
   case "different_writer":
    if result.Synced!=1 || result.Failed!=1 || !errors.Is(result.Failures[0].Err,errSyncRemoteConflict) { t.Fatalf("%+v",result) }
   default:
    if result.Synced!=2 || !result.OK() { t.Fatalf("%+v",result) }
   }
  })
 }
}
