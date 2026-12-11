from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
b=(q/'ma1315/src/zeros3.go').read_text()
s=b
a=s.index('func (s *Store) planHistoryRemoval(')
z=s.index('// histPending',a)
old=s[a:z]
trial=(q/'ma1323/src/ma1323_trial_test.go').read_text()
i=trial.index('func (s *Store) ma1323PlanHistoryRemoval(')
trial=trial[i:].replace('ma1323PlanHistoryRemoval','planHistoryRemoval').replace('ma1323FindAndSplit','historyFindAndSplitPrune').replace('ma1323SplitRows','historySplitPruneRows')
s=s[:a]+trial+'\n'+s[z:]
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1323/src/ma1323_test.go').read_text()
t=t.replace('s.planHistoryRemoval(', 's.ma1327LegacyPlanHistoryRemoval(').replace('s.ma1323PlanHistoryRemoval(','s.planHistoryRemoval(')
t=t.replace('TestMA1323ProjectKept','TestMA1327ProjectedPreparation')
t+='\n'+old.replace('func (s *Store) planHistoryRemoval(', 'func (s *Store) ma1327LegacyPlanHistoryRemoval(',1)
(p/'src/ma1327_test.go').write_text(t)
