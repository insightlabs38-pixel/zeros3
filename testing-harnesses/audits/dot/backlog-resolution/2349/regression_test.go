package main
import(
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "encoding/binary"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "sync/atomic"
 "testing"
 "time"
)
type replMeter2349 struct{srv *httptest.Server;requests,imports,exports,upload atomic.Int64}
func meterRepl2349(s *Store,c Credentials)*replMeter2349{
 m:=&replMeter2349{};handler:=NewServer(s,c,"us-east-1")
 m.srv=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){m.requests.Add(1);if r.URL.Path==zeros3AuthImportPath{m.imports.Add(1);m.upload.Add(r.ContentLength)};if r.URL.Path==zeros3AuthExportPath{m.exports.Add(1)};handler.ServeHTTP(w,r)}))
 return m
}
func TestBacklogActualSignedThinReplica2349(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e)
 source,e:=OpenStore(t.TempDir());must(e);defer source.Close();must(source.CreateBucket("history"));must(source.KeepVersions("history"))
 var bodies [][]byte;var hashes [][32]byte;p:=bytes.Clone(raw[:2<<20])
 for i:=range 4{p=bytes.Clone(p);for at:=i*127;at<len(p);at+=16384{p[at]^=byte(i+1)};_,e=source.PutObject("history","body",p,"application/octet-stream",nil);must(e);bodies=append(bodies,p);hashes=append(hashes,sha256.Sum256(p))}
 report,e:=source.AuthorityMigrate(AuthPolicy{Bucket:"history",Prefix:"body",Apply:true,AllowDelta:true,MinSaving:.001,MinObject:32768,MaxDepth:3,MaxBases:1,Candidates:4,Workers:2,Order:"oldest"});must(e)
 var chain []*authRecord;var target,base []byte
 for i,h:=range hashes{r,e:=source.authLoad(h);must(e);if r==nil||r.Form!=authFormDelta{continue};c,e:=source.authClosureOrder(h,nil);must(e);if len(c)>len(chain){target=bodies[i];chain=c}}
 if len(chain)<2{t.Fatalf("actual native delta chain not achieved: %+v",report)}
 for i,h:=range hashes{if h==chain[len(chain)-2].SHA{base=bodies[i]}}
 if base==nil{t.Fatal("exact real predecessor")}
 _,e=source.PutObject("history","named-base",base,"application/octet-stream",nil);must(e)
 _,e=source.PutObject("history","named-target",target,"application/octet-stream",nil);must(e)
 sc:=Credentials{AccessKeyID:"LOCAL2349SOURCE",SecretAccessKey:"OwnedSourceFixture"};sm:=meterRepl2349(source,sc);defer sm.srv.Close()
 cfg:=func(key string)syncClientConfig{return syncClientConfig{Endpoint:sm.srv.URL,Creds:sc,Region:"us-east-1",Bucket:"history",Key:key,HTTPClient:sm.srv.Client(),Out:io.Discard,Workers:2}}
 for _,key:=range []string{"named-base","named-target"}{desc,e:=requestSyncDescriptor(cfg(key),true,true,"");must(e);if !desc.Authoritative{t.Fatal("actual authoritative alias",key)}}
 // Explicit full signed closure is a distinct baseline and seed, not the
 // budgeted replication decision (which may correctly choose ordinary chunks).
 fullSigned:=func(src,dst syncClientConfig)int64{
  desc,e:=requestSyncDescriptor(src,true,true,"");must(e)
  caps,e:=discoverZeroS3(dst);must(e);if caps.AuthorityImport==nil||!desc.Authoritative{t.Fatal("actual full authority capability")}
  exp:=authExportRequest{Bucket:src.Bucket,Key:src.Key,VersionID:desc.VersionID,Peer:*caps.AuthorityImport}
  ctl,e:=json.Marshal(exp);must(e);response,closure,e:=src.signAndDo(t.Context(),http.MethodPost,zeros3AuthExportPath,ctl,map[string]string{"Content-Type":"application/json"});must(e)
  if response.StatusCode!=200{t.Fatal("explicit signed full export",response.StatusCode)}
  commit:=authImportRequest{Version:authXferVersion,SHA256:desc.ObjectSHA256,syncCommitRequest:syncCommitRequest{Protocol:zeros3SyncProtocolVersion,CDC:zeros3SyncCDCFormat,Hash:zeros3SyncHashAlgorithm,Bucket:dst.Bucket,Key:dst.Key,ContentType:desc.ContentType,Metadata:desc.Metadata,Chunks:desc.Chunks,ExpectAbsent:true}}
  header,e:=json.Marshal(commit);must(e);wire:=binary.BigEndian.AppendUint32(nil,uint32(len(header)));wire=append(wire,header...);wire=append(wire,closure...)
  response,_,e=dst.signAndDo(t.Context(),http.MethodPost,zeros3AuthImportPath,wire,map[string]string{"Content-Type":"application/octet-stream"});must(e);if response.StatusCode!=200{t.Fatal("explicit signed full import",response.StatusCode)}
  return int64(len(wire))
 }
 var results map[string]syncStats=map[string]syncStats{}
 for _,lane:=range []string{"full-explicit","cold","thin","missing-named-base","ordinary"}{
  dest,e:=OpenStore(t.TempDir());must(e);must(dest.CreateBucket("replica"))
  dc:=Credentials{AccessKeyID:"LOCAL2349DEST",SecretAccessKey:"OwnedDestinationFixture"};dm:=meterRepl2349(dest,dc)
  dst:=func(key string)syncClientConfig{return syncClientConfig{Endpoint:dm.srv.URL,Creds:dc,Region:"us-east-1",Bucket:"replica",Key:key,HTTPClient:dm.srv.Client(),Out:io.Discard,Workers:2}}
  baseName:=""
  if lane=="thin"{wire:=fullSigned(cfg("named-base"),dst("base"));d,e:=requestSyncDescriptor(dst("base"),true,true,"");must(e);if !d.Authoritative{t.Fatal("actual base authority")};t.Logf("seed_full_signed_wire=%d",wire);baseName="base"}
  if lane=="missing-named-base"{baseName="not-present"}
  oldSrc,oldDst,oldImp,oldWire:=sm.requests.Load(),dm.requests.Load(),dm.imports.Load(),dm.upload.Load()
  start:=time.Now();var got syncStats
  if lane=="full-explicit"{got.AuthorityBytes=fullSigned(cfg("named-target"),dst("body"));got.UploadedBytes=got.AuthorityBytes}else{got,e=replicateObject(replicateConfig{Source:cfg("named-target"),Dest:dst("body"),PreferAuthority:lane!="ordinary",AuthorityBaseKey:baseName,Out:io.Discard});must(e)}
  wall:=time.Since(start);results[lane]=got
  _,p,e:=dest.GetObject("replica","body");must(e);if !bytes.Equal(p,target){t.Fatal("exact published native target",lane)}
  if lane=="thin"{_,p,e=dest.GetObject("replica","base");must(e);if !bytes.Equal(p,base){t.Fatal("exact retained named base")}}
  if lane=="ordinary"&&got.AuthorityBytes!=0{t.Fatal("ordinary control used authority")}
  if lane=="thin"&&got.AuthorityBytes<=0{t.Fatal("actual warm negotiated thin path not selected",lane)}
  if (lane=="cold"||lane=="missing-named-base")&&got.AuthorityBytes!=0{t.Fatal("unexpected cold authority selection",lane)}
  v,e:=dest.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
  t.Logf("lane=%s depth=%d logical=%d native_uploaded=%d authority=%d probe=%d src_requests=%d dst_requests=%d dst_imports=%d actual_import_body=%d wall=%s",lane,chain[len(chain)-1].Depth,len(target),got.UploadedBytes,got.AuthorityBytes,got.AuthorityProbeBytes,sm.requests.Load()-oldSrc,dm.requests.Load()-oldDst,dm.imports.Load()-oldImp,dm.upload.Load()-oldWire,wall)
  dm.srv.Close();must(dest.Close())
 }
 if results["thin"].AuthorityBytes>=results["full-explicit"].AuthorityBytes{t.Fatal("actual named base path provided no thin benefit",results)}
 v,e:=source.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
