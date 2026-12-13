package main

import (
 "bytes"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "reflect"
 "strings"
 "sync/atomic"
 "testing"
)

func TestMA2651SharedSourceRostersFitRealCap(t *testing.T){
 const n=200
 p:=newDF86ReplPeers(t,n)
 seed:=bytes.Repeat(genRandomBytes(260000,1<<20),65)
 _,e:=p.src.store.PutObject("source","seed",seed,"application/octet-stream",nil);mustOK(t,e)
 objects:=make([]xmlContent,0,n)
 for i:=range n{
  key:=fmt.Sprintf("objects/%03d",i)
  _,_,e=p.src.store.CopyObject(CopyObjectRequest{SrcBucket:"source",SrcKey:"seed",DstBucket:"source",DstKey:key});mustOK(t,e)
  objects=append(objects,xmlContent{Key:key,Size:int64(len(seed))})
 }
 si,e:=discoverZeroS3Sync(p.cfg.Source);mustOK(t,e)
 di,e:=discoverZeroS3Sync(p.cfg.Dest);mustOK(t,e)
 if !si.NativeSourceRosters{t.Fatal("source did not negotiate shared-roster support")}
 fullKey:=nativeBatchObject{Bucket:"source",Key:objects[0].Key}
 single,e:=nativeBatchItems(p.cfg.Source,nativeBatchDescribe,[]nativeBatchObject{fullKey});mustOK(t,e)
 baseline,e:=nativeObjectDescription(single[0],fullKey);mustOK(t,e)
 var srcBytes,tableCount,over atomic.Int64
 sourceHost:=strings.TrimPrefix(p.cfg.Source.Endpoint,"http://")
 p.mu.Lock()
 p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
  if r.Host!=sourceHost||r.URL.Path!=nativeBatchDescribe{return false}
  out:=httptest.NewRecorder();p.src.ServeHTTP(out,r)
  if out.Code==http.StatusRequestEntityTooLarge{over.Add(1)}
  if out.Code==http.StatusOK{
   srcBytes.Store(int64(out.Body.Len()))
   var packet nativeBatchEnvelope[nativeBatchItem]
   if e:=json.Unmarshal(out.Body.Bytes(),&packet);e!=nil{t.Error(e)}
   tableCount.Store(int64(len(packet.Rosters)))
  }
  for k,v:=range out.Header(){w.Header()[k]=v}
  w.WriteHeader(out.Code);_,_=w.Write(out.Body.Bytes());return true
 }
 p.mu.Unlock()
 legacy:=si;legacy.NativeSourceRosters=false
 if err:=planNativeReplWindow(p.cfg,legacy,di,&nativeReplWindow{objects:objects});!errors.Is(err,errNativeBatchSize){t.Fatal("ordinary full source did not exceed real cap",err)}
 modern:=&nativeReplWindow{objects:objects}
   err:=planNativeReplWindow(p.cfg,si,di,modern)
   firstWire:=srcBytes.Load()
   if err!=errNativeBatchSize||over.Load()!=1||tableCount.Load()!=1||len(modern.commits)!=n||len(modern.failures)!=0||p.count("destination "+nativeBatchCommit)!=0{
    t.Fatalf("expected source success then ordinary commit limit: err=%v over=%d roster=%d complete=%d",err,over.Load(),tableCount.Load(),len(modern.commits))
   }
   retry:=nativeDescribeRetryWidth(err,n)
   under:=&nativeReplWindow{objects:objects[:retry]}
   mustOK(t,planNativeReplWindow(p.cfg,si,di,under))
   if len(under.commits)!=retry||len(under.failures)!=0||p.count("destination "+nativeBatchCommit)!=0{t.Fatal("normal retry did not fit")}
   for _,req:=range modern.commits{
  if !reflect.DeepEqual(req.Chunks,baseline.Chunks)||req.ObjectSHA256!=baseline.ObjectSHA256||req.ContentType!=baseline.ContentType{
   t.Fatal("planned roster changed",req.Key)
  }
 }
 t.Logf("MA2651 cap_control=413 shared_wire=%d rosters=%d prepared=%d ordered_chunks=%d commit_split=%d",firstWire,tableCount.Load(),len(modern.commits),len(baseline.Chunks),retry)
}

func TestMA2651SmallAliasedSourceReplicationExact(t *testing.T){
 p:=newDF86ReplPeers(t,4)
 data,e:=os.ReadFile(os.Getenv("MA2652_ARCHIVE"));mustOK(t,e)
 for _,k:=range []string{"000","001"}{
  _,e:=p.src.store.PutObject("source","objects/"+k,data,"application/octet-stream",map[string]string{"own":k});mustOK(t,e)
 }
 got,e:=replicateNamespace(p.cfg);mustOK(t,e)
 if !got.OK()||got.Replicated!=2||p.count("destination "+nativeBatchCommit)!=1{t.Fatalf("did not settle native aliases: %+v",got)}
 for _,k:=range []string{"000","001"}{
  _,bytesOut,e:=p.dst.store.GetObject("destination","replica/"+k);mustOK(t,e)
  _,man,e:=p.dst.store.HeadObject("destination","replica/"+k);mustOK(t,e)
  if !bytes.Equal(bytesOut,data)||len(man.Metadata)!=1||man.Metadata[0].Value!=k{t.Fatal("metadata or bytes were conflated",k)}
 }
}

func TestMA2651BadSharedReferenceRefused(t *testing.T){
 state:=syncObjectDescriptor{Protocol:zeros3SyncProtocolVersion,CDC:zeros3SyncCDCFormat,Hash:zeros3SyncHashAlgorithm,Bucket:"s",Key:"k",Size:1,NativeRoster:2}
 raw,e:=json.Marshal(state);mustOK(t,e)
 item:=nativeBatchItem{Status:http.StatusOK,Body:raw}
 req:=nativeBatchObject{Bucket:"s",Key:"k",WantRoster:true}
 if _,e=nativeObjectDescriptionWithRosters(item,req,[][]syncChunkDescriptor{{{SHA256:strings.Repeat("a",64),Length:1}}});e==nil{t.Fatal("accepted unknown roster id")}
 if _,e=nativeObjectDescription(item,req);e==nil{t.Fatal("accepted roster in a full-only reader")}
}


func TestMA2651TinySourcesKeepOrdinaryDescribe(t *testing.T){
 p:=newDF86ReplPeers(t,4)
 bodies:=df86ReplObjects(t,p.src,4)
 address:=strings.TrimPrefix(p.cfg.Source.Endpoint,"http://")
 var seen atomic.Int32
 p.mu.Lock()
 p.intercept=func(_ http.ResponseWriter,r *http.Request)bool{
  if r.URL.Path==nativeBatchDescribe&&r.Host==address{
   seen.Add(1)
   b,e:=io.ReadAll(r.Body);if e!=nil{t.Error(e);return false}
   items,e:=decodeNativeBatch[nativeBatchObject](b,maxNativeBatchObjects)
   if e!=nil{t.Error(e);return false}
   for _,obj:=range items{if obj.WantRoster{t.Error("tiny source wanted a shared roster")}}
   r.Body=io.NopCloser(bytes.NewReader(b))
  }
  return false
 }
 p.mu.Unlock()
 result,e:=replicateNamespace(p.cfg);mustOK(t,e)
 if seen.Load()!=1||!result.OK()||result.Replicated!=4{t.Fatalf("wrong tiny control %+v",result)}
 df86CheckReplica(t,p.dst,bodies)
}
