from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
s=s.replace('"crypto/sha256"','"crypto/sha256"\n "context"\n "fmt"')
before='func TestMA2361KeptPackAfterRetention(t *testing.T){'
after='''func TestMA2364RefreshKeptPackAfterRetention(t *testing.T) {
 for _,enabled:=range []bool{false,true}{
  t.Run(fmt.Sprintf("refresh-%t",enabled),func(t *testing.T){ma2364Retention(t,enabled)})
 }
}
func ma2364Retention(t *testing.T,enabled bool){
 ma2364Refresh.Store(enabled)
 defer ma2364Refresh.Store(false)'''
assert s.count(before)==1
s=s.replace(before,after)
before=''' mustOK(t,ss.DeleteObject("b","retiring"))'''
assert s.count(before)==1
s=s.replace(before,''' step:=func(ok bool,doRemote bool)(pr PlacementReport){
  t.Helper()
  rr,e:=ss.reachabilityScan(false,nil);mustOK(t,e)
  if !rr.OK(){t.Fatal("incomplete fixture")}
  ss.maintMu.Lock()
  defer ss.maintMu.Unlock()
  m:=MaintReport{LiveSetOK:ok}
  ps:=map[[2]string]bool{}
  for _,p:=range ss.packSnap().packs{ps[[2]string{p.tier.String(),p.id}]=true}
  if sel:=ss.maintSelectPacks(&maintEpoch{packs0:ps},rr.liveSet(),nil,MaintOptions{Placement:true},&m);len(sel)!=0{t.Fatal("selection should not rewrite packs")}
  if doRemote {ss.maintRemote(context.Background(),&pr)}
  return pr
 }
 if pr:=step(true,true);pr.Offload!=nil||pr.OffloadError!=""||ss.offloadCandidates(){t.Fatalf("live metadata must stay local: %+v",pr)}
'''+before)
a=s.index(' cached:=ss.offloadCandidates()')
b=s.index(' df22ReadAll(t,ss',a)
s=s[:a]+''' // A declined/incomplete mark may not invalidate an existing hold.
 step(false,false)
 if ss.offloadCandidates(){t.Fatal("an incomplete mark changed offload eligibility")}
 pr:=step(true,true)
 automatic:=pr.Offload!=nil
 if automatic!=enabled||pr.OffloadError!=""{t.Fatalf("wrong automatic offload decision: %+v",pr)}
 var done RemoteOffloadReport
 if automatic{done=*pr.Offload}else{
  opt.Apply=true
  done,e=ss.remoteOffload(opt);mustOK(t,e)
 }
 if done.Packs!=1||done.VerifyBytes!=done.ObjectBytes||ss.offloadCandidates(){t.Fatalf("apply not verified: %+v",done)}
 if pr:=step(true,true);pr.Offload!=nil||pr.OffloadError!=""{t.Fatalf("idle step should not schedule more offloads: %+v",pr)}
'''+s[b:]
s=s.replace('MA2361 ordinary cached candidate=%t fresh eligible=%d offloaded=%d physical_before=%d stub=%d",cached,fresh.Packs,done.Packs','MA2364 refresh=%t automatic=%t offloaded=%d physical_before=%d stub=%d",enabled,automatic,done.Packs')
Path(sys.argv[2]).write_text(s)
