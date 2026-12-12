//go:build linux

package main

import (
 "bytes"
 "crypto/sha256"
 "io"
 "os"
 "syscall"
 "testing"
)

func TestMA2361KeptPackAfterRetention(t *testing.T){
 g1CDCSpecific(t,"layout")
 useProductionLayout(t)
 s,dir:=p1cOpen(t)
 payload:=p1cBody(2361,48<<10)
 _,e:=s.PutObject("b","retiring",payload,"application/x-retiring",nil);mustOK(t,e)
 s.sealSegments()
 rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
 if !rr.OK(){t.Fatal("fixture scan invalid")}
 var keptID string
 for _,u:=range s.packUsagesLive(rr.liveSet()){if u.LiveManifestRecords>0{
  if keptID!=""{t.Fatal("expected single inline pack")}
  keptID=u.ID
 }}
 if keptID==""{t.Fatal("expected first inline metadata pack")}
 _,e=s.PutObject("b","survivor",payload,"application/x-survivor",nil);mustOK(t,e)
 s.sealSegments();mustOK(t,s.Close())
 _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,IDs:[]string{keptID},Apply:true});mustOK(t,e)
 backend:=newDF22Remote(t);df22Init(t,dir,backend,"ma2361")
 ss,e:=OpenStore(dir);mustOK(t,e);defer ss.Close()
 snap:=ss.packSnap()
 cur,e:=ss.reachabilityScan(false,nil);mustOK(t,e)
 var retainedPath string
 for _,u:=range packUsagesForState(snap,cur.liveSet()){if u.ID==keptID{
  if u.LiveRecords<2||u.LiveManifestRecords!=1{t.Fatalf("expected survivor data and exactly one retained inline record: %+v",u)}
  retainedPath=snap.packs[u.idx].path
 }}
 if retainedPath==""{t.Fatal("no retained path")}
 stat:=func() int64{f,e:=os.Stat(retainedPath);mustOK(t,e);return 512*f.Sys().(*syscall.Stat_t).Blocks}
 wantSHA:=sha256.Sum256(payload)
 before:=stat()
 opt:=DefaultRemoteOffloadOptions();opt.online=true
 warm,e:=ss.remoteOffload(opt);mustOK(t,e)
 if warm.KeptMetadata!=1||warm.Packs!=0||ss.offloadCandidates(){t.Fatalf("expected warm negative cache: %+v",warm)}
 mustOK(t,ss.DeleteObject("b","retiring"))
 ss.maintPruneHistory(0)
 now,e:=ss.reachabilityScan(false,nil);mustOK(t,e)
 if !now.OK(){t.Fatal("retention caused incomplete live set")}
 dataStillLocal:=false
 for _,u:=range packUsagesForState(ss.packSnap(),now.liveSet()){if u.ID==keptID&&u.LiveRecords>0&&u.LiveManifestRecords==0{dataStillLocal=true}}
 if !dataStillLocal{t.Fatal("wanted kept cold pack to carry only still-live data after ordinary retention")}
 cached:=ss.offloadCandidates()
 fresh,e:=ss.remoteOffload(opt);mustOK(t,e)
 if fresh.KeptMetadata!=0||fresh.Packs!=1||!ss.offloadCandidates(){t.Fatalf("fresh planner disagreed with expected post-retention state: %+v",fresh)}
 opt.Apply=true
 done,e:=ss.remoteOffload(opt);mustOK(t,e)
 if done.Packs!=1||done.VerifyBytes!=done.ObjectBytes||ss.offloadCandidates(){t.Fatalf("apply not verified: %+v",done)}
 df22ReadAll(t,ss,map[string][]byte{"survivor":payload})
 entry,man,e:=ss.headServed("b","survivor");mustOK(t,e)
 r:=ss.openServedReader(man,byteRange{0,entry.size-1});defer r.close()
 var restored []byte
 for {d,e:=r.next();if e==io.EOF{break};mustOK(t,e);restored=append(restored,d...)}
 if !bytes.Equal(payload,restored)||sha256.Sum256(restored)!=wantSHA{t.Fatal("survivor changed")}
 t.Logf("MA2361 ordinary cached candidate=%t fresh eligible=%d offloaded=%d physical_before=%d stub=%d",cached,fresh.Packs,done.Packs,before,stat())
}
