from pathlib import Path
import collections,re,statistics,sys
m=collections.defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
    if ' lane=' not in l:continue
    d=dict(re.findall(r"(\w+)=([\w-]+)",l))
    m[d['lane'],int(d['mode'])][int(d['pair'])]=(int(d['alloc']),int(d['wall']))
for lane in ('production','wide-key-control'):
    a=[[m[lane,mode][i] for i in range(4)] for mode in range(4)]
    med=[statistics.median(v[0] for v in x) for x in a]
    print(lane, 'alloc medians',med)
    if med[3]>.96*min(med[1],med[2]):raise SystemExit('combined allocation gate missed')
    for mode in (1,2):
        slower=sum(a[3][i][1]>1.10*a[mode][i][1] for i in range(4))
        if slower>=3:raise SystemExit('repeatable wall regression vs single patch')
