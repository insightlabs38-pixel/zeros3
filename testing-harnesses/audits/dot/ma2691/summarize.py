import re,statistics,json,sys
from pathlib import Path
root=Path(sys.argv[1])
def arm(i,a):
 t=(root/f"p{i}-{a}.log").read_text()
 m=re.findall(r"^Benchmark\S+\s+\d+\s+([0-9.]+) ns/op.*?(\d+) B/op",t,re.M)
 assert len(m)==1,(i,a,m)
 return (float(m[0][0]),int(m[0][1]))
samples=[dict(i=i,stock=arm(i,"stock"),candidate=arm(i,"one-pass")) for i in range(9)]
ratios=[d['candidate'][0]/d['stock'][0] for d in samples]
print(json.dumps(dict(samples=samples,ratio_median=statistics.median(ratios),candidate_wins=sum(x<1 for x in ratios)),indent=2))
