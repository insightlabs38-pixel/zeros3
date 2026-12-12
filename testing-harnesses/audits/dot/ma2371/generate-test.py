from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
s=s.replace('"crypto/sha256"','"crypto/sha256"\n "context"\n "fmt"\n "path/filepath"')
s=s.replace('TestMA2361KeptPackAfterRetention','TestMA2371FullPlacementRetention')
a=' ss,e:=OpenStore(dir);mustOK(t,e);defer ss.Close()'
b=''' const placementPolicy=`{"format_version":1,"rules":[{"scope":"current","bucket":"b","tier":"cold"},{"scope":"history","bucket":"b","tier":"cold"}]}`
 mustOK(t,os.WriteFile(filepath.Join(dir,tierPolicyFileName),[]byte(placementPolicy),0644))
 ss,e:=openStoreWith(dir,true,true,true);mustOK(t,e);defer ss.Close()'''
assert s.count(a)==1
s=s.replace(a,b)
a=s.index(' opt:=DefaultRemoteOffloadOptions();opt.online=true')
z=s.index(' mustOK(t,ss.DeleteObject("b","retiring"))',a)
s=s[:a]+''' opt:=defaultMaintOptions();opt.GC=false;opt.Repack=false;opt.RecompressRaw=false;opt.Placement=true
 pass:=func() *PlacementReport{
  t.Helper()
  r,e:=ss.maintainOnline(context.Background(),opt)
  mustOK(t,e)
  if !r.LiveSetOK||r.Deferred!=""||r.Placement==nil||r.Placement.PolicyError!=""||r.Placement.RemoteError!=""||r.Placement.OffloadError!=""{t.Fatalf("placement pass didn't reach the offload gate: %+v",r)}
  return r.Placement
 }
 warm:=pass()
 if warm.Offload==nil||warm.Offload.KeptMetadata!=1||warm.Offload.Packs!=0||ss.offloadCandidates(){
  t.Fatalf("full pass did not warm the live metadata hint: %+v",warm)
 }
 if _,e:=os.Stat(retainedPath);e!=nil{t.Fatal("fixture's retained source was rewritten",e)}
'''+s[z:]
a=s.index(' cached:=ss.offloadCandidates()')
z=s.index(' df22ReadAll(t,ss',a)
s=s[:a]+''' if ss.offloadCandidates(){t.Fatal("expected old hint before the next placement mark")}
 after:=pass()
 if after.Offload==nil||after.Offload.Packs!=1||after.Offload.VerifyBytes!=after.Offload.ObjectBytes{
  t.Fatal(fmt.Errorf("full placement failed to release stale metadata hint: %+v",after))
 }
 if ss.offloadCandidates()||remoteBodyAt(retainedPath)==nil{t.Fatal("expected offloaded source stub")}
 if noop:=pass();noop.Offload!=nil{t.Fatalf("idle next pass tried to offload again: %+v",noop)}
'''+s[z:]
s=s.replace('MA2361 ordinary cached candidate=%t fresh eligible=%d offloaded=%d physical_before=%d stub=%d",cached,fresh.Packs,done.Packs','MA2371 full placement old_kept=%d new_offloaded=%d physical_before=%d stub=%d",warm.Offload.KeptMetadata,after.Offload.Packs')
Path(sys.argv[2]).write_text(s)
