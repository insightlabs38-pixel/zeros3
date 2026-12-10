from pathlib import Path
import re
p=Path(__file__).resolve().parent
s=(p.parent/'ma1064/src/zeros3.go').read_text()
# Replace all instrumentation by the bounded per-migration budget. Dry runs
# do not create the prepared cache, and compact mode keeps its old path.
a=s.index('\n\t\tif pol.Apply && ma1064Mode.Load() > 0 {')
b=s.index('\n\t\tdp.cache',a)
s=s[:a]+'''
		if pol.Apply && !pol.CompactNumericBases {
			pol.cache.znPreparedBudget = 8 << 20
			pol.cache.znPrepared = make(map[[32]byte]*authZNPrepared)
		}'''+s[b:]
s=s.replace('ma1064Entry','authZNPrepared').replace('ma1064Capture','authZNCapture').replace('ma1064NewEntry','authZNNewPrepared')
s=re.sub(r'^\s*ma1064(?:CountRuns|Staged|Reused|NativeWrites)\.Add\(1\)\n','\n',s,flags=re.M)
assert 'ma1064' not in s
test=(p.parent/'ma1064/src/ma1064_test.go').read_text()
a=test.index('type ma1064Capture');b=test.index('func TestMA1064CaptureBounds',a)
capture=test[a:b].replace('ma1064Capture','authZNCapture')
entry=(p.parent/'ma1064/entry_test.go').read_text().replace('package main\n\n','',1)
entry=entry.replace('ma1064Entry','authZNPrepared').replace('ma1064Capture','authZNCapture').replace('ma1064NewEntry','authZNNewPrepared')
a=s.index('func newAuthPlanCache()')
s=s[:a]+'''// authZNCapture holds at most the remaining plan cache capacity. An
// over-budget container is still counted but is encoded during apply.
'''+capture+entry+'\n'+s[a:]
(p/'src'/'zeros3.go').write_text(s)
a=test.index('func TestMA1064CaptureBounds');b=test.index('func TestMA1064PackedNumericApply',a)
r=test[a:b].replace('MA1064CaptureBounds','MA1067CaptureBounds').replace('ma1064Capture','authZNCapture').replace('ma1064Subset','ma1067Subset')
r+= '''
func TestMA1067Match(t *testing.T) {
 c:=authZNCapture{limit:135}
 c.Write([]byte{1,2,3})
 cfg:=ncNumcoreEncOpts{Workers:2}
 b:=[]ncNumcoreBaseIn{{ID:ncNumcoreID{1},Len:5},{ID:ncNumcoreID{2},Len:6}}
 a:=[]ncNumcoreAuxIn{{ID:ncNumcoreID{3}}}
 p:=authZNNewPrepared(&c,cfg,b,a)
 if !p.matches(cfg,b,a)||p.capacity!=135{t.Fatal("entry or capacity mismatch")}
 if p.matches(cfg,[]ncNumcoreBaseIn{b[1],b[0]},a){t.Fatal("base order mismatch reused")}
 if p.matches(cfg,b,[]ncNumcoreAuxIn{{ID:ncNumcoreID{4}}}){t.Fatal("aux mismatch reused")}
 b[0].Len++;if p.matches(cfg,b,a){t.Fatal("base size mismatch reused")};b[0].Len--
 cfg.Workers++;if p.matches(cfg,b,a){t.Fatal("options mismatch reused")}
}
func TestMA1067Native(t *testing.T) {
 for _,s:=range []int{1024,6144} {
  a,b:=ma1067Subset(t,100000,s),ma1067Subset(t,101000,s)
  l:=newAuthLab(t);l.s.writeBinaryManifests=true;l.put("base",a);l.put("target",b)
  rep:=l.migrate(AuthPolicy{Order:"oldest",MinSaving:.01,MaxDepth:2,Workers:2,MaxReadAmp:-1})
  zn:=0;for _,p:=range rep.Plans{if p.Reason=="zn7"{zn++}}
  if zn!=1 {t.Fatalf("fixture did not publish exact ZN7: %+v",rep.Plans)}
  r,e:=l.s.authLoad(sha256.Sum256(b));if e!=nil||r==nil{t.Fatal(e)}
  q,e:=l.s.authRecordBlob(r);if e!=nil{t.Fatal(e)}
  got:=fmt.Sprintf("%x",sha256.Sum256(q))
  want:=map[int]string{1024:"eb412c6bf5079f3491c40f1190c18cadb31836a0dc87b23d9bfad0548bd8e125",6144:"3bb1a39ef1dbd49a2b3a2338adec57c939301301369899d16c7ed4c7abc28bf3"}
  if got!=want[s]{t.Fatal("materialized container differs",got)}
  if _,e:=l.s.finishAuthorityArchive(context.Background(),0);e!=nil{t.Fatal(e)}
  l.close();l.open()
  read:=gf2SignedReader(t,l)
  if !bytes.Equal(read("target",0,0),b)||!bytes.Equal(read("target",10987,4096),b[10987:10987+4096]){t.Fatal("signed archive differs")}
  l.verifyOK("numeric cache exact result")
  l.close()
 }
}
'''
(p/'src'/'ma1067_test.go').write_text('package main\nimport("testing";"bytes";"os";"encoding/binary";"encoding/json";"crypto/sha256";"fmt";"context";"sort")\n'+r)
