package main
import(
 "bytes"
 "os"
 "path/filepath"
 "sync/atomic"
 "testing"
)
func TestMA2627AtomicSourceReplacementWithSameTimestamp(t *testing.T){
 oldHook:=syncTestHookBeforeMutationCheck
 defer func(){syncTestHookBeforeMutationCheck=oldHook}()
 previous:=[]byte("prior destination")
 old:=genRandomBytes(262701,200000)
 next:=genRandomBytes(262702,len(old))
 sibling:=genRandomBytes(262703,170000)
 for _,dir:=range []bool{false,true}{
  root:=t.TempDir()
  side:=t.TempDir()
  files:=map[string][]byte{"a":old,"z":sibling}
  writeDirSyncTree(t,root,files)
  local:=filepath.Join(root,"a")
  p:=newDF86Peer(t,"b")
  _,e:=p.srv.store.PutObject("b","a",previous,"application/octet-stream",nil);mustOK(t,e)
  info,e:=os.Stat(local);mustOK(t,e)
  over:=filepath.Join(side,"new-a")
  mustOK(t,os.WriteFile(over,next,0600))
  mustOK(t,os.Chtimes(over,info.ModTime(),info.ModTime()))
  var hit atomic.Bool
  syncTestHookBeforeMutationCheck=func(cfg syncClientConfig){
   if cfg.LocalPath!=local||hit.Swap(true){return}
   if e:=os.Rename(over,local);e!=nil{t.Error(e);return}
   after,e:=os.Stat(local)
   if e!=nil||after.Size()!=info.Size()||!after.ModTime().Equal(info.ModTime())||os.SameFile(after,info){
    t.Error("same-size/timestamp replacement control not reached",e)
   }
  }
  cfg:=p.cfg();cfg.Bucket,cfg.Key,cfg.LocalPath="b","a",local
  ok:=false
  if dir{
   res,err:=syncDirectory(root,"b","",p.cfg());mustOK(t,err)
   other:=getSyncObjectBytes(t,p.ts,p.creds,p.region,"b","z")
   ok=res.Synced==1&&res.Failed==1&&bytes.Equal(other,sibling)
  }else{
   _,err:=syncFile(cfg)
   ok=err!=nil
  }
  syncTestHookBeforeMutationCheck=nil
  current:=getSyncObjectBytes(t,p.ts,p.creds,p.region,"b","a")
  versions:=df88VersionCount(t,p,"b","a")
  t.Logf("MA2627 directory=%t hook=%t retained=%t versions=%d",dir,hit.Load(),bytes.Equal(current,previous),versions)
  if !hit.Load()||!ok||!bytes.Equal(current,previous)||versions!=1{t.Fatal("same-timestamp replacement overwrote the previous version",dir)}
 }
}
