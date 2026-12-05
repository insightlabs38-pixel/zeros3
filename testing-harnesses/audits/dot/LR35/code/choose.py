import csv,math
from pathlib import Path
r={(a['case'],a['mode']):a for a in csv.DictReader(Path('raw/build-summary.tsv').open(),delimiter='\t')}
cases=[
 "Build/N524288/lua/Multifalse",
 "Build/N524288/nginx/Multitrue",
 "Build/N4194304/nginx/Multitrue",
]
modes=("skip","unroll","fast","b16","b128","combined")
rows=[]
for m in modes:
    ratios=[float(r[c,m]['median_ns'])/float(r[c,'stock']['median_ns']) for c in cases]
    rows.append((math.prod(ratios)**(1/len(ratios)),m,*ratios))
rows.sort()
for score,m,*rs in rows:
    print(m,round(score,4),*(round(x,4) for x in rs),sep='\t')
Path('raw/native-contender.txt').write_text(rows[0][1]+"\n")
