package main

import(
 "bytes"
 "net/http"
 "os"
 "path/filepath"
 "sync/atomic"
 "testing"
)
func TestMA2597MutationDuringUploadFallback(t *testing.T){
 old:=bulkTargetBytes;bulkTargetBytes=64<<10;t.Cleanup(func(){bulkTargetBytes=old})
 root:=t.TempDir()
 a:=genRandomBytes(259701,2<<20)
 b:=genRandomBytes(259702,256<<10)
 writeDirSyncTree(t,root,map[string][]byte{"a":a,"b":b})
 p:=newDF86Peer(t,"b")
 previous:=[]byte("prior destination")
 _,err:=p.srv.store.PutObject("b","a",previous,"application/octet-stream",nil);mustOK(t,err)
 var hit atomic.Int64
 p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
  if r.URL.Path!=zeros3BulkUploadPath||hit.Add(1)!=2{return false}
  if e:=os.WriteFile(filepath.Join(root,"a"),nil,0600);e!=nil{t.Error(e)}
  writeSyncError(w,http.StatusInternalServerError,"InternalError","injected deferred batch failure")
  return true
 }
 cfg:=p.cfg();cfg.Workers=1
 out,err:=syncDirectory(root,"b","",cfg);mustOK(t,err)
 if hit.Load()<2{t.Fatal("shared failure not reached")}
 gotA:=getSyncObjectBytes(t,p.ts,p.creds,p.region,"b","a")
 gotB:=getSyncObjectBytes(t,p.ts,p.creds,p.region,"b","b")
 v:=df88VersionCount(t,p,"b","a")
 t.Logf("MA2597 attempts=%d synced=%d failed=%d a_len=%d a_versions=%d b_exact=%t logical=%d uploaded=%d reused=%d missing=%d chunks=%d",hit.Load(),out.Synced,out.Failed,len(gotA),v,bytes.Equal(gotB,b),out.Stats.LogicalBytes,out.Stats.UploadedBytes,out.Stats.ChunksReused,out.Stats.MissingChunkOccur,out.Stats.TotalChunks)
 if out.Synced!=1||out.Failed!=1||!bytes.Equal(gotA,previous)||v!=1||!bytes.Equal(gotB,b){t.Errorf("file changed after shared scan was committed or unaffected sibling failed: %+v",out)}
 if out.Stats.UploadedBytes>out.Stats.LogicalBytes||out.Stats.ChunksReused<0||out.Stats.MissingChunkOccur>out.Stats.TotalChunks{t.Errorf("inconsistent committed-files accounting: %+v",out.Stats)}
}
