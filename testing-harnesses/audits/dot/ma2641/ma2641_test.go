package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "sync/atomic"
 "testing"
)

func TestMA2641PlainFallbackSameEndpointReplay(t *testing.T){
 sourceBody:=genRandomBytes(264101,2<<20)
 digest:=sha256.Sum256(sourceBody);hd:=hex.EncodeToString(digest[:])
 for _,mode:=range []string{"stock_redirect","spool_redirect","spool_corrupted_capture"}{
  t.Run(mode,func(t *testing.T){
   dir:=t.TempDir();t.Setenv("TMPDIR",dir)
   source:=filepath.Join(dir,"before")
   mustOK(t,os.WriteFile(source,sourceBody,0600))
   p:=newDF86Peer(t,"b")
   cfg:=p.cfg()
   cfg.HTTPClient=p.ts.Client() // ordinary same-address Go replay
   cfg.Bucket,cfg.Key,cfg.LocalPath="b","object",source
   cfg.spoolPlainFallback=mode!="stock_redirect"
   var calls atomic.Int32
   p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
    if r.URL.Path==zeros3SyncInfoPath{http.NotFound(w,r);return true}
    if r.Method!=http.MethodPut||r.URL.Path!="/b/object"{return false}
    n:=calls.Add(1)
    if r.ContentLength!=int64(len(sourceBody))||r.Header.Get("x-amz-content-sha256")!=hd{t.Error("changed signed headers",n)}
    if n!=1{return false}
    got,e:=io.ReadAll(r.Body)
    if e!=nil||!bytes.Equal(got,sourceBody){t.Error("wrong first request bytes",e)}
    if e=os.WriteFile(source,[]byte("new local source after capture"),0600);e!=nil{t.Error(e)}
    if mode=="spool_corrupted_capture"{
     matches,e:=filepath.Glob(filepath.Join(dir,"zeros3-sync-plain-*.tmp"))
     if e!=nil||len(matches)!=1{t.Error("wrong staged object",len(matches),e)}else{
      f,e:=os.OpenFile(matches[0],os.O_WRONLY,0600)
      if e!=nil{t.Error(e)}else{
       _,e=f.WriteAt([]byte{sourceBody[0]^1},0);if e!=nil{t.Error(e)}
       f.Close()
      }
     }
    }
    // No first commit: redirect the complete signed request to the
    // identical authority, path, and query so the signature stays valid.
    w.Header().Set("Location",r.URL.RequestURI())
    w.WriteHeader(http.StatusTemporaryRedirect)
    return true
   }
   got,e:=syncFile(cfg)
   t.Logf("MA2641 lane=%s puts=%d bytes=%d stopped=%t",mode,calls.Load(),got.UploadedBytes,e!=nil)
   if calls.Load()!=2{t.Fatalf("expected one controlled replay: %v",e)}
   if matches,x:=filepath.Glob(filepath.Join(dir,"zeros3-sync-plain-*.tmp"));x!=nil||len(matches)!=0{t.Fatal("staging residue",x,matches)}
   if mode=="spool_corrupted_capture"{
    if e==nil{t.Fatal("corrupted staging was accepted")}
    if _,er:=p.srv.store.lookupObject("b","object");!errors.Is(er,errNoSuchKey){t.Fatal("failed staged replay published an object",er)}
    return
   }
   mustOK(t,e)
   if !got.FellBackToPlainPut||got.UploadedBytes!=int64(len(sourceBody)){t.Fatalf("unexpected stats %+v",got)}
   if content:=getSyncObjectBytes(t,p.ts,p.creds,p.region,"b","object");!bytes.Equal(content,sourceBody)||df88VersionCount(t,p,"b","object")!=1{
    t.Fatal("signed replay published a different body or too many versions")
   }
  })
 }
}
