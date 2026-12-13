package main

import (
 "bytes"
 "encoding/json"
 "errors"
 "fmt"
 "testing"
)
func TestMA2654RealCommitCapReturnsExactLocalPrefix(t *testing.T){
 const n=200
 p:=newDF86ReplPeers(t,n)
 seed:=bytes.Repeat(genRandomBytes(260000,1<<20),65)
 _,e:=p.src.store.PutObject("source","seed",seed,"application/octet-stream",nil);mustOK(t,e)
 objects:=make([]xmlContent,0,n)
 for i:=range n{
  key:=fmt.Sprintf("objects/%03d",i)
  _,_,e=p.src.store.CopyObject(CopyObjectRequest{SrcBucket:"source",SrcKey:"seed",DstBucket:"source",DstKey:key});mustOK(t,e)
  objects=append(objects,xmlContent{Key:key,Size:int64(len(seed))})
 }
 si,e:=discoverZeroS3Sync(p.cfg.Source);mustOK(t,e)
 di,e:=discoverZeroS3Sync(p.cfg.Dest);mustOK(t,e)
 wide:=&nativeReplWindow{objects:objects}
 err:=planNativeReplWindow(p.cfg,si,di,wide)
 var hint *nativeDescribeBatchSizeError
 if !errors.As(err,&hint)||len(wide.commits)!=n{t.Fatalf("not a real local commit-cap control: %v %d",err,len(wide.commits))}
 fit:=nativeDescribeRetryWidth(err,n)
 if fit<=n/2||fit>=n{t.Fatal("did not improve on blind halving",fit)}
 encode:=func(k int)int{
  data,e:=json.Marshal(nativeBatchEnvelope[syncCommitRequest]{Version:nativeBatchVersion,Items:wide.commits[:k]})
  mustOK(t,e);return len(data)
 }
 a,b:=encode(fit),encode(fit+1)
 if a>maxNativeBatchBytes||b<=maxNativeBatchBytes{t.Fatal("local prefix was not exact",a,b)}
 accepted:=&nativeReplWindow{objects:objects[:fit]}
 mustOK(t,planNativeReplWindow(p.cfg,si,di,accepted))
 if len(accepted.commits)!=fit||p.count("destination "+nativeBatchCommit)!=0||p.count("destination "+zeros3SyncCommitPath)!=0{
  t.Fatal("read-only planning published or dropped a row")
 }
 t.Logf("MA2654 attempted=%d fitting=%d bytes=%d next_bytes=%d commit_requests=0",n,fit,a,b)
}
