package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "net/http"
 "net/http/httptest"
 "reflect"
 "strings"
 "sync"
 "testing"
 "time"
)

func TestMA1693ReachabilityVerdictsOwnVerifiedBytes(t *testing.T) {
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 for _,deflate:=range []bool{false,true}{
  t.Run(fmt.Sprint(deflate),func(t *testing.T){
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   mustOK(t,s.CreateBucket("b"))
   const n=263
   key:=func(i int)string{return fmt.Sprintf("k-%05d",i)}
   payload:=func(i int)[]byte{return []byte(fmt.Sprintf("source bytes unique to verified reachability item %d",i))}
   for i:=range n{
    _,e=s.PutObject("b",key(i),payload(i),"application/octet-stream",map[string]string{"annotation":strings.Repeat("verdict-",133)});mustOK(t,e)
    if i%73==72{s.sealSegments()}
   }
   s.sealSegments()
   if deflate{
    rr,e:=s.computeReachability(false);mustOK(t,e)
    r,e:=s.repack(rr,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,Compress:true,Recompress:true});mustOK(t,e)
    if !r.LiveSetOK||r.PacksRewritten==0{t.Fatal("no stock recompression")}
   }
   mustOK(t,s.nsConsolidate(true))
   expected:=make(map[string]*reachManifest,n)
   compressed:=0
   for i:=range n{
    e,err:=s.lookupObject("b",key(i));mustOK(t,err)
    if loc,ok:=s.packLookup(e.manifestSHA256);ok&&loc.codec!=packCodecRaw{compressed++}
    // Independent ordinary verified read with no borrowed buffers.
    m:=s.analyzeManifest(e.manifestUUID,e.manifestSHA256,nil)
    want:=sha256.Sum256(payload(i))
    if !m.ok||m.objSHA!=hex.EncodeToString(want[:])||len(m.sums)!=32||!bytes.Equal(m.sums,want[:]){
     t.Fatal("reference verdict violates expected object bytes",i)
    }
    expected[e.manifestUUID]=m
   }
   if deflate&&compressed<n/2{t.Fatal("insufficient compressed manifests",compressed)}
   var wg sync.WaitGroup
   var proofs [4]bool
   for i:=range proofs{
    wg.Go(func(){
     got,e:=s.reachabilityScanOpts(reachOpts{keepManifests:true})
     proofs[i]=e==nil && got.OK() && reflect.DeepEqual(expected,got.manifests)
    })
   }
   wg.Wait()
   for i,b:=range proofs{if !b{t.Fatal("parallel retained verdict aliases worker scratch",i)}}
   h,signer:=newTestServerAndSignerFor(t,s)
   for _,i:=range []int{1,n/3,n-1}{
    uri:="/b/"+key(i)
    q:=httptest.NewRequest(http.MethodGet,uri,nil)
    signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
    w:=httptest.NewRecorder();h.ServeHTTP(w,q)
    if w.Code!=200||!bytes.Equal(w.Body.Bytes(),payload(i)){t.Fatal("native signed survivor differs",i,w.Code)}
   }
   t.Logf("MA1693 exact: packed=%d compressed=%d concurrent_scans=%d signed=3",n,compressed,len(proofs))
  })
 }
}
