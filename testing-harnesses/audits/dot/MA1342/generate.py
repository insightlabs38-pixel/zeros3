from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1340/src/ma1340_trial_linux_test.go').read_text().replace('ma1340','ma1342')
(p/'src/ma1342_trial_linux_test.go').write_text(s)
s=(q/'ma1340/src/ma1340_rank_linux_test.go').read_text().replace('ma1340','ma1342').replace('MA1340','MA1342').replace('SyncedColdSampler','IndependentColdSampler')
s=s.replace('"os"', '"os"\n"path/filepath"')
a='u := us[0]'
assert s.count(a)==1
s=s.replace(a,a+'\n fixture,err:=os.ReadFile(p.path);mustOK(t,err)')
a='r := newRawSampler(s.packSnap(), live, 0)'
assert s.count(a)==1
s=s.replace(a,'''cloneDir:=t.TempDir()
 clonePath:=filepath.Join(cloneDir,filepath.Base(p.path))
 mustOK(t,os.WriteFile(clonePath,fixture,0600))
 ptr:=p;ptr.path=clonePath
 independent:=&packState{packs:[]packInfo{ptr}}
 u.idx=0
 r:=newRawSampler(independent,live,0)''')
s=s.replace('os.Open(p.path)','os.Open(clonePath)').replace('countMA1342Resident(t, p.path)','countMA1342Resident(t, clonePath)')
s=s.replace('afterPages, _ := countMA1342Resident(t, clonePath)','afterPages, _ := countMA1342Resident(t, clonePath)\n mustOK(t,os.Remove(clonePath))')
(p/'src/ma1342_rank_linux_test.go').write_text(s)
