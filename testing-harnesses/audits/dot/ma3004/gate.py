import json,re,statistics,sys
from pathlib import Path
p=Path(sys.argv[1])
s=p.read_text()
assert 'MA3001 complete get=2880 queries=120' in s and '\nPASS\n' in s
rows={}
for line in s.splitlines():
 if 'MA3001 lane=' not in line:continue
 d=dict(re.findall(r'(\w+)=(\w+)',line))
 k=d['lane'],int(d['pair']),int(d['arm'])
 assert k not in rows
 rows[k]={m:int(d[m]) for m in ('batchcpu','getp95')}
assert len(rows)==60
out={}
for lane in ('clustered','interleaved'):
 def ratios(key,arm):return [rows[lane,pair,arm][key]/rows[lane,pair,0][key] for pair in range(10)]
 cpu=statistics.median(ratios('batchcpu',1)); p95=statistics.median(ratios('getp95',1)); placebo=statistics.median(ratios('getp95',2))
 strong=sum(x<=0.90 for x in ratios('getp95',1))
 out[lane]={'cpu':cpu,'p95':p95,'placebo_p95':placebo,'paired_tail_at_least_10pct_lower':strong}
noisy=any(not 0.8<=a['placebo_p95']<=1.2 for a in out.values())
passes=all(a['cpu']<=.90 and a['p95']<=1.05 for a in out.values()) and (not noisy or all(a['paired_tail_at_least_10pct_lower']>=6 for a in out.values()))
print(json.dumps({'passed':passes,'noisy':noisy,'lanes':out},indent=2))
sys.exit(not passes)
