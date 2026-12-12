from pathlib import Path
import re,sys
direct=Path(sys.argv[1]).read_text().replace('TestMA2375PrefetchAcrossBundleMembers','TestMA2385PrefetchGroupPressure').replace('MA2375 row','MA2385 direct')
direct=direct.replace(';ma2375Mode.Store(0)','')
direct=direct.replace('for rep:=range 5{','for rep:=range 2{').replace('for arm:=range 3{','for arm:=range 1{')
direct=direct.replace('mode:=(rep+arm)%3;ma2375Mode.Store(uint32(mode))','mode:=rep+arm')
direct=direct.replace(';m0:=ma2375Merged.Load()','')
a=direct.index('     m:=ma2375Merged.Load()-m0')
b=direct.index('     for _,p:=range lane.spans{',a)
direct=direct[:a]+direct[b:]
direct=direct.replace('     t.Logf("MA2385 direct','     want:=int64(2);if lane.canMerge{want=1};if done.Gets!=want{t.Fatal("wrong backend GET count",lane.name,done.Gets,want)}\n     t.Logf("MA2385 direct')
direct=direct.replace(' groups=%d','').replace('rep,mode,m,stage.Gets','rep,mode,stage.Gets')
direct=direct.replace('     done:=remoteStatsDelta(r.snapshot(),before)','''     limit=time.Now().Add(time.Second)
     for r.ahead.Load()!=0&&time.Now().Before(limit){time.Sleep(time.Millisecond)}
     if r.ahead.Load()!=0{t.Fatal("demand read-ahead did not settle")}
     done:=remoteStatsDelta(r.snapshot(),before)''')
direct=direct.replace(' df22ReadAll(t,s,objects)',''' df22ReadAll(t,s,objects)
 rr,e:=remoteStoreFor(dir);mustOK(t,e)
 until:=time.Now().Add(2*time.Second)
 for rr.ahead.Load()!=0&&time.Now().Before(until){time.Sleep(time.Millisecond)}
 if rr.ahead.Load()!=0{t.Fatal("verification read-ahead did not settle before restoring test settings")}''')
assert 'ma2375Mode' not in direct and 'ma2375Merged' not in direct
Path(sys.argv[3]).write_text(direct)
signed=Path(sys.argv[2]).read_text().replace('TestMA2379SignedBundleMemberBoundary','TestMA2385SignedBundleMemberBoundary').replace('MA2379 row','MA2385 signed')
signed=signed.replace(';ma2375Mode.Store(0)','')
signed=signed.replace('for rep:=range 5{','for rep:=range 2{').replace('for arm:=range 3{','for arm:=range 1{')
signed=signed.replace('mode:=(rep+arm)%3;ma2375Mode.Store(uint32(mode))','mode:=rep+arm')
signed=signed.replace(';marks:=ma2375Merged.Load()','')
signed=signed.replace(';g:=ma2375Merged.Load()-marks','')
signed='\n'.join(l for l in signed.split('\n') if not ('&& g==0' in l or '&& g!=0' in l))
signed=signed.replace(' plans=%d','').replace('mode,g,d.Gets','mode,d.Gets')
assert 'ma2375Mode' not in signed and 'ma2375Merged' not in signed
Path(sys.argv[4]).write_text(signed)
