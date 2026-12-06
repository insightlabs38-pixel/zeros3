package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "math/rand"
 "net/http/httptest"
 "runtime"
 "testing"
 "time"
)

func TestMA162ListPanel(t *testing.T) {
 patterns:=[]struct{ name, query string }{
  {"large","list-type=2&prefix=small%2F&max-keys=1000"},
  {"tiny","list-type=2&prefix=small%2F&max-keys=3"},
  {"groups","list-type=2&prefix=small%2F&delimiter=%3A%3A&max-keys=80&encoding-type=url"},
  {"chunked","list-type=2&prefix=large%2F&max-keys=1000"},
  {"empty","list-type=2&prefix=absent&max-keys=1000"},
 }
 for _,layout:=range []string{"binary-open","binary-sealed","legacy-json"} {
  t.Run(layout,func(t *testing.T){
   if layout=="legacy-json"{t.Setenv("ZEROS3_MANIFEST_BINARY","off")}else{t.Setenv("ZEROS3_MANIFEST_BINARY","auto")}
   s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
   const bucket="manifest-list"
   if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
   put:=func(key string,b []byte)*objectEntry{
    q,err:=s.PutObject(bucket,key,b,"text/plain",nil);if err!=nil{t.Fatal(err)};return q
   }
   for i:=0;i<1200;i++ {
    name:=fmt.Sprintf("small/group-%02d::path/file-%04d & index%%",i%30,i)
    put(name,[]byte(fmt.Sprintf("payload for object %d",i)))
   }
   random:=make([]byte,12<<20);_,_=rand.New(rand.NewSource(8933)).Read(random)
   seed:=put("large/template",random)
   for i:=0;i<92;i++{
    _,_,err:=s.CopyObject(CopyObjectRequest{SrcBucket:bucket,SrcKey:"large/template",DstBucket:bucket,DstKey:fmt.Sprintf("large/copy-%04d",i),Directive:metadataDirectiveCopy})
    if err!=nil{t.Fatal(err)}
   }
   if layout=="binary-sealed"{s.sealSegments()}
   data,e:=s.loadManifestBytes(seed.manifestUUID,seed.manifestSHA256);if e!=nil{t.Fatal(e)}
   var m manifestV1;if e=unmarshalManifest(data,&m);e!=nil{t.Fatal(e)}
   _,packed:=s.packLookup(seed.manifestSHA256)
   binary:=bytes.HasPrefix(data,[]byte(manifestBinMagic))
   if binary!=(layout!="legacy-json")||len(m.Chunks)<24{t.Fatalf("unexpected fixture format or only %d chunks",len(m.Chunks))}
   fmt.Printf("MA162FIXTURE %s %t %t %d %d\n",layout,binary,packed,len(m.Chunks),len(data))
   srv:=NewServer(s,Credentials{AccessKeyID:"unused",SecretAccessKey:"unused"},"us-east-1")
   arms:=[]uint32{0,1,2,4,8,15}
   for _,c:=range patterns {
    mode162.Store(0)
    control:=httptest.NewRecorder();srv.handleListObjectsV2(control,bucket,c.query)
    expected:=sha256.Sum256(control.Body.Bytes())
    if control.Code!=200{t.Fatalf("control %s: %s",c.name,control.Body.String())}
    for rep:=range 9{
     for offset:=range arms{
      arm:=arms[(rep+offset)%len(arms)]
      mode162.Store(arm)
      w:=httptest.NewRecorder()
      var a,b runtime.MemStats
      runtime.GC(); runtime.ReadMemStats(&a)
      now:=time.Now();srv.handleListObjectsV2(w,bucket,c.query)
      elapsed:=time.Since(now)
      runtime.ReadMemStats(&b)
      if w.Code!=control.Code||sha256.Sum256(w.Body.Bytes())!=expected{t.Fatalf("%s %d response diverged",c.name,arm)}
      fmt.Printf("MA162LIST %s %s %d %d %d %d %d %d\n",layout,c.name,rep,arm,elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,w.Body.Len())
     }
    }
   }
   mode162.Store(0)
  })
 }
}
