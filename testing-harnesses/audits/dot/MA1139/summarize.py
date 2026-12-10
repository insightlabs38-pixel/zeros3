from collections import defaultdict
from pathlib import Path
from statistics import median
from sys import argv

rows=defaultdict(list)
for line in Path(argv[1]).read_text().splitlines():
    if 'extra_opens=' not in line:continue
    fields=dict(word.split('=') for word in line.split(': ',1)[1].split())
    rows[fields['cold'],int(fields['r']),fields['sparse']].append(fields)
for cold in ('false','true'):
    print('cold',cold)
    for metric in ('cpu','alloc'):
        values=[]
        for r in range(4):
            base,trial=rows[cold,r,'false'],rows[cold,r,'true']
            a=median(int(x[metric]) for x in base)
            b=median(int(x[metric]) for x in trial)
            values.append(round(b/a,3))
        print(metric,*values)
    print('verified extra opens',sorted({int(v['extra_opens']) for r in range(4) for v in rows[cold,r,'true']}))
