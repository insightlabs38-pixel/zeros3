#!/usr/bin/env python3
import re, sys
from statistics import median
def load(path):
    s=open(path).read()
    assert '\nPASS\n' in s
    rs=[dict(re.findall(r'(\w+)=(\S+)',l)) for l in s.splitlines() if 'MA562 discovery=region' in l]
    assert [x["trial"] for x in rs]==['0','1']
    return rs
a,b=map(load,sys.argv[1:])
keys=('candidateHash','planHash','targets','encodes','changes')
assert len({tuple(x[k] for k in keys) for x in a+b})==1
print(*[(k,a[0][k]) for k in keys],sep='\t')
for field in ('cpuNS','wallNS','rankNS'):
    print(field,median(int(x[field]) for x in a),median(int(x[field]) for x in b),sep='\t')
