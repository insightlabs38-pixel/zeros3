from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1202/src/zeros3.go').read_text().replace('ma1202','ma1210')
a='func (p *remotePlan) flush() {'
assert s.count(a)==1 and s.count('m.plan.flush()')==1
s=s.replace(a,'func (p *remotePlan) flush(whole bool) {',1)
s=s.replace('mode!=0&&len(p.ranges)>1&&ma1210Flush(p.ranges,mode)','mode!=0&&len(p.ranges)>1&&(mode!=3||whole)&&ma1210Flush(p.ranges,mode)',1)
s=s.replace('m.plan.flush()','m.plan.flush(m.rng.start==0&&m.rng.end+1==m.m.man.TotalLength)',1)
(p/'src/zeros3.go').write_text(s)
