from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1220/src/zeros3.go').read_text().replace('ma1220','ma1225')
a='if ri := c.m[k]; ri != nil {\n  if mode:=ma1225Mode.Load();mode!=0{'
assert s.count(a)==1
s=s.replace(a,'''if ri := c.m[k]; ri != nil {
  ma1225Hits.Add(1)
  n:=len(c.order)
  ma1225Depth.Add(int64(n))
  if n>0&&c.order[n-1]==k{ma1225Tail.Add(1)}
  if n>1&&c.order[n-2]==k{ma1225Second.Add(1)}
  if mode:=ma1225Mode.Load();mode!=0{''',1)
(p/'src/zeros3.go').write_text(s)
