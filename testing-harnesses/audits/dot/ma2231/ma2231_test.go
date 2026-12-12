//go:build linux

package main

import (
 "testing"
 "time"
)

func TestMA2231OffloadLocalReadPhaseCensus(t *testing.T) {
 g1CDCSpecific(t,"layout")
 for _,lane:=range []string{"raw","native"}{
  t.Run(lane,func(t *testing.T){
   r:=newDF22Remote(t)
   var dir string
   var bodies map[string][]byte
   if lane=="raw"{dir,bodies=df22Store(t,12,1_100_000)} else {
    dir,bodies=df23History(t)
    _,e:=tierRebalance(dir,rebalanceOptions{Apply:true,Compress:true,TargetBytes:defaultPackTargetBytes});mustOK(t,e)
   }
   mustOK(t,RemoteInit(dir,remoteConfig{Endpoint:r.url,Bucket:r.bucket,Region:"us-east-1"}))
   s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   for i:=range ma2231Bytes {ma2231Reads[i].Store(0);ma2231Bytes[i].Store(0)}
   opt:=DefaultRemoteOffloadOptions();opt.Apply=true;opt.BundleBelow=2<<20;opt.BundleTarget=8<<20
   ts:=time.Now()
   got,e:=s.remoteOffload(opt);mustOK(t,e)
   wall:=time.Since(ts)
   if got.Packs==0||got.VerifyBytes!=got.ObjectBytes{t.Fatal("expected real verified origin publication",got)}
   names:=[4]string{"content_name","upload_source","index_identity","read_index_build"}
   for i,n:=range names {
    if ma2231Bytes[i].Load()==0{t.Fatal("inactive local read phase",lane,n)}
    t.Logf("MA2231 row lane=%s phase=%s calls=%d local_bytes=%d",lane,n,ma2231Reads[i].Load(),ma2231Bytes[i].Load())
   }
   t.Logf("MA2231 apply lane=%s packs=%d objects=%d source_pack_bytes=%d remote_verified=%d wall=%d",lane,got.Packs,got.Objects,got.PackBytes,got.VerifyBytes,wall.Nanoseconds())
   df22ReadAll(t,s,bodies)
  })
 }
}
