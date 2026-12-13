package main

import (
 "bytes"
 "net/http"
 "net/http/httptest"
 "sync/atomic"
 "testing"
)
func TestMA2594SameETagAmbiguousDirectoryCommit(t *testing.T) {
 files:=map[string][]byte{"a-first":genRandomBytes(259401,180000),"z-last":genRandomBytes(259402,200000)}
 root:=t.TempDir()
 writeDirSyncTree(t,root,files)
 for _,mode:=range []string{"clean","forward-drop","drop-before"}{
  t.Run(mode,func(t *testing.T){
   p:=newDF86Peer(t,"b")
   prior:=map[string]string{}
   for k,body:=range files{
    _,err:=p.srv.store.PutObject("b",k,body,"application/octet-stream",nil);mustOK(t,err)
    sc:=p.cfg();sc.Bucket,sc.Key="b",k
    yes,etag,_,err:=describeSyncDestination(sc);mustOK(t,err)
    if !yes||etag==""{t.Fatal("missing existing ETag",k)}
    prior[k]=etag
   }
   var hit atomic.Bool
   p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
    if mode=="clean"||r.URL.Path!=nativeBatchCommit||hit.Swap(true){return false}
    if mode=="forward-drop"{
     rec:=httptest.NewRecorder();p.srv.ServeHTTP(rec,r)
     if rec.Code!=http.StatusOK{t.Error("original batch was not committed",rec.Code)}
    }
    panic(http.ErrAbortHandler)
   }
   result,err:=syncDirectory(root,"b","",p.cfg());mustOK(t,err)
   if !result.OK()||result.Synced!=len(files)||hit.Load()!=(mode!="clean"){t.Fatalf("did not exercise %s: %+v",mode,result)}
   for _,k:=range []string{"a-first","z-last"}{
    got:=getSyncObjectBytes(t,p.ts,p.creds,p.region,"b",k)
    sc:=p.cfg();sc.Bucket,sc.Key="b",k
    exists,etag,_,err:=describeSyncDestination(sc);mustOK(t,err)
    versions:=df88VersionCount(t,p,"b",k)
    t.Logf("MA2594 mode=%s key=%s versions=%d same_etag=%t exact=%t",mode,k,versions,prior[k]==etag,bytes.Equal(got,files[k]))
    if !exists||prior[k]!=etag||!bytes.Equal(got,files[k]){t.Fatal("existing same-ETag control not reached",k)}
    if versions!=2{t.Errorf("%s: one original plus one new version wanted, got %d",k,versions)}
   }
  })
 }
}
