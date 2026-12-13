package main

import (
 "bytes"
 "fmt"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "slices"
 "strings"
 "sync/atomic"
 "testing"
)

func TestMA2643DirectoryFallbackReporting(t *testing.T){
 for _,mode:=range []string{"all","mixed","none"}{
  t.Run(mode,func(t *testing.T){
   p:=newDF86Peer(t,"b")
   root:=t.TempDir()
   files:=map[string][]byte{"a":[]byte("first"),"z":[]byte("second")}
   writeDirSyncTree(t,root,files)
   var infos,plain atomic.Int32
   p.mu.Lock()
   p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
    if r.URL.Path==zeros3SyncInfoPath{
     n:=infos.Add(1)
     if mode=="all"||mode=="mixed"&&n%2==1{http.NotFound(w,r);return true}
    }
    if r.Method==http.MethodPut&&strings.HasPrefix(r.URL.Path,"/b/"){plain.Add(1)}
    return false
   }
   p.mu.Unlock()
   got,e:=syncDirectory(root,"b","",p.cfg());mustOK(t,e)
   var out bytes.Buffer;printDirSyncSummary(&out,got)
   for k,b:=range files{
    if actual:=getSyncObjectBytes(t,p.ts,p.creds,p.region,"b",k);!bytes.Equal(actual,b){t.Fatal("bad output",k)}
   }
   count:=int(plain.Load())
   reported:=strings.Contains(out.String(),fmt.Sprintf("Files synced using ordinary PutObject fallback: %d",count))
   t.Logf("MA2643 report=%s accepted=%d actual_fallbacks=%d notice_matches=%t",mode,got.Synced,count,reported)
   if !got.OK()||got.Synced!=2||mode=="all"&&count!=2||mode=="mixed"&&count!=1||mode=="none"&&count!=0{t.Fatalf("wrong transport control %+v infos=%d",got,infos.Load())}
   if count>0&&!reported||count==0&&strings.Contains(out.String(),"PutObject fallback"){t.Errorf("directory fallback count not surfaced: %s",out.String())}
  })
 }
}

func TestMA2643NativeRequiredCLI(t *testing.T){
 if os.Getenv("MA2643_CHILD")=="1"{
  i:=slices.Index(os.Args,"--")
  if i<0{t.Fatal("missing CLI separator")}
  runSync(os.Args[i+1:])
  return
 }
 for _,lane:=range []string{"file_refused","dir_refused","file_healthy","dir_healthy"}{
  t.Run(lane,func(t *testing.T){
   p:=newDF86Peer(t,"b")
   root:=t.TempDir()
   local,want:=filepath.Join(root,"one"),[]byte("CLI-controlled fixture")
   mustOK(t,os.WriteFile(local,want,0600))
   uri,key:="s3://b/one","one"
   if strings.HasPrefix(lane,"dir_"){local,uri,key=root,"s3://b/tree/","tree/one"}
   refused:=strings.HasSuffix(lane,"_refused")
   var ordinary atomic.Int32
   p.mu.Lock()
   p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
    if r.URL.Path==zeros3SyncInfoPath&&refused{
     writeSyncError(w,http.StatusServiceUnavailable,"ServiceUnavailable","controlled discovery outage")
     return true
    }
    if r.Method==http.MethodPut&&strings.HasPrefix(r.URL.Path,"/b/"){ordinary.Add(1)}
    return false
   }
   p.mu.Unlock()
   if refused{
    _,e:=p.srv.store.PutObject("b",key,[]byte("preserved prior bytes"),"text/plain",nil);mustOK(t,e)
   }
   cmd:=exec.Command(os.Args[0],"-test.run=^TestMA2643NativeRequiredCLI$","--","-require-native","-endpoint",p.ts.URL,"-access-key",p.creds.AccessKeyID,"-secret-key",p.creds.SecretAccessKey,"-region",p.region,local,uri)
   cmd.Env=append(os.Environ(),"MA2643_CHILD=1")
   out,e:=cmd.CombinedOutput()
   t.Logf("MA2643 cli=%s ordinary=%d exit_ok=%t",lane,ordinary.Load(),e==nil)
   if ordinary.Load()!=0{t.Fatal("strict CLI issued ordinary PUT")}
   got:=getSyncObjectBytes(t,p.ts,p.creds,p.region,"b",key)
   if refused{
    if ee,ok:=e.(*exec.ExitError);!ok||ee.ExitCode()!=1||!bytes.Contains(out,[]byte("native delta sync required"))||string(got)!="preserved prior bytes"{t.Fatalf("strict refusal incorrect %v: %s",e,out)}
   } else if e!=nil||!bytes.Equal(got,want){t.Fatalf("healthy strict sync incorrect %v: %s",e,out)}
  })
 }
}
