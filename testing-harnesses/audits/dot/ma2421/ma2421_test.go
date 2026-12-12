package main

import (
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)

func TestMA2421ScopedMultipartTotals(t *testing.T){
 srv,signer:=newTestServerAndSigner(t)
 ts:=httptest.NewServer(srv);defer ts.Close()
 client:=ts.Client()
 for _,b:=range []string{"b","other"}{mustOK(t,doCreateBucket(t,client,ts.URL,signer,b))}
 put:=func(bucket,key,id string,n,z int){
  _,code,_:=doUploadPart(t,client,ts.URL,signer,bucket,key,id,n,bytes.Repeat([]byte{byte(n)},z))
  if code!=http.StatusOK{t.Fatal("unexpected signed part status",code)}
 }
 id:=doCreateMultipartUpload(t,client,ts.URL,signer,"b","dir/a")
 _=doCreateMultipartUpload(t,client,ts.URL,signer,"b","dir/empty")
 second:=doCreateMultipartUpload(t,client,ts.URL,signer,"other","dir/a")
 put("b","dir/a",id,1,199);put("b","dir/a",id,10,67);put("b","dir/a",id,1,211);put("other","dir/a",second,99,61)
 check:=func(scope statsScope,n,z int64){
  got,err:=srv.store.computeStats(scope);mustOK(t,err)
  if got.ActiveMultipartUploadCount!=n||got.ActiveMultipartLogicalBytes!=z {
   t.Fatalf("scope %+v: (%d,%d) want (%d,%d)",scope,got.ActiveMultipartUploadCount,got.ActiveMultipartLogicalBytes,n,z)
  }
 }
 check(statsScope{},3,339);check(statsScope{bucket:"b",prefix:"dir/"},2,278)
 check(statsScope{bucket:"b",key:"dir/a",prefix:"contradict"},1,278);check(statsScope{bucket:"b",key:"dir/empty"},1,0)
 check(statsScope{bucket:"other",prefix:"dir/"},1,61);check(statsScope{bucket:"other",key:"absent"},0,0)
 mustOK(t,srv.store.AbortMultipartUpload("b","dir/a",id))
 check(statsScope{},2,61);check(statsScope{bucket:"b",prefix:"dir/"},1,0)
 // An engine-level wider fixture independently tests detached cloned maps.
 s:=ma2421Store(7,129)
 scopes:=[]statsScope{{},{bucket:"bucket01"},{bucket:"bucket01",key:"prefix1/key-00000001",prefix:"wrong"},{bucket:"nomatch"}}
 for _,scope:=range scopes{
  n,z,held:=ma2421Compare(s,scope,"stock")
  cn,cz,_:=ma2421Compare(s,scope,"hybrid")
  if n!=cn||z!=cz||held<=0{t.Fatal("hybrid counters differ",scope,n,z,cn,cz)}
 }
}

func ma2421Store(n, parts int) *Store {
 s:=&Store{uploads:make(map[string]*multipartUpload,n)}
 for i:=range n{
  id:=fmt.Sprintf("%08d",i)
  u:=&multipartUpload{uploadID:id,bucket:fmt.Sprintf("bucket%02d",i%8),key:fmt.Sprintf("prefix%d/key-%08d",i%19,i),parts:make(map[int]*multipartPart,parts)}
  for j:=1;j<=parts;j++ {u.parts[j]=&multipartPart{partNumber:j,size:int64(13+i+j)}}
  s.uploads[id]=u
 }
 return s
}

func ma2421Compare(s *Store,scope statsScope,mode string)(n,z int64,held time.Duration){
 s.mu.Lock()
 a:=time.Now()
 switch mode{
 case "hybrid":
  var later []map[int]*multipartPart
  n,z,later=s.statsMultipartTotalsLocked(scope)
  held=time.Since(a)
  s.mu.Unlock()
  for _,ps:=range later {for _,p:=range ps{z+=p.size}}
 case "direct":
  for _,u:=range s.uploads{
   if !scope.matches(u.bucket,u.key){continue};n++
   for _,p:=range u.parts{z+=p.size}
  }
  held=time.Since(a);s.mu.Unlock()
 case "stock":
  ups:=s.snapshotUploadsLocked()
  held=time.Since(a)
  s.mu.Unlock()
  for _,u:=range ups {
   if !scope.matches(u.bucket,u.key){continue};n++
   for _,p:=range u.parts{z+=p.size}
  }
 default: panic("mode")
 }
 return
}

var ma2421Stats int64

func BenchmarkMA2421(b *testing.B){
 for _,row:=range []struct{name string;n,p int}{{"tiny",8,2},{"empty",65536,0},{"narrow",16384,2},{"wide",128,1024},{"medium",256,64}}{
  s:=ma2421Store(row.n,row.p)
  for _,l:=range []struct{name string;q statsScope}{{"all",statsScope{}},{"exact",statsScope{bucket:"bucket01",key:"prefix1/key-00000001"}}}{
   refN,refZ,_:=ma2421Compare(s,l.q,"stock")
   for _,m:=range []string{"stock","direct","hybrid"}{
    b.Run(row.name+"/"+l.name+"/"+m,func(b *testing.B){
     b.ReportAllocs();var held time.Duration;var k int
     for b.Loop(){
      n,z,h:=ma2421Compare(s,l.q,m);held+=h;k++;ma2421Stats=n+z
      if n!=refN||z!=refZ{b.Fatal("counters differ",n,z)}
     }
     b.ReportMetric(float64(held.Nanoseconds())/float64(k),"lock-ns/op")
    })
   }
  }
 }
}
