from pathlib import Path
import re
from subprocess import run
p=Path(__file__).resolve().parent
r=p.parent
f=p/'src'/'zeros3.go'
f.write_bytes((r/'ma1106/src/zeros3.go').read_bytes())
patch=re.split(r'(?m)(?=^@@ )',(r/'ma1112/sst-typed-serving-cache.patch').read_text())
assert 'rgProducerSource' in patch[1]
run(['patch','--batch','--fuzz=0','-p1','-d',str(p/'src')],input=patch[0]+''.join(patch[2:]),text=True,check=True)
s=f.read_text()
for name,bit,cond in [
 ('repSCParquetRangePlan',1,'if rc := c.env.Cache; rc != nil && !c.env.noVerify {'),
 ('repSCSSTReadPlan',2,'if cache := c.env.Cache; cache != nil && !c.env.noVerify {')
]:
 a=s.index('func '+name+'(')
 b=s.index('\n}',a)+2
 q=s[a:b]
 assert q.count(cond)==1
 q=q.replace(cond,cond[:-2]+f'&&ma1113Mode.Load()&{bit}!=0 {{',1)
 s=s[:a]+q+s[b:]
f.write_text(s)
