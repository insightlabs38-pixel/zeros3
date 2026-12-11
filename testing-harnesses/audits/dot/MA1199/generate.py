from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=p.read_text()
x='func (p *remotePlan) flush() {'
assert s.count(x)==1
p.write_text(s.replace(x,x+'\n if ma1199Watching.Load(){ma1199Observe(p.ranges)}'))
