from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1314/src/ma1314_test.go').read_text().replace('ma1314PreviousApply','ma1317BufferedApply').replace('TestMA1314RealFrameBudget','TestMA1317ReuseProductionFrame')
legacy=(q/'ma1312/src/zeros3.go').read_text()
i=legacy.index('func (s *Store) applyHistoryPrune(')
j=legacy.index('// applyPruneFrame resolves',i)
s+='\n'+legacy[i:j].replace('func (s *Store) applyHistoryPrune(','func (s *Store) ma1317OwnedStreamApply(',1)
s=s.replace('slot := range 2','slot := range 3').replace('(pair + slot) % 2','(pair + slot) % 3')
import re
pat=r'e = copyStore\.ma1317BufferedApply\(&got, lane\.target\)\s*\} else \{\s*e = copyStore\.applyHistoryPrune\(&got, lane\.target\)'
s,n=re.subn(pat,'''e = copyStore.ma1317BufferedApply(&got, lane.target)
               } else if mode==1 {
                  e=copyStore.ma1317OwnedStreamApply(&got,lane.target)
               } else {
                  e=copyStore.applyHistoryPrune(&got, lane.target)''',s)
assert n==1,n
(p/'src/ma1317_large_test.go').write_text(s)
