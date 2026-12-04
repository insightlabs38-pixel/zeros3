package main

import (
 "bytes"
 "crypto/sha256"
 "io"
 "net/http"
 "runtime"
 "time"
 "fmt"
 "net/http/httptest"
 "reflect"
 "testing"
)

func BenchmarkMA24NativePlan(b *testing.B) {
 for _,n:=range []int{8,64,256} {
  // Include unrelated destination state and explicit different prefixes.
  b.Run(fmt.Sprint(n),func(b *testing.B) {
   lsrc,ldst:=newAuthLab(b),newAuthLab(b)
   cred:=Credentials{AccessKeyID:"ma24-fixture",SecretAccessKey:"ma24-local"}
   src,dst:=NewServer(lsrc.s,cred,defaultRegion),NewServer(ldst.s,cred,defaultRegion)
   a,z:=httptest.NewServer(src),httptest.NewServer(dst)
   defer a.Close();defer z.Close()
   for i:=0;i<n;i++ {
    k:=fmt.Sprintf("scope/data-%08d",i)
    body:=genRandomBytes(int64(i%4)+770,48<<10)
    lsrc.put(k,body)
   }
   cfg:=namespaceReplicateConfig{
    Source:syncClientConfig{Endpoint:a.URL,Bucket:"b",Creds:cred,Region:defaultRegion,HTTPClient:a.Client()},
    Dest:syncClientConfig{Endpoint:z.URL,Bucket:"b",Creds:cred,Region:defaultRegion,HTTPClient:z.Client()},
    SourcePrefix:"scope", DestPrefix:"copy",
   }
   expected,err:=planReplicationNamespace(cfg)
   if err!=nil||!expected.OK()||expected.Discovered!=n||expected.WouldTransferBytes!=4*(48<<10){b.Fatalf("invalid fixture: %+v, %v",expected,err)}
   b.ReportAllocs()
   for b.Loop() {
    got,err:=planReplicationNamespace(cfg)
    if err!=nil||!reflect.DeepEqual(got,expected){b.Fatalf("accounting %v %+v != %+v",err,got,expected)}
   }
  })
 }
}

func BenchmarkMA24NativeChangedKeys(b *testing.B) {
 for _,n:=range []int{64,1024} {
  b.Run(fmt.Sprint(n),func(b *testing.B) {
   l:=newAuthLab(b)
   from:=l.s.projectionCursor()
   for i:=0;i<n;i++ {
    key:=fmt.Sprintf("scope/key-%06d",i)
    if i%3==0 {key=fmt.Sprintf("other/key-%06d",i)}
    l.put(key,[]byte{byte(i),byte(i>>8)})
   }
   to:=l.s.projectionCursor()
   scope:=projectionScope{bucket:"b",prefix:"scope",boundary:sha256.Sum256([]byte("dot-ma24-native"))}
   b.ReportAllocs()
   for b.Loop() {
    keys,err:=projectionChangedKeys(l.s.journal.f,scope,from,to)
    if err!=nil||len(keys)!=n-(n+2)/3 {b.Fatalf("changed keys %d: %v",len(keys),err)}
   }
  })
 }
}

func BenchmarkMA24HealthyAnnotation(b *testing.B) {
 l:=newAuthLab(b)
 // Mark one healthy digest for annotation-only bookkeeping; no repair or fault is invoked.
 body:=genRandomBytes(11024,6<<20)
 l.put("measured/anchor.bin",body)
 m:=l.man("measured/anchor.bin")
 want:=m.Chunks[0].SHA256
 for i:=0;i<8;i++ {
  l.put(fmt.Sprintf("measured/unrelated-%03d",i),genRandomBytes(int64(881+i),6<<20))
 }
 b.ReportAllocs()
 for b.Loop() {
  result:=[]RepairFinding{{SHA256:want}}
  l.s.annotateAffectedObjects(result)
  if !reflect.DeepEqual(result[0].AffectedObjects,[]string{"b/measured/anchor.bin"}) {b.Fatal(result)}
 }
}

func TestMA24AuthorityCounters(t *testing.T) {
 src:=authMigratedLab(t)
 src.reclaim()
 want:=src.want["k3"]
 sha:=sha256.Sum256(want)
 target:=mustLoad(t,src.s,sha)
 if len(target.Bases)==0 {t.Fatal("no fixture basis")}
 base:=target.Bases[0].SHA
 var scratch bytes.Buffer
 if err:=src.s.ExportAuthorityClosure(base,&scratch);err!=nil{t.Fatal(err)}
 var basis []byte
 for _,data:=range src.want{
  if sha256.Sum256(data)==base{basis=data;break}
 }
 if basis==nil{t.Fatal("fixture missing source basis")}
 creds:=Credentials{AccessKeyID:"ma24-local",SecretAccessKey:"ma24-fixture"}
 source:=httptest.NewServer(NewServer(src.s,creds,defaultRegion)); defer source.Close()
 for r:=0;r<3;r++{
  dst:=newAuthLab(t)
  if err:=dst.s.ImportAuthorityClosure(bytes.NewReader(scratch.Bytes()));err!=nil{t.Fatal(err)}
  dst.put("k",basis)
  dest:=httptest.NewServer(NewServer(dst.s,creds,defaultRegion))
  cfg:=replicateConfig{
     Source:syncClientConfig{Endpoint:source.URL,Bucket:"b",Key:"k3",Creds:creds,Region:defaultRegion,HTTPClient:source.Client()},
     Dest:syncClientConfig{Endpoint:dest.URL,Bucket:"b",Key:"k",Creds:creds,Region:defaultRegion,HTTPClient:dest.Client()},
     PreferAuthority:true,
  }
  plan,err:=planReplication(cfg)
  if err!=nil{t.Fatal(err)}
  var prev,next runtime.MemStats
  runtime.GC()
  runtime.ReadMemStats(&prev)
  at:=time.Now()
  stats,used,err:=tryReplicateAuthority(plan)
  elapsed:=time.Since(at)
  runtime.ReadMemStats(&next)
  if err!=nil||!used||stats.AuthorityBytes<=0||stats.AuthorityBytes>=plan.wouldTransferBytes{t.Fatalf("authority %v %+v %v",used,stats,err)}
  signer:=testSigner{accessKey:creds.AccessKeyID,secretKey:creds.SecretAccessKey,region:defaultRegion}
  res:=doSignedRequest(t,dest.Client(),dest.URL,signer,http.MethodGet,"/b/k",nil,nil)
  got,readErr:=io.ReadAll(res.Body);res.Body.Close()
  dest.Close()
  if readErr!=nil||res.StatusCode!=http.StatusOK||!bytes.Equal(got,want){t.Fatalf("signed get %d %v",res.StatusCode,readErr)}
  t.Logf("AUTH,%d,%d,%d,%d,%d,%d",r,stats.AuthorityBytes,plan.wouldTransferBytes,elapsed.Nanoseconds(),next.TotalAlloc-prev.TotalAlloc,next.Mallocs-prev.Mallocs)
 }
}
