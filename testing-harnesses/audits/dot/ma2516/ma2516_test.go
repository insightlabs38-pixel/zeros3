package main

import(
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "os"
 "path/filepath"
 "testing"
)

func TestMA2516SignedProjectedAndLegacy(t *testing.T){
 p:=newDF86Peer(t,"b")
 root:=os.Getenv("MA2516_CORPUS")
 keys:=[]string{"releases/curl %#.tar.gz","releases/cmake ?.tar.gz","empty/snow 雪"}
 files:=map[string][]byte{}
 for i,key:=range keys{
  var data []byte
  if i<2{
   name:=[]string{"curl-8.24.0.tar.gz","cmake-4.3.6.tar.gz"}[i]
   var err error
   data,err=os.ReadFile(filepath.Join(root,name));mustOK(t,err)
  }
  files[key]=data
  _,e:=p.srv.store.PutObject("b",key,data,"application/octet-stream",map[string]string{"project":"yes","fixture":"release"})
  mustOK(t,e)
 }
 ask:=[]nativeBatchObject{
  {Bucket:"b",Key:keys[0]},{Bucket:"b",Key:keys[1]},{Bucket:"b",Key:keys[2]},
  {Bucket:"b",Key:"not-there"},{Bucket:"not-there",Key:"not-there"},{Bucket:"b",Key:""},
 }
 cfg:=p.cfg()
 call:=func(items []nativeBatchObject) ([]nativeBatchItem,int){
  data,e:=json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version:nativeBatchVersion,Items:items});mustOK(t,e)
  res,reply,e:=cfg.signAndDoLimit(context.Background(),http.MethodPost,nativeBatchDescribe,data,map[string]string{"Content-Type":"application/json"},maxNativeBatchBytes)
  mustOK(t,e)
  if res.StatusCode!=http.StatusOK {t.Fatalf("descriptor status %d",res.StatusCode)}
  var batch nativeBatchEnvelope[nativeBatchItem]
  mustOK(t,json.Unmarshal(reply,&batch))
  if batch.Version!=nativeBatchVersion||len(batch.Items)!=len(items){t.Fatal("invalid signed batch response")}
  return batch.Items,len(reply)
 }
 full,fullWire:=call(ask)
 for i:=range ask {ask[i].IdentityOnly=true}
 projected,projectWire:=call(ask)
 for i,key:=range keys{
  a,e:=nativeObjectDescription(full[i],ask[i]);mustOK(t,e)
  if a.Size!=int64(len(files[key])){t.Fatal("incorrect ordinary length")}
  oldTag,e:=nativeDestinationETag(full[i],ask[i]);mustOK(t,e)
  newTag,e:=nativeDestinationETag(projected[i],ask[i]);mustOK(t,e)
  var marker nativeBatchIdentity
  mustOK(t,json.Unmarshal(projected[i].Body,&marker))
  if oldTag!=a.ETag||newTag!=oldTag||!marker.IdentityOnly||marker.VersionID!=a.VersionID||
   (i<2&&len(a.Chunks)<8){t.Fatalf("old/new descriptor mismatch %s",key)}
 }
 for i:=3;i<len(ask);i++{
  if full[i].Status!=projected[i].Status||!bytes.Equal(full[i].Body,projected[i].Body){t.Fatal("missing/invalid status changed")}
 }
 if projectWire*4>=fullWire{t.Fatalf("wide control did not shrink: %d→%d",fullWire,projectWire)}
 t.Logf("MA2516 full-wire=%d project-wire=%d",fullWire,projectWire)
 // Signed destination planning then the real metadata-preserving commit.
 dir:=t.TempDir();writeDirSyncTree(t,dir,files)
 cfg.ContentType="application/octet-stream"
 result,e:=syncDirectory(dir,"b","",cfg);mustOK(t,e)
 if !result.OK()||result.Synced!=len(files)||result.Stats.UploadedBytes!=0{t.Fatalf("unnecessary transfer: %+v",result)}
 for key,want:=range files{
  res,got,e:=cfg.signAndDo(context.Background(),http.MethodGet,syncObjectPath("b",key),nil,nil)
  mustOK(t,e)
  if res.StatusCode!=http.StatusOK||!bytes.Equal(got,want){t.Fatalf("escaped signed read differs for %q: %d",key,res.StatusCode)}
 }
 for _,key:=range keys{
  hist,cur,e:=p.srv.store.ListVersions("b",key);mustOK(t,e)
  if len(hist)!=1||cur==nil{t.Fatal(fmt.Sprintf("version change for %q: %d",key,len(hist)))}
 }
}
