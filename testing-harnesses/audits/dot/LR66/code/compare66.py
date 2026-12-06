from pathlib import Path
from collections import defaultdict
import re,sys
root=Path(sys.argv[1])
def parse(f):
    s=f.read_text()
    assert '\nPASS\n' in s,f
    b,r={},{}
    for l in s.splitlines():
        for signal,d in [('basis66',b),('route66',r)]:
            if signal not in l: continue
            a=l.split(signal,1)[1].replace('\\t','\t').lstrip('\t').split('\t')
            i,*rest=a
            assert int(i) not in d,(f,l)
            d[int(i)]=rest
    assert b
    assert not r or b.keys()==r.keys(),f
    return b,r
print('group\tquota_MiB\tphase\tmode\tqueries\tbasis_differences\troute_differences\tbasis_difference_without_route_change\tbasis_reads_stock\tbasis_reads_mode\tbasis_bytes_stock\tbasis_bytes_mode')
for f in sorted(root.glob('*.log')):
    m=re.fullmatch(r'(go-amd64|go-arm64|all|stock)-(\d+)-(pressure|steady|churn|cold)-(.+)-(\d+).log',f.name)
    assert m,f
    g,q,phase,mode,repetition=m.groups()
    b,r=parse(f)
    a,ar=parse(root/f'{g}-{q}-{phase}-stock-{repetition}.log')
    assert a.keys()==b.keys() and all(a[i][:3]==b[i][:3] for i in a)
    bd=[i for i in a if a[i][3:]!=b[i][3:]]
    rd=[i for i in a if ar and ar[i]!=r[i]]
    print('\t'.join(map(str,[g,q,phase,mode,len(a),len(bd),len(rd) if ar else 'NA',len(set(bd)-set(rd)) if ar else 'NA',sum(int(a[i][3]) for i in a),sum(int(b[i][3]) for i in b),sum(int(a[i][4]) for i in a),sum(int(b[i][4]) for i in b)])))
