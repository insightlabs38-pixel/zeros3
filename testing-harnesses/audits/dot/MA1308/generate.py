from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1307/src/zeros3.go').read_text()
i=s.index('func buildPruneFrames(')
j=s.index('// ApplyHistoryPrune durably',i)
original=s[i:j]
t=(p.parent/'ma1306/fixture.go.txt').read_text()
i=t.index('func ma1306Frames(')
j=t.index('func ma1306Exact(',i)
candidate=t[i:j].replace('func ma1306Frames(','func buildPruneFrames(',1)
candidate=candidate.replace('end,groups,estimate:=start,0,0','// Find the same split and count contiguous key groups.\n  end,groups,estimate:=start,0,0')
candidate=candidate.replace('ids:=make([]string,end-start)','// One backing slice for all groups in this frame, used only through Marshal.\n  ids:=make([]string,end-start)')
s=s.replace(original,candidate+'\n',1)
(p/'src/zeros3.go').write_text(s)
legacy=original.replace('buildPruneFrames','ma1308LegacyFrames',1)
t=t[:i]+legacy+'\n'+t[j:]
t=t.replace('ma1306Exact','ma1308Exact').replace('TestMA1306PruneFrameFlatIDs','TestMA1308PruneFrameFlatIDs')
t=t.replace('old,e:=buildPruneFrames(nil','old,e:=ma1308LegacyFrames(nil')
t=t.replace('want,e:=buildPruneFrames(v','want,e:=ma1308LegacyFrames(v')
t=t.replace('if mode==0{got,e=buildPruneFrames(v','if mode==0{got,e=ma1308LegacyFrames(v')
t=t.replace('ma1306Frames','buildPruneFrames')
assert t.count('ma1308LegacyFrames')==4 and 'ma1306' not in t
(p/'src/ma1308_test.go').write_text(t)
