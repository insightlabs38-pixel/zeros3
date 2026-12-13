package main

import(
 "bytes"
 "net/http"
 "net/http/httptest"
 "sync/atomic"
 "testing"
)
func TestMA2625RestoreWhileReplyIsLost(t *testing.T){
 root:=t.TempDir()
 old:=genRandomBytes(262501,190000)
 desired:=genRandomBytes(262502,220000)
 neighbor:=genRandomBytes(262503,180000)
 writeDirSyncTree(t,root,map[string][]byte{"a":desired,"z":neighbor})
 p:=newDF86Peer(t,"b")
 original,e:=p.srv.store.PutObject("b","a",old,"application/octet-stream",nil);mustOK(t,e)
 var hit atomic.Bool
 var restoreSeq atomic.Uint64
 p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
  if r.URL.Path!=nativeBatchCommit||hit.Swap(true){return false}
  rec:=httptest.NewRecorder();p.srv.ServeHTTP(rec,r)
  if rec.Code!=http.StatusOK{t.Error("native batch did not execute",rec.Code)}
  switched,e:=p.srv.store.lookupObject("b","a")
  if e!=nil||switched.manifestUUID==original.manifestUUID||switched.seq<=original.seq{t.Error("did not observe batch publication",e)}
  history,_,err:=p.srv.store.ListVersions("b","a")
  if err!=nil{t.Error(err);panic(http.ErrAbortHandler)}
  var version string
  for _,v:=range history{if v.manifestUUID==original.manifestUUID{version=v.versionID;break}}
  if version==""{t.Error("original manifest is not retained");panic(http.ErrAbortHandler)}
  restored,_,e:=p.srv.store.RestoreObjectVersion("b","a",version)
  if e!=nil||restored.manifestUUID!=original.manifestUUID||restored.etag!=original.etag||restored.seq<=original.seq{
   t.Errorf("restore did not reuse manifest and ETag with a new sequence: %v",e)
  }else{restoreSeq.Store(restored.seq)}
  panic(http.ErrAbortHandler)
 }
 out,e:=syncDirectory(root,"b","",p.cfg());mustOK(t,e)
 now,e:=p.srv.store.lookupObject("b","a");mustOK(t,e)
 got:=getSyncObjectBytes(t,p.ts,p.creds,p.region,"b","a")
 other:=getSyncObjectBytes(t,p.ts,p.creds,p.region,"b","z")
 t.Logf("MA2625 hit=%t original_seq=%d restore_seq=%d final_seq=%d restore_current=%t after_exact=%t synced=%d failed=%d",hit.Load(),original.seq,restoreSeq.Load(),now.seq,bytes.Equal(got,old),bytes.Equal(other,neighbor),out.Synced,out.Failed)
 if !hit.Load()||restoreSeq.Load()==0||!bytes.Equal(other,neighbor){t.Fatal("controlled restore/neighbor was not exercised")}
 if now.seq!=restoreSeq.Load()||!bytes.Equal(got,old)||out.Synced!=1||out.Failed!=1{
  t.Errorf("lost-reply recovery replaced the subsequent restore: %+v",out)
 }
}
