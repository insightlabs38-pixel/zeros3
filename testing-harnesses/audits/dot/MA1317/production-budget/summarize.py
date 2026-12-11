import collections, re, statistics, sys
from pathlib import Path
data=collections.defaultdict(dict)
for line in Path(sys.argv[1]).read_text().splitlines():
    if ' lane=' not in line:
        continue
    d=dict(re.findall(r"(\w+)=([\w-]+)",line))
    data[int(d['mode'])][int(d['pair'])]={k:int(d[k]) for k in ('wall','alloc','mallocs','heap_delta')}
assert {m:len(p) for m,p in data.items()} == {0:6,1:6,2:6}
names=('prebuilt owned','streamed owned','streamed borrowed')
for mode,name in enumerate(names):
    d=data[mode]
    print(name, 'median_ns',statistics.median(d[i]['wall'] for i in range(4)),
        'median_alloc',statistics.median(d[i]['alloc'] for i in range(4)),
        'first_frame_heap',[d[i]['heap_delta'] for i in (4,5)])
for a in (0,1):
    print(names[2], 'vs', names[a], *(sum(data[2][i][k]<data[a][i][k] for i in range(4)) for k in ('wall','alloc')))
