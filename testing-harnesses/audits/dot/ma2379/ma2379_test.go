//go:build linux

package main

import (
 "bytes"
 "compress/gzip"
 "encoding/binary"
 "fmt"
 "io"
 "math/rand/v2"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "testing"
 "time"
)

func TestMA2379SignedBundleMemberBoundary(t *testing.T){
 g1CDCSpecific(t,"layout")
 oldSmall,oldPack,oldDisk:=smallObjectSegments,directPackTarget,remoteDiskCacheBytes
 smallObjectSegments=false;directPackTarget=256<<10;remoteDiskCacheBytes=0
 defer func(){smallObjectSegments=oldSmall;directPackTarget=oldPack;remoteDiskCacheBytes=oldDisk;ma2375Mode.Store(0)}()
 creds:=Credentials{AccessKeyID:"AKIAMA2379TESTONLY000",SecretAccessKey:"MA2379SyntheticLoopbackSigningKeyOnly012345"}
 signer:=testSigner{accessKey:creds.AccessKeyID,secretKey:creds.SecretAccessKey,region:"us-east-1"}
 for _,source:=range []string{"raw-control","nginx-1.28.3.tar.gz"}{
  t.Run(source,func(t *testing.T){
   const objectBytes=1_500_000
   bodies:=make([]byte,objectBytes*3)
   if source=="raw-control"{
    r:=rand.New(rand.NewPCG(2379,1))
    for i:=0;i<len(bodies);i+=8{binary.LittleEndian.PutUint64(bodies[i:],r.Uint64())}
   }else{
    f,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),source));mustOK(t,e)
    gz,e:=gzip.NewReader(f);mustOK(t,e)
    _,e=io.ReadFull(gz,bodies);mustOK(t,e);mustOK(t,gz.Close());mustOK(t,f.Close())
   }
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
   for i:=range 3{_,e=s.PutObject("b",fmt.Sprintf("obj%d",i),bodies[i*objectBytes:(i+1)*objectBytes],"application/octet-stream",nil);mustOK(t,e)}
   s.sealSegments();mustOK(t,s.Close())
   move,e:=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
   if move.PacksMoved<6{t.Fatal("insufficient direct pack splits")}
   backend:=newDF22Remote(t);off:=df23Offload(t,dir,backend,"")
   rr,e:=remoteStoreFor(dir);mustOK(t,e)
   st:=off.packSnap()
   var picked int=-1;var boundary,inside int64
   for i:=range 3{
    _,m,e:=off.headServed("b",fmt.Sprintf("obj%d",i));mustOK(t,e)
    for k:=1;k<m.chunkCount();k++{
     a,ok:=st.lookup(m.sum(k-1));b,found:=st.lookup(m.sum(k))
     if !ok||!found||a.pack==b.pack||m.length(k-1)<16<<10||m.length(k)<16<<10{continue}
     x,y:=remoteBodyAt(st.packs[a.pack].path),remoteBodyAt(st.packs[b.pack].path)
     if x==nil||y==nil||x.side.Key!=y.side.Key||x.side.ObjectSHA256!=y.side.ObjectSHA256{continue}
     end:=x.side.Offset+int64(a.off)+int64(a.stored)
     start:=y.side.Offset+int64(b.off)-st.packs[b.pack].recHdr()
     gap:=start-end;if gap<0{gap=-gap}
     if gap>rr.gapBytes(){continue}
     picked,boundary,inside=i,m.start(k),m.start(k-1)
     break
    }
    if picked>=0{break}
   }
   if picked<0{t.Fatal("fixture did not cross adjacent members of an actual bundle")}
   mustOK(t,off.Close())
   key:=fmt.Sprintf("obj%d",picked)
   buf:=make([]byte,objectBytes);wantFull:=bodies[picked*objectBytes:(picked+1)*objectBytes]
   for rep:=range 5{
    for arm:=range 3{
     mode:=(rep+arm)%3;ma2375Mode.Store(uint32(mode))
     for _,lane:=range []string{"member-cross","one-member","whole"}{
      closeRemoteStore(dir)
      ss,e:=OpenStore(dir);mustOK(t,e)
      r,e:=remoteStoreFor(dir);mustOK(t,e);before:=r.snapshot();marks:=ma2375Merged.Load()
      ts:=httptest.NewServer(NewServer(ss,creds,"us-east-1"))
      cl:=&http.Client{Timeout:20*time.Second}
      req:=mustSignedRequest(t,signer,http.MethodGet,ts.URL+"/b/"+key,nil)
      want:=wantFull;code:=http.StatusOK
      if lane!="whole"{
       lo:=inside+7
       // Explicit parentheses: center the request on the chunk/pack boundary.
       if lane=="member-cross"{lo=boundary-(8<<10)}
       hi:=lo+(16<<10)
       if lane=="one-member"{hi=lo+8192}
       req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",lo,hi-1));want=wantFull[lo:hi];code=http.StatusPartialContent
      }
      resp,e:=cl.Do(req);mustOK(t,e)
      _,e=io.ReadFull(resp.Body,buf[:len(want)]);mustOK(t,e)
      var tail [1]byte
      if _,e=resp.Body.Read(tail[:]);e!=io.EOF{t.Fatal("nonempty signed response tail",e)}
      mustOK(t,resp.Body.Close())
      if resp.StatusCode!=code||!bytes.Equal(buf[:len(want)],want){t.Fatal("signed data mismatch",source,lane)}
      stop:=time.Now().Add(time.Second)
      for r.ahead.Load()!=0&&time.Now().Before(stop){time.Sleep(time.Millisecond)}
      if r.ahead.Load()!=0{t.Fatal("prefetch still busy")}
      d:=remoteStatsDelta(r.snapshot(),before);g:=ma2375Merged.Load()-marks
      if lane=="member-cross" && mode==1 && g==0{t.Fatal("crossing signed range missed the coalescer")}
      if lane=="one-member" && g!=0{t.Fatal("single-member control used coalescer")}
      t.Logf("MA2379 row source=%s lane=%s rep=%d mode=%d plans=%d gets=%d bytes=%d out=%d boundary=%d",source,lane,rep,mode,g,d.Gets,d.GetBytes,len(want),boundary)
      ts.Close();ss.Close()
     }
    }
   }
  })
 }
}
