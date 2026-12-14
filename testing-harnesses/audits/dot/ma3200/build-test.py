from pathlib import Path
import subprocess,sys
a,b,c=map(Path,sys.argv[1:]);p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3199/build-test.py'),str(a),str(b),str(c)],check=True)
s=c.read_text()
s=s.replace('TestMA3199PackedAllWarmGraphs','TestMA3200SharedPresenceHints').replace('MA3199_RESULT','MA3200_RESULT').replace('MA3199 exact shadow graphs=54','MA3200 exact shadow graphs=54')
assert s.count('if arm==1{')==2
s=s.replace('if arm==1{','if arm!=0{')
s=s.replace('ma3197Shadow.Store(idx)','ma3197Shadow.Store(idx)\n    ma3200RouteHints.Store(arm==2)')
s=s.replace('if arm==1&&used==0','if arm!=0&&used==0')
s=s.replace('ma3197ShadowHits.Store(0)','ma3197ShadowHits.Store(0)\n    ma3200PresenceHits.Store(0);ma3200BaseJobs.Store(0)')
s=s.replace('packed_hits=%d alloc=', 'packed_hits=%d hint_hits=%d base_jobs=%d alloc=').replace('scope,round,arm,used,m1.TotalAlloc','scope,round,arm,used,ma3200PresenceHits.Load(),ma3200BaseJobs.Load(),m1.TotalAlloc')
s=s.replace('ma3197Shadow.Store(nil)\n    for _,x','ma3197Shadow.Store(nil)\n    ma3200RouteHints.Store(false)\n    for _,x')
s=s.replace('if arm!=0&&used==0{t.Fatal("no real packed gets")}','if arm!=0&&used==0{t.Fatal("no real packed gets")}\n    if arm==2&&ma3200PresenceHits.Load()==0{t.Fatal("no packed presence checks exercised")}')
c.write_text(s)
