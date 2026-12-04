package main

import (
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
   scope:=projectionScope{bucket:"b",prefix:"scope",boundary:ma24edge}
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
