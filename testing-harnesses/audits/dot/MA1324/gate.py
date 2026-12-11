import collections,re,statistics,sys
from pathlib import Path
r=collections.defaultdict(list)
for line in Path(sys.argv[1]).read_text().splitlines():
    if 'MA1323 lane=' in line:
        d=dict(re.findall(r'(\w+)=([\w-]+)',line))
        r[d['lane'],int(d['mode'])].append(int(d['alloc']))
good=0
for lane in ('wide-narrow-history','deep-retain-one','deep-retain-majority'):
    assert len(r[lane,0])==len(r[lane,1])==7
    ratio=statistics.median(r[lane,1])/statistics.median(r[lane,0])
    print(lane,'alloc ratio',ratio)
    good+=ratio<=.92
if good<2:
    raise SystemExit('projection qualification not selected: fewer than two meaningful lanes')
