package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)

func TestMA1527SignedPackAndBundle(t *testing.T) {
 g1CDCSpecific(t,"layout")
 for _, lane := range []struct{name string; n, size int; below, part int64; single, multipart bool}{
  {"single-put",6,1200000,0,16<<20,true,false},
  {"bundle",8,1200000,4<<20,16<<20,false,false},
  {"multipart-single",4,8500000,0,5<<20,true,true},
  {"multipart-reuse",2,27<<20,0,5<<20,true,true},
 }{
  t.Run(lane.name,func(t *testing.T){
   orig:=remotePartBytes
   remotePartBytes=lane.part
   t.Cleanup(func(){remotePartBytes=orig})
   remote:=newDF22Remote(t)
   dir, bodies:=df22Store(t,lane.n,lane.size)
   df22Init(t,dir,remote,"audit/"+lane.name)
   s,e:=OpenStore(dir);mustOK(t,e)
   defer func(){if s!=nil{mustOK(t,s.Close())}}()
   opt:=DefaultRemoteOffloadOptions()
   opt.Apply,opt.BundleBelow,opt.BundleTarget=true,lane.below,16<<20
   stats,e:=s.remoteOffload(opt);mustOK(t,e)
   if stats.Packs==0 || (stats.Remote.Posts>0)!=lane.multipart || (stats.Bundles==0)!=lane.single {t.Fatal("upload lane not exercised",stats)}
   count:=0
   maxSize:=int64(0)
   for _,p:=range s.packSnap().packs {
    remoteBody:=remoteBodyAt(p.path)
    if remoteBody==nil {continue}
    side:=remoteBody.side
    if lane.single && !strings.HasPrefix(side.Key,"packs/") || side.ObjectSize<side.Size ||
       (lane.single && (side.Offset!=0 || side.ObjectSize!=side.Size || side.Key!="packs/"+side.ID+packFileSuffix)) {
     t.Fatal("wrong object or pack identity",side)
    }
    digest,e:=hex.DecodeString(side.ObjectSHA256);mustOK(t,e)
    if len(digest)!=sha256.Size {t.Fatal("missing whole hash")}
    maxSize=max(maxSize,side.ObjectSize)
    count++
   }
   if lane.name=="multipart-reuse" && maxSize<=int64(remoteUploadParts)*remotePartBytes {t.Fatal("large lane did not reuse an upload buffer",maxSize)}
   if count!=stats.Packs{t.Fatal("remote pack count differs",count,stats.Packs)}
   mustOK(t,s.Close());s=nil
   s,e=OpenStore(dir);mustOK(t,e)
   df22ReadAll(t,s,bodies)
   handler,signer:=newTestServerAndSignerFor(t,s)
   signed:=0
   for key,data:=range bodies {
    for i:=range 12 {
     width:=4096+(i%3)*12288
     off:=(i*160049+1291)%(len(data)-width)
     uri:="/b/"+key
     req:=httptest.NewRequest(http.MethodGet,uri,nil)
     req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+width-1))
     signTestRequest(t,req,signer,uri,"",nil,time.Now(),nil)
     rr:=httptest.NewRecorder();handler.ServeHTTP(rr,req)
     if rr.Code!=http.StatusPartialContent || !bytes.Equal(rr.Body.Bytes(),data[off:off+width]) {
      t.Fatal("signed range differs",key,off,width,rr.Code)
     }
     signed++
    }
   }
   t.Logf("MA1527 exact lane=%s packs=%d signed=%d gets=%d verified=%d",lane.name,count,signed,stats.Remote.Gets,stats.VerifyBytes)
  })
 }
}
