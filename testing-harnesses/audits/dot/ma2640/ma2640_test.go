package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "net/http"
 "os"
 "path/filepath"
 "sync/atomic"
 "testing"
)

func TestMA2640SignedPlainSpoolFallback(t *testing.T){
 file,e:=os.ReadFile(os.Getenv("MA2640_ARCHIVE"));mustOK(t,e)
 for _,mode:=range []string{"stock","staged","empty","failed_put","failed_spool"}{
  t.Run(mode,func(t *testing.T){
   p:=newDF86Peer(t,"b")
   body:=file
   if mode=="empty"{body=nil}
   digest:=sha256.Sum256(body);hd:=hex.EncodeToString(digest[:])
   source:=filepath.Join(t.TempDir(),"local-binary")
   mustOK(t,os.WriteFile(source,body,0600))
   dir:=t.TempDir()
   tmp:=dir
   if mode=="failed_spool"{tmp=filepath.Join(dir,"not-created")}
   t.Setenv("TMPDIR",tmp)
   var put atomic.Int32
   var staged atomic.Int64
   p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
    switch {
    case r.URL.Path==zeros3SyncInfoPath:
     http.NotFound(w,r);return true
    case r.Method==http.MethodPut && r.URL.Path=="/b/chosen":
     put.Add(1)
     if r.ContentLength!=int64(len(body))||r.Header.Get("x-amz-content-sha256")!=hd {t.Error("incorrect declared signed body")}
     paths,err:=filepath.Glob(filepath.Join(dir,"zeros3-sync-plain-*.tmp"))
     if err!=nil{t.Error(err)}
     if mode!="stock"{
      if len(paths)!=1 {t.Error("expected exactly one staged file",len(paths))}
      for _,path:=range paths{
       info,err:=os.Stat(path)
       if err!=nil{t.Error(err);continue}
       if info.Mode().Perm()!=0600 {t.Error("scratch file not private")}
       staged.Store(info.Size())
      }
     }
     if err:=os.WriteFile(source,[]byte("source changed after capture"),0600);err!=nil {t.Error(err)}
     if mode=="failed_put" {
      writeSyncError(w,http.StatusInternalServerError,"InternalError","controlled rejected PUT")
      return true
     }
    }
    return false
   }
   cfg:=p.cfg()
   cfg.Bucket,cfg.Key,cfg.LocalPath="b","chosen",source
   cfg.Metadata=map[string]string{"origin":"storage-audit"}
   cfg.spoolPlainFallback=mode!="stock"
   st,e:=syncFile(cfg)
   paths,le:=filepath.Glob(filepath.Join(dir,"zeros3-sync-plain-*.tmp"))
   if le!=nil||len(paths)!=0 {t.Fatal("staging residue",paths,le)}
   t.Logf("MA2640 mode=%s size=%d puts=%d staged=%d exact_digest=%s",mode,len(body),put.Load(),staged.Load(),hd)
   if mode=="failed_put"||mode=="failed_spool"{
    if e==nil {t.Fatal("failure control was accepted")}
    if mode=="failed_spool"&&put.Load()!=0 ||mode=="failed_put"&&put.Load()!=1 {t.Fatal("failure crossed wrong side of dispatch")}
    if _,e:=p.srv.store.lookupObject("b","chosen");e==nil {t.Fatal("failure still created object")}
    return
   }
   mustOK(t,e)
   if put.Load()!=1||!st.FellBackToPlainPut||st.UploadedBytes!=int64(len(body)){t.Fatalf("unexpected PUT stats %+v",st)}
   actual:=getSyncObjectBytes(t,p.ts,p.creds,p.region,"b","chosen")
   _,m,e:=p.srv.store.HeadObject("b","chosen");mustOK(t,e)
   if !bytes.Equal(actual,body)||m.ObjectSHA256!=hd||len(m.Metadata)!=1 {t.Fatal("exact signed content and metadata did not survive")}
   if mode!="stock"&&staged.Load()!=int64(len(body)) {t.Fatal("stage did not hold the exact body")}
  })
 }
}
