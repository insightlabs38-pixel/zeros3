package main
import(
 "bytes"
 "net/http"
 "os"
 "path/filepath"
 "sync/atomic"
 "testing"
)
func TestMA2629PointRestorePrecondition(t *testing.T){
 old:=genRandomBytes(262901,180000);desired:=genRandomBytes(262902,220000)
 fn:=filepath.Join(t.TempDir(),"upload")
 mustOK(t,os.WriteFile(fn,desired,0600))
 for _,mode:=range []string{"sync","replicate"}{
  t.Run(mode,func(t *testing.T){
   p:=newDF86Peer(t,"b")
   cfg:=p.cfg();cfg.Bucket,cfg.Key,cfg.LocalPath="b","target",fn
   before,e:=p.srv.store.PutObject("b","target",old,"application/octet-stream",nil);mustOK(t,e)
   var hit atomic.Bool
   var restoredAt atomic.Uint64
   p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
    if r.URL.Path!=zeros3SyncCommitPath||hit.Swap(true){return false}
    if _,e:=p.srv.store.PutObject("b","target",[]byte("other controlled value"),"application/octet-stream",nil);e!=nil{t.Error(e);return false}
    hist,_,e:=p.srv.store.ListVersions("b","target");if e!=nil{t.Error(e);return false}
    for _,v:=range hist{
     if v.manifestUUID!=before.manifestUUID{continue}
     after,_,e:=p.srv.store.RestoreObjectVersion("b","target",v.versionID)
     if e!=nil||after.seq<=before.seq||after.manifestUUID!=before.manifestUUID||after.etag!=before.etag{t.Error("restore did not exercise intended sequence change",e)}
     if e==nil{restoredAt.Store(after.seq)}
     return false
    }
    t.Error("missing historical control")
    return false
   }
   if mode=="sync"{_,e=syncFile(cfg)}else{
    source:=newDF86Peer(t,"b")
    _,e=source.srv.store.PutObject("b","from",desired,"application/octet-stream",nil);mustOK(t,e)
    from:=source.cfg();from.Bucket,from.Key="b","from"
    _,e=replicateObject(replicateConfig{Source:from,Dest:cfg})
   }
   now,e2:=p.srv.store.lookupObject("b","target");mustOK(t,e2)
   payload:=getSyncObjectBytes(t,p.ts,p.creds,p.region,"b","target")
   t.Logf("MA2629 mode=%s old_seq=%d restored_seq=%d observed_seq=%d error=%v",mode,before.seq,restoredAt.Load(),now.seq,e)
   if !hit.Load()||restoredAt.Load()==0||e==nil||now.seq!=restoredAt.Load()||!bytes.Equal(payload,old){
    t.Fatal("a point sync replaced the independently restored revision",e)
   }
  })
 }
}
