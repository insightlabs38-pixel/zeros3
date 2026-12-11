from pathlib import Path
import re
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
def section(a,b): return s[s.index(a):s.index(b,s.index(a))]
def swap(s,a,b):
 assert s.count(a)==1,a
 return s.replace(a,b)
c=section('func (s *Store) commitPruneFrame(', '// pruneHistoryStore')
c=swap(c,'commitPruneFrame(', 'ma1324CommitPruneFrame(')
c=swap(c,'s.planHistoryRemoval(p)','s.ma1323PlanHistoryRemoval(p)')
a=section('func (s *Store) applyHistoryPrune(', '// applyPruneFrame resolves')
a=swap(a,'func (s *Store) applyHistoryPrune(', 'func (s *Store) ma1324Apply(')
a=swap(a,'s.applyPruneFrame(res, p, payload)','s.submitSerialMutation(func() error {return s.ma1324CommitPruneFrame(res,p,payload)})')
(p/'src/ma1324_trial_test.go').write_text('package main\nimport "fmt"\n'+c+a)
x=(p.parent/'ma1314/src/ma1314_test.go').read_text()
i=x.index('func (s *Store) ma1314PreviousApply(')
k=x.index('func TestMA1314RealFrameBudget',i)
x=x[:i]+x[k:]
x=x.replace('TestMA1314RealFrameBudget','TestMA1324DurableProjection').replace('copyStore.ma1314PreviousApply','copyStore.applyHistoryPrune')
x,n=re.subn(r'(\} else \{\s*e = copyStore\.)applyHistoryPrune',r'\1ma1324Apply',x)
assert n==1
x=x.replace('{"production", 768, 46, pruneFrameTargetBytes},','{"production", 768, 46, pruneFrameTargetBytes},\n        {"wide-key-control", 1536, 4, pruneFrameTargetBytes},')
(p/'src/ma1324_test.go').write_text(x)
