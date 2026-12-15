from pathlib import Path
import re,sys
d=[]
for line in Path(sys.argv[1]).read_text().splitlines():
    m=re.search(r'f=(\d+) budget=(\d+) candidates=(\d+) source=(\d+) stage=(\d+) stock=(\d+) exact=(\d+) stageexact=(\d+) stageused=(\d+)',line)
    if m:
        d.append(tuple(map(int,m.groups())))
assert len(d)==44
print('cases',len(d),'source-only wins',sum(x[6]>x[5] for x in d),
      'equal-stage wins',sum(x[7]>x[5] for x in d))
print('fixture budget candidates source stage stock source-only stage-exact stage-used')
for x in d:
    if x[7]>x[5]:print(*x)
