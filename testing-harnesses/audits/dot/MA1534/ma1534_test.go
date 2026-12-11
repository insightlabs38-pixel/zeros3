package main

import(
 "crypto/sha256"
 "fmt"
 "io"
 "reflect"
 "testing"
 "time"
)
func TestMA1534BorrowedRootEquivalence(t *testing.T){
 g1CDCSpecific(t,"layout")
 root,bodies:=df22Store(t,16,1_200_000)
 s,e:=OpenStore(root);mustOK(t,e)
 defer s.Close()
 entries,e:=s.captureSnapshotEntries("b","");mustOK(t,e)
 mustOK(t,s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),
  CreatedAt:time.Now().UTC(),SourceBucket:"b",Entries:entries}))
 id,e:=s.CreateMultipartUpload("b","ongoing-audit","application/octet-stream",nil);mustOK(t,e)
 _,e=s.UploadPart("b","ongoing-audit",id,1,b4Body(1534,6<<20));mustOK(t,e)
 summarize:=func(w io.Writer, scope rootScope,bucket,key string, refs []chunkRef){
  fmt.Fprintf(w,"%d:%q/%q/%d\n",scope,bucket,key,len(refs))
  for _,r:=range refs{fmt.Fprintf(w,"%s/%d\n",r.SHA256,r.Length)}
 }
 h0,h1:=sha256.New(),sha256.New()
 c0,c1:=[numScopes]int{},[numScopes]int{}
 old,e:=s.computeReachabilityObserved(false,func(scope rootScope,bucket,key string,refs []chunkRef){
  c0[scope]++;summarize(h0,scope,bucket,key,refs)
 });mustOK(t,e)
 fast,e:=s.reachabilityScanOpts(reachOpts{borrowed:func(scope rootScope,bucket,key string,m *reachManifest,refs []chunkRef){
  c1[scope]++
  if m!=nil{refs=m.chunkRefs()}
  summarize(h1,scope,bucket,key,refs)
 }});mustOK(t,e)
 if !old.OK()||!fast.OK()||c0!=c1||string(h0.Sum(nil))!=string(h1.Sum(nil))||
    !reflect.DeepEqual(s.packUsages(old.live()),s.packUsagesLive(fast.liveSet())) {
  t.Fatalf("different scan: scopes %v vs %v",c0,c1)
 }
 for i,v:=range c0{if v==0{t.Fatalf("scope %d not exercised",i)}}
 df22ReadAll(t,s,bodies)
 t.Logf("MA1534 exact scopes=%v digest=%x",c0,h0.Sum(nil))
}
