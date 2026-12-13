package main

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "net/http"
 "net/http/httptest"
 "net/url"
 "reflect"
 "runtime"
 "testing"
 "time"
)

func TestMA2593DescriptorProjection(t *testing.T){
 lab:=newAuthLab(t)
 co:=newMA2591Cohort(t,genRandomBytes(259301,1_000_000),41000)
 cred:=Credentials{AccessKeyID:"ma2593",SecretAccessKey:"ma2593-secret"}
 cfg:=func(l *authLab,key string)syncClientConfig{
  ts:=httptest.NewServer(NewServer(l.s,cred,defaultRegion))
  t.Cleanup(ts.Close)
  return syncClientConfig{Endpoint:ts.URL,HTTPClient:ts.Client(),Bucket:"b",Key:key,Creds:cred,Region:defaultRegion}
 }
 lcfg:=cfg(co.src,"k3")
 full,err:=requestSyncDescriptor(lcfg,true,true,"");mustOK(t,err)
 small,err:=requestSyncIdentityDescriptor(lcfg,true,true);mustOK(t,err)
 if !full.Authoritative||len(full.Chunks)==0||len(small.Chunks)!=0||len(full.AuthorityBases)==0{t.Fatalf("invalid authority/chunk fixture: %t %d %d %d",full.Authoritative,len(full.Chunks),len(small.Chunks),len(full.AuthorityBases))}
 full.Chunks=nil
 if !reflect.DeepEqual(full,small){t.Fatal("authority hints or descriptor properties changed")}
 d:=cfg(lab,"missing")
 if _,err:=requestSyncIdentityDescriptor(d,true,true);!errors.Is(err,errSyncDescriptorMissing){t.Fatal("missing handling changed",err)}
 // A peer that does not recognize the optional projection may still reply
 // with chunks; accept the full descriptor after all normal checks.
 oldFull,err:=requestSyncDescriptor(lcfg,true,true,"");mustOK(t,err)
 old:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.URL.Query().Get("identity-only")!="1"{http.Error(w,"missing test projection",400);return}
  must:=json.NewEncoder(w).Encode(oldFull);if must!=nil{t.Error(must)}
 }));defer old.Close()
 lcfg.Endpoint,lcfg.HTTPClient=old.URL,old.Client()
 legacy,err:=requestSyncIdentityDescriptor(lcfg,true,true);mustOK(t,err)
 if !reflect.DeepEqual(legacy,oldFull){t.Fatal("full legacy fallback changed")}
}
func TestMA2593DescriptorWire(t *testing.T){
 peer:=newDF86Peer(t,"b")
 cfg:=peer.cfg();cfg.Bucket,cfg.Key="b","archive"
 block:=genRandomBytes(259302,1<<20)
 // Repeated native CDC chunks keep disk use small without losing descriptor
 // rows. Measure both a 1 MiB control and a real 65 MiB logical object.
 for _,n:=range []int{1,65}{
  buf:=bytes.Repeat(block,n)
  _,err:=peer.srv.store.PutObject("b",cfg.Key,buf,"application/octet-stream",nil);mustOK(t,err)
  type sample struct{wire int; desc syncObjectDescriptor}
  run:=func(project bool)sample{
   q:=url.Values{"bucket":{"b"},"key":{cfg.Key}}
   if project{q.Set("identity-only","1")}
   resp,data,e:=cfg.signAndDo(context.Background(),http.MethodGet,zeros3SyncObjectPath+"?"+q.Encode(),nil,nil);mustOK(t,e)
   if resp.StatusCode!=200{t.Fatalf("descriptor status %d",resp.StatusCode)}
   var d syncObjectDescriptor;mustOK(t,json.Unmarshal(data,&d))
   return sample{len(data),d}
  }
  want:=run(false)
  if want.desc.Size!=int64(n)<<20||len(want.desc.Chunks)==0{t.Fatal("wrong fixture descriptor",want.desc.Size,len(want.desc.Chunks))}
  for rep:=range 5{for k:=range 3{
   arm:=(rep+k)%3
   var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now()
   got:=run(arm==2)
   elapsed:=time.Since(start);runtime.ReadMemStats(&b)
   expect:=want.desc
   if arm==2{expect.Chunks=nil}
   if !reflect.DeepEqual(expect,got.desc){t.Fatal("identity equivalence changed",arm)}
   t.Logf("MA2593 size_mib=%d refs=%d rep=%d arm=%d wire=%d alloc=%d elapsed_ns=%d",n,len(want.desc.Chunks),rep,arm,got.wire,b.TotalAlloc-a.TotalAlloc,elapsed.Nanoseconds())
  }}
  exists,etag,id,e:=describeSyncDestination(cfg);mustOK(t,e);eq,known:=id.match(descriptorIdentity(want.desc))
  if !exists||etag!=want.desc.ETag||!known||!eq{t.Fatal("destination precondition identity changed")}
 }
}
