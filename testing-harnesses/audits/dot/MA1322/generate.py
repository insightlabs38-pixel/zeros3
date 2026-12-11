from pathlib import Path
import re
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
def section(a,b): return s[s.index(a):s.index(b,s.index(a))]
def swap(s,a,b):
 assert s.count(a)==1,a
 return s.replace(a,b)
j=section('func (j *Journal) appendFramesWith(', '// advanceWatermark moves')
j=swap(j,'appendFramesWith(recs []journalFrameIn, commit txnCommitFunc)','ma1322AppendFrames(recs []journalFrameIn, commit txnCommitFunc, scratch *[]byte)')
j=swap(j,'} else {\n\t\tframes = make([]byte, head, total+head+foot)\n\t}',
'''} else if j.group == nil && commit == nil && total <= 512<<10 {
    if cap(*scratch) < total {
      *scratch = make([]byte,0,total)
    }
    frames = (*scratch)[:0]
 } else {
    frames = make([]byte, head, total+head+foot)
 }''')
c=section('func (s *Store) commitPruneFrame(', '// pruneHistoryStore')
c=swap(c,'commitPruneFrame(res *HistoryPruneResult, p journalPruneHistoryPayload, payload []byte)','ma1322CommitPruneFrame(res *HistoryPruneResult, p journalPruneHistoryPayload, payload []byte, scratch *[]byte)')
c=swap(c,'if _, err := s.appendMutationFrameLocked(recordTypePruneHistory, payload); err != nil {',
'''_, err = func()(uint64,error) {
 s.mu.Unlock()
 defer s.mu.Lock()
 return s.journal.ma1322AppendFrames([]journalFrameIn{{recType:recordTypePruneHistory,payload:payload}},nil,scratch)
 }()
 if err != nil {''')
a=section('func (s *Store) applyHistoryPrune(', '// applyPruneFrame resolves')
a=swap(a,'func (s *Store) applyHistoryPrune(', 'func (s *Store) ma1322Apply(')
a=swap(a,'started := false','started := false\n var scratch []byte')
a=swap(a,'s.applyPruneFrame(res, p, payload)','s.submitSerialMutation(func()error{return s.ma1322CommitPruneFrame(res,p,payload,&scratch)})')
(p/'src/ma1322_trial_test.go').write_text('package main\nimport("errors";"fmt";"encoding/binary";"hash/crc32";"math";"syscall")\n'+j+c+a)
x=(p.parent/'ma1314/src/ma1314_test.go').read_text()
i=x.index('func (s *Store) ma1314PreviousApply(')
k=x.index('func TestMA1314RealFrameBudget',i)
x=x[:i]+x[k:]
x=x.replace('TestMA1314RealFrameBudget','TestMA1322JournalScratch').replace('copyStore.ma1314PreviousApply','copyStore.applyHistoryPrune')
x,n=re.subn(r'(\} else \{\s*e = copyStore\.)applyHistoryPrune',r'\1ma1322Apply',x)
assert n==1
x=x.replace('{"production", 768, 46, pruneFrameTargetBytes},','{"production", 768, 46, pruneFrameTargetBytes},\n        {"ordinary-short", 192, 4, pruneFrameTargetBytes},')
(p/'src/ma1322_test.go').write_text(x)
