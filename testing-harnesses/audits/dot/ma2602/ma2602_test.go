package main

import (
 "bytes"
 "crypto/sha256"
 "net/http"
 "os"
 "path/filepath"
 "testing"
)
func TestMA2602SignedResyncOverBodyLimit(t *testing.T){
 path:=filepath.Join(t.TempDir(),"archive")
 f,e:=os.Create(path);mustOK(t,e)
 block:=genRandomBytes(260200,1<<20);s:=sha256.New()
 for range 65{_,e=f.Write(block);mustOK(t,e);s.Write(block)}
 mustOK(t,f.Close())
 p:=newDF86Peer(t,"b")
 cfg:=p.cfg();cfg.LocalPath,cfg.Bucket,cfg.Key=path,"b","archive"
 initial,e:=syncFile(cfg);mustOK(t,e)
 if initial.LogicalBytes!=65<<20||initial.UploadedBytes<=0||initial.UploadedBytes>65<<20{t.Fatal("first transfer did not upload the fixture",initial)}
 yes,etag,e:=headSyncDestination(cfg);mustOK(t,e)
 if !yes||etag==""{t.Fatal("head lost large object identity")}
 again,e:=syncFile(cfg);mustOK(t,e)
 if again.LogicalBytes!=initial.LogicalBytes||again.UploadedBytes!=0||again.ChunksReused!=again.TotalChunks||again.TotalChunks!=initial.TotalChunks{t.Fatal("did not reuse existing data",again)}
 _,out,e:=p.srv.store.GetObject("b","archive");mustOK(t,e)
 h:=sha256.Sum256(out)
 if len(out)!=65<<20||!bytes.Equal(h[:],s.Sum(nil))||df88VersionCount(t,p,"b","archive")!=2{
  t.Fatal("large payload or history changed")
 }
 if n:=p.count(http.MethodPost+" "+zeros3SyncCommitPath);n!=2{t.Fatal("unexpected commit count",n)}
 t.Logf("MA2602 total=%d upload_first=%d upload_again=%d chunks=%d versions=2",again.LogicalBytes,initial.UploadedBytes,again.UploadedBytes,again.TotalChunks)
}
