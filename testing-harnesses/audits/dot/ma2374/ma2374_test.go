//go:build linux

package main

import (
 "bytes"
 "compress/gzip"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "testing"
 "time"
)

func TestMA2374PipelinedRemoteEdges(t *testing.T){
 g1CDCSpecific(t,"layout")
 oldSeg,oldDisk,oldWorker,oldMin:=smallObjectSegments,remoteDiskCacheBytes,pipeWorkers,pipeMinRange
 smallObjectSegments=false;remoteDiskCacheBytes=0;pipeWorkers=2;pipeMinRange=4<<20
 defer func(){smallObjectSegments=oldSeg;remoteDiskCacheBytes=oldDisk;pipeWorkers=oldWorker;pipeMinRange=oldMin;ma2374Mode.Store(0)}()
 creds:=Credentials{AccessKeyID:"AKIAMA2374TESTONLY000",SecretAccessKey:"MA2374SyntheticLoopbackSigningKeyOnly012345"}
 signer:=testSigner{accessKey:creds.AccessKeyID,secretKey:creds.SecretAccessKey,region:"us-east-1"}
 for _,name:=range []string{"nginx-1.28.3.tar.gz","zstd-1.5.7.tar.gz"}{
  t.Run(name,func(t *testing.T){
   f,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),name));mustOK(t,e)
   gz,e:=gzip.NewReader(f);mustOK(t,e)
   raw,e:=io.ReadAll(io.LimitReader(gz,8<<20));mustOK(t,e);mustOK(t,gz.Close());mustOK(t,f.Close())
   if len(raw)<6<<20{t.Fatal("corpus failed to furnish a pipelined size")}
   remote:=newDF22Remote(t);link:=newDF22Net(remote.url);link.set(2*time.Millisecond,300)
   proxy:=httptest.NewServer(link);defer proxy.Close()
   defer link.client.CloseIdleConnections()
   dir:=df23Native(t,map[string][]byte{"body":raw})
   s:=df23Offload(t,dir,remote,proxy.URL);mustOK(t,s.Close())
   out:=make([]byte,len(raw))
   for rep:=range 4{
    for arm:=range 3{
     mode:=(rep+arm)%3;ma2374Mode.Store(uint32(mode))
     for _,scenario:=range []string{"short-serial","large-serial","large-pipe","whole-pipe"}{
      store,e:=OpenStore(dir);mustOK(t,e)
      closeRemoteStore(dir)
      remoteReadIndexes.Lock();clear(remoteReadIndexes.m);remoteReadIndexes.order=nil;remoteReadIndexes.used=0;remoteReadIndexes.Unlock()
      packDicts.Lock();clear(packDicts.m);packDicts.order=nil;packDicts.Unlock()
      rs,e:=remoteStoreFor(dir);mustOK(t,e)
      srv:=httptest.NewServer(NewServer(store,creds,"us-east-1"))
      cl:=&http.Client{Transport:&http.Transport{MaxIdleConnsPerHost:2},Timeout:25*time.Second}
      pipeWorkers=2
      if scenario=="large-serial"{pipeWorkers=1}
      want:=raw
      q:=mustSignedRequest(t,signer,http.MethodGet,srv.URL+"/b/body",nil)
      code:=http.StatusOK
      if scenario!="whole-pipe"{
       offset:=4093+rep*1039
       n:=5<<20
       if scenario=="short-serial"{n=4096}
       q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",offset,offset+n-1))
       want=raw[offset:offset+n]
       code=http.StatusPartialContent
      }
      ps,pt:=ma2374PipeStarts.Load(),ma2374PartialTries.Load()
      before:=rs.snapshot();now:=time.Now()
      resp,e:=cl.Do(q);mustOK(t,e)
      _,e=io.ReadFull(resp.Body,out[:len(want)]);mustOK(t,e)
      var extra [1]byte
      if _,e=io.ReadFull(resp.Body,extra[:]);e!=io.EOF{t.Fatal("nonempty response tail",e)}
      mustOK(t,resp.Body.Close())
      if resp.StatusCode!=code||!bytes.Equal(out[:len(want)],want){t.Fatal("signed replay data changed",scenario,mode)}
      // The reader has finished; let already scheduled prefetch finish before
      // capturing transport totals and closing the per-request remote store.
      deadline:=time.Now().Add(2*time.Second)
      for rs.ahead.Load()!=0&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
      if rs.ahead.Load()!=0{t.Fatal("remote attempts did not settle")}
      elapsed:=time.Since(now)
      delta:=remoteStatsDelta(rs.snapshot(),before)
      npipe,npartial:=ma2374PipeStarts.Load()-ps,ma2374PartialTries.Load()-pt
      expected:=scenario=="large-pipe"||scenario=="whole-pipe"
      if (npipe==1)!=expected||delta.Gets==0 {t.Fatal("did not exercise intended pipeline or cold remote",scenario,npipe,delta.Gets)}
      if expected&&mode==1&&npartial!=0{t.Fatal("new pipeline still planned a boundary-only span")}
      t.Logf("MA2374 row source=%s scenario=%s rep=%d mode=%d out=%d pipe=%d partial=%d gets=%d bytes=%d nanos=%d",name,scenario,rep,mode,len(want),npipe,npartial,delta.Gets,delta.GetBytes,elapsed.Nanoseconds())
      cl.CloseIdleConnections();srv.Close();store.Close();closeRemoteStore(dir)
     }
    }
   }
  })
 }
}
