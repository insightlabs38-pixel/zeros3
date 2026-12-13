package main

import (
 "bytes"
 "net/http"
 "os"
 "path/filepath"
 "sync/atomic"
 "testing"
)

func TestMA2642DiscoveryFailuresChooseOrdinaryPUT(t *testing.T){
 desired:=genRandomBytes(264201,210000)
 prior:=[]byte("prior object before controlled request")
 other:=[]byte("a later independent operator value")
 for _,lane:=range []string{"native","unsupported_404","http_503","connection_lost","malformed_200"}{
  t.Run(lane,func(t *testing.T){
   p:=newDF86Peer(t,"b")
   source:=filepath.Join(t.TempDir(),"source")
   mustOK(t,os.WriteFile(source,desired,0600))
   cfg:=p.cfg();cfg.Bucket,cfg.Key,cfg.LocalPath="b","k",source
   var output bytes.Buffer
   cfg.Out=&output
   _,e:=p.srv.store.PutObject("b","k",prior,"application/octet-stream",nil);mustOK(t,e)
   var native,ordinary,infos atomic.Int32
   p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
    if r.URL.Path==zeros3SyncInfoPath{
     infos.Add(1)
     switch lane{
     case "unsupported_404":http.NotFound(w,r);return true
     case "http_503":writeSyncError(w,http.StatusServiceUnavailable,"ServiceUnavailable","controlled temporary failure");return true
     case "connection_lost":panic(http.ErrAbortHandler)
     case "malformed_200":w.WriteHeader(http.StatusOK);_,_=w.Write([]byte("{"));return true
     }
    }
    if r.Method==http.MethodPut&&r.URL.Path=="/b/k" || r.URL.Path==zeros3SyncCommitPath {
     if r.URL.Path==zeros3SyncCommitPath{native.Add(1)}else{
      ordinary.Add(1)
      if r.Header.Get("If-Match")!=""||r.Header.Get("If-None-Match")!=""{t.Error("not an unguarded compatibility PUT")}
     }
     if _,e:=p.srv.store.PutObject("b","k",other,"application/octet-stream",map[string]string{"writer":"operator"});e!=nil{t.Error(e)}
    }
    return false
   }
   st,e:=syncFile(cfg)
   got:=getSyncObjectBytes(t,p.ts,p.creds,p.region,"b","k")
   versions:=df88VersionCount(t,p,"b","k")
   noticed:=bytes.Contains(output.Bytes(),[]byte("falling back to a full PutObject"))
   t.Logf("MA2642 lane=%s discovery=%d ordinary=%d native=%d versions=%d other_current=%t fallback_notice=%t",
    lane,infos.Load(),ordinary.Load(),native.Load(),versions,bytes.Equal(got,other),noticed)
   if infos.Load()==0{t.Fatal("no discovery")}
   if lane=="native"{
    if e==nil||ordinary.Load()!=0||native.Load()!=1||st.FellBackToPlainPut||!bytes.Equal(got,other)||versions!=2||noticed{
     t.Fatal("native precondition control did not protect writer",e)
    }
    return
   }
   if e!=nil||ordinary.Load()!=1||native.Load()!=0||!st.FellBackToPlainPut||!bytes.Equal(got,desired)||versions!=3||!noticed{
    t.Fatal("observed fallback behavior differed",e)
   }
  })
 }
}
