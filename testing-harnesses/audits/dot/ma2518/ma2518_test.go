package main

import(
 "bufio"
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)

func TestMA2518LegacyPeerProcess(t *testing.T){
 if os.Getenv("MA2518_PEER_CHILD")=="1" {
  _,srv,_,_:=newSyncTestServer(t)
  mustOK(t,srv.store.CreateBucket("b"))
  fixtures:=df86Tree(24)
  for k,v:=range fixtures {
   _,e:=srv.store.PutObject("b",k,v,"application/octet-stream",nil);mustOK(t,e)
  }
  var projected,full,commits atomic.Int64
  ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
   if r.URL.Path==nativeBatchCommit{commits.Add(1)}
   if r.URL.Path!=nativeBatchDescribe{srv.ServeHTTP(w,r);return}
   body,e:=io.ReadAll(io.LimitReader(r.Body,maxNativeBatchBytes+1));if e!=nil{t.Error(e);return}
   r.Body.Close()
   r.Body=io.NopCloser(bytes.NewReader(body))
   if bytes.Contains(body,[]byte(`"identity_only":true`)){projected.Add(1)}
   out:=httptest.NewRecorder()
   srv.ServeHTTP(out,r)
   var reply nativeBatchEnvelope[nativeBatchItem]
   if out.Code==200 {
    if e:=json.Unmarshal(out.Body.Bytes(),&reply);e!=nil{t.Error(e)}
    for _,item:=range reply.Items {
     if item.Status!=200{continue}
     var d syncObjectDescriptor
     if e:=json.Unmarshal(item.Body,&d);e!=nil{t.Error(e)}
     if d.ETag==""||(d.Size!=0&&len(d.Chunks)==0)||bytes.Contains(item.Body,[]byte(`"identity_only"`)){t.Error("not a full v3 descriptor")}
     full.Add(1)
    }
   }
   for k,vals:=range out.Header(){for _,v:=range vals{w.Header().Add(k,v)}}
   w.WriteHeader(out.Code)
   w.Write(out.Body.Bytes())
  }))
  fmt.Println("MA2518 endpoint",ts.URL)
  _,e:=io.Copy(io.Discard,os.Stdin);mustOK(t,e)
  ts.Close()
  for k,want:=range fixtures {
   _,got,e:=srv.store.GetObject("b",k);mustOK(t,e)
   if !bytes.Equal(got,want){t.Fatalf("legacy store differs for %q",k)}
   history,cur,e:=srv.store.ListVersions("b",k);mustOK(t,e)
   if len(history)!=1||cur==nil{t.Fatalf("legacy publish missing for %q",k)}
  }
  fmt.Printf("MA2518 legacy-control projected-requests=%d full-items=%d commits=%d\n",projected.Load(),full.Load(),commits.Load())
  if projected.Load()!=1||full.Load()!=int64(len(fixtures))||commits.Load()!=1 {t.Fatal("not exercising legacy v3 fallback")}
  return
 }
 exe:=os.Getenv("MA2518_PEER_BINARY")
 if exe==""{t.Skip("requires exact legacy test binary")}
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,exe,"-test.run","^TestMA2518LegacyPeerProcess$","-test.count=1","-test.timeout=26s")
 cmd.Env=append(os.Environ(),"MA2518_PEER_CHILD=1")
 stdout,e:=cmd.StdoutPipe();mustOK(t,e)
 stdIn,e:=cmd.StdinPipe();mustOK(t,e);defer stdIn.Close()
 var stderr bytes.Buffer;cmd.Stderr=&stderr
 mustOK(t,cmd.Start())
 scan:=bufio.NewScanner(stdout)
 endpoint:=""
 for scan.Scan(){
  if u,ok:=strings.CutPrefix(scan.Text(),"MA2518 endpoint ");ok{endpoint=u;break}
 }
 if endpoint==""{cancel();_ = cmd.Wait();t.Fatalf("legacy endpoint not observed: %s",stderr.String())}
 fixtures:=df86Tree(24)
 root:=t.TempDir();writeDirSyncTree(t,root,fixtures)
 local:=newDF86Peer(t,"b").cfg()
 local.Endpoint=endpoint
 result,e:=syncDirectory(root,"b","",local)
 mustOK(t,e)
 if !result.OK()||result.Synced!=len(fixtures)||result.Stats.UploadedBytes!=0{t.Fatalf("legacy sync: %+v",result)}
 mustOK(t,stdIn.Close())
 saw:=false
 for scan.Scan(){
  if strings.HasPrefix(scan.Text(),"MA2518 legacy-control "){t.Log(scan.Text());saw=true}
 }
 mustOK(t,scan.Err());mustOK(t,cmd.Wait())
 if !saw{t.Fatal("legacy result was not observed")}
}
