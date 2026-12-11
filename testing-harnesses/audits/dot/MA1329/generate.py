from pathlib import Path
import re
p=Path(__file__).resolve().parent
q=p.parent
base=(p/'src/zeros3.go').read_text()
typed=(q/'ma1326/src/zeros3.go').read_text()
retained=(q/'ma1327/src/zeros3.go').read_text()
def section(s,a,b):
 i=s.index(a)
 return s[i:s.index(b,i)]
def swap(s,a,b):
 assert s.count(a)==1,a
 return s.replace(a,b)
project=section(retained,'func (s *Store) planHistoryRemoval(','// histPending')
project=project.replace('planHistoryRemoval(', 'ma1329ProjectedRemoval(',1)
helpers=section(typed,'func walkPruneFrameEntries(','// ApplyHistoryPrune durably')
wire=section(typed,'func validatePruneHistoryEntries(','// removeHistoryLocked')
assert 'func resolveGeneratedPruneFrame(' in wire
for a,b in (('walkPruneFrameEntries','ma1329WalkEntries'),('visitPruneFramesBorrowed','ma1329VisitBorrowed'),('visitPruneFrames','ma1329VisitOwned'),('validatePruneHistoryEntries','ma1329ValidateEntries'),('resolveGeneratedPruneFrame','ma1329ResolveGenerated')):
 helpers=helpers.replace(a,b)
 wire=wire.replace(a,b)
a=section(base,'func (s *Store) applyHistoryPrune(', '// applyPruneFrame resolves').replace('func (s *Store) applyHistoryPrune(', 'func (s *Store) ma1329BufferedProjected(',1)
a=swap(a,'s.applyPruneFrame(res, p, payload)','s.submitSerialMutation(func()error{return s.ma1329Commit(res,p,payload,true)})')
c=section(base,'func (s *Store) commitPruneFrame(','// pruneHistoryStore')
c=swap(c,'commitPruneFrame(res *HistoryPruneResult, p journalPruneHistoryPayload, payload []byte)','ma1329Commit(res *HistoryPruneResult, p journalPruneHistoryPayload, payload []byte, project bool)')
c=swap(c,'apply, removed, err := s.planHistoryRemoval(p)','prepare:=s.planHistoryRemoval; if project {prepare=s.ma1329ProjectedRemoval}; apply,removed,err:=prepare(p)')
z=section(typed,'func (s *Store) applyHistoryPrune(','// applyPruneFrame resolves')
z=swap(z,'func (s *Store) applyHistoryPrune(res *HistoryPruneResult, frameTarget int)','func (s *Store) ma1329Typed(res *HistoryPruneResult, frameTarget int,project bool)')
prior=z.index('\tdefer func()')
past=z.index('\n\tif len(res.Versions)',prior)
z=z[:prior]+ '\tdefer func() { s.markMemoForget(res.Versions) }()'+z[past:]
z=z.replace('visitPruneFramesBorrowed','ma1329VisitBorrowed').replace('resolveGeneratedPruneFrame','ma1329ResolveGenerated')
z=swap(z,'s.applyPruneFrame(res, p, payload)','s.submitSerialMutation(func()error{return s.ma1329Commit(res,p,payload,project)})')
(p/'src/ma1329_trial_test.go').write_text('package main\nimport("bytes";"encoding/json";"errors";"fmt";"unicode/utf8")\n'+project+helpers+wire+a+c+z)
t=(q/'ma1324/src/ma1324_test.go').read_text().replace('TestMA1324DurableProjection','TestMA1329CombinedPrune')
t=t.replace('slot := range 2','slot := range 4').replace('(pair + slot) % 2','(pair + slot) % 4')
t=swap(t,'e = copyStore.ma1324Apply(&got, lane.target)','''if mode==1 { e = copyStore.ma1329BufferedProjected(&got,lane.target) } else {e=copyStore.ma1329Typed(&got,lane.target,mode==3)}''')
(p/'src/ma1329_test.go').write_text(t)
