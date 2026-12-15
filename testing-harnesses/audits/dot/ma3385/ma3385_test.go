package main

import (
 "net/http"
 "testing"
)

func TestMA3385WarmNegotiations(t *testing.T){
 p:=newDF86Peer(t,"b")
 cfg:=p.cfg()
 cfg.LocalPath=writeSyncTempFile(t,t.TempDir(),"original",genRandomBytes(3385,2<<20))
 cfg.Bucket,cfg.Key="b","original"
 chunks,_,err:=scanLocalFileForSync(cfg.LocalPath);mustOK(t,err)
 desc:=make([]syncChunkDescriptor,0,len(chunks))
 seen:=map[string]bool{}
 for _,c:=range chunks{if !seen[c.SHA256]{desc=append(desc,syncChunkDescriptor{SHA256:c.SHA256,Length:c.Length});seen[c.SHA256]=true}}
 cap:=bulkCaps{maxRecords:64,maxBytes:maxBulkBytes}
 got,err:=negotiateBulkMissing(cfg,cap,desc);mustOK(t,err)
 if len(got)!=len(desc){t.Fatalf("cold missing %d want %d",len(got),len(desc))}
 _,err=syncFile(cfg);mustOK(t,err)
 for i:=0;i<7;i++{
  got,err=negotiateBulkMissing(cfg,cap,desc);mustOK(t,err)
  if len(got)!=0{t.Fatalf("warm missing %d",len(got))}
 }
 // Structurally empty but with a trailing byte must still be rejected.
 p.mu.Lock()
 p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
   if r.URL.Path!=zeros3BulkNegotiatePath{return false}
   out:=appendBulkHeader(nil,bulkKindMissing,0,0)
   w.Write(append(out,1))
   return true
 }
 p.mu.Unlock()
 if got,err=negotiateBulkMissing(cfg,cap,desc);err==nil||got!=nil{t.Fatal("empty frame bypassed exact tail check")}
 t.Log("MA3385 exact signed empty validation: cold all missing, warm none missing, one trailing byte rejected")
}
