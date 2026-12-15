package main

import (
 "bytes"
 "errors"
 "os"
 "path/filepath"
 "testing"
)
func TestMA3394UnavailableCheckpointSource(t *testing.T){
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e)
 closed:=false;defer func(){if !closed{s.Close()}}()
 mustOK(t,s.CreateBucket("b"))
 _,e=s.PutObject("b","stable",[]byte("contents"),"text/plain",nil);mustOK(t,e)
 mustOK(t,s.nsConsolidate(true))
 path:=filepath.Join(dir,"journal",nsGenName)
 before,e:=os.ReadFile(path);mustOK(t,e)
 end,sz:=df104Published(s)
 marker:=errors.New("journal state unavailable for checkpoint")
 // Defensive unit test of refusal. The durable source and its file are
 // otherwise valid; no partial or deliberately broken frame is constructed.
 s.commitMu.Lock()
 s.journal.mu.Lock();s.journal.poisoned=marker;s.journal.mu.Unlock()
 s.commitMu.Unlock()
 e=s.nsConsolidate(true)
 if !errors.Is(e,marker){t.Fatalf("publication used an unavailable source: %v",e)}
 got,e:=os.ReadFile(path);mustOK(t,e)
 after,n:=df104Published(s)
 if after!=end||n!=sz||!bytes.Equal(got,before){t.Fatal("failed checkpoint replaced the existing bound")}
 _,payload,e:=s.GetObject("b","stable");mustOK(t,e)
 if !bytes.Equal(payload,[]byte("contents")){t.Fatal("readable prefix changed")}
 mustOK(t,s.Close());closed=true
 reopened,e:=OpenStore(dir);mustOK(t,e);defer reopened.Close()
 _,payload,e=reopened.GetObject("b","stable");mustOK(t,e)
 if !bytes.Equal(payload,[]byte("contents")){t.Fatal("restart changed data")}
 t.Log("MA3394 exact: prior checkpoint remains byte-identical until safe reopen")
}
