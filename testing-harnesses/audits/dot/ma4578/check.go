package main

import (
 "bytes"
 "fmt"
 "io/fs"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "runtime"
 "testing"
 "time"
)

func TestMA4578PackedBackupHoldout(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 remote:=newDF22Remote(t)
 dir,samples:=df38Setup(t,remote,"ma4578",6,0)
 s,e:=OpenStore(dir);must(e)
 n,total:=0,0
 top:=filepath.Join(runtime.GOROOT(),"src")
 must(filepath.WalkDir(top,func(path string,d fs.DirEntry,e error)error{
  if e!=nil{return e}
  if d.IsDir()||!d.Type().IsRegular()||filepath.Ext(path)!=".go"||total>=12<<20{return nil}
  body,e:=os.ReadFile(path);if e!=nil{return e}
  if len(body)==0||len(body)>512<<10{return nil}
  name,e:=filepath.Rel(top,path);if e!=nil{return e}
  if _,e=s.PutObject("b",name,body,"text/plain",nil);e!=nil{return e}
  if n%41==0 {samples[name]=body}
  n++;total+=len(body)
  return nil
 }))
 if total<12<<20{t.Fatal("not a substantial organic payload",n,total)}
 s.sealSegments()
 must(s.Close())
 closeRemoteStore(dir)
 home:=t.TempDir()
 a,b,restored:=filepath.Join(home,"a"),filepath.Join(home,"b"),filepath.Join(home,"reader")
 var one,two RemoteBackupReport
 var rep RemoteRestoreReport
 measure:=func(name string,fn func()(int64,int64)){
  runtime.GC()
  var x,y runtime.MemStats
  runtime.ReadMemStats(&x)
  start:=time.Now()
  files,verified:=fn()
  dt:=time.Since(start)
  runtime.ReadMemStats(&y)
  t.Logf("MA4578 stage=%s corpus_files=%d corpus_bytes=%d packed_files=%d verified_remote_bytes=%d alloc=%d elapsed_ms=%d",name,n,total,files,verified,y.TotalAlloc-x.TotalAlloc,dt.Milliseconds())
 }
 measure("capture",func()(int64,int64){
  one,e=RemoteBackupCreate(dir,RemoteBackupOptions{Dest:a});must(e)
  if one.Files>200||one.VerifiedBytes==0||one.Bytes<2<<20{t.Fatal("fixture not mixed packed",one.Files,one.Bytes,one.VerifiedBytes)}
  return one.Files,one.VerifiedBytes
 })
 measure("linked",func()(int64,int64){
  two,e=RemoteBackupCreate(dir,RemoteBackupOptions{Dest:b,Base:a});must(e)
  if two.LinkedFiles==0||two.VerifiedBytes!=one.VerifiedBytes||two.Bytes!=one.Bytes{t.Fatal("real base or proof differs",two.LinkedFiles,two.VerifiedBytes,two.Bytes)}
  return two.Files,two.VerifiedBytes
 })
 measure("restore",func()(int64,int64){
  rep,e=RemoteBackupRestore(RemoteRestoreOptions{Artifact:b,Dest:restored,Mode:remoteRoleReader});must(e)
  if rep.VerifiedBytes!=two.VerifiedBytes||rep.Files!=two.Files||rep.Bytes!=two.Bytes{t.Fatal("restore proof differs",rep)}
  return rep.Files,rep.VerifiedBytes
 })
 ss,e:=OpenStore(restored);must(e);defer ss.Close();defer closeRemoteStore(restored)
 creds:=Credentials{AccessKeyID:"MA4578",SecretAccessKey:"loopback-only"}
 srv:=httptest.NewServer(NewServer(ss,creds,"us-east-1"));defer srv.Close()
 cfg:=syncClientConfig{Endpoint:srv.URL,Bucket:"b",Creds:creds,Region:"us-east-1",HTTPClient:srv.Client()}
 for name,want:=range samples{
  rs,got,e:=cfg.signAndDo(t.Context(),http.MethodGet,fmt.Sprintf("/b/%s",name),nil,nil)
  if e!=nil||rs.StatusCode!=200||!bytes.Equal(got,want){t.Fatal("restored signed body differs",name,e)}
 }
 t.Logf("MA4578 signed_exact=%d",len(samples))
}
