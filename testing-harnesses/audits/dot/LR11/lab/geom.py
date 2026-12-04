import csv
from collections import defaultdict
out=csv.writer(__import__('sys').stdout,delimiter='\t',lineterminator='\n')
groups=defaultdict(dict)
families={}
for s in open('geometry.log'):
    if not s.startswith('LR11,'):
        continue
    _, lane, token, shaped, rep, mode, ops, cap, gets, size, *_=s.split(',')
    if token not in families:
        families[token]=['go-1','kube-1','python-1'][len(families)]
    arms=groups[families[token],lane,int(cap)//1024]
    key=int(rep),int(mode)
    assert key not in arms
    arms[key]=(int(ops),int(gets),int(size))
assert len(groups)==48
out.writerow('family lane KiB ops stock_gets soft_gets stock_bytes soft_bytes work_delta_pct'.split())
for k, arms in groups.items():
    for mode in range(2):
        m=mode*3
        assert arms[0,m]==arms[1,m]
    n,g0,b0=arms[0,0]
    n1,g1,b1=arms[0,3]
    assert n==n1
    work=lambda g,b:g*.0009+b/(96<<20)
    out.writerow([*k,n,g0,g1,b0,b1,round((work(g1,b1)/work(g0,b0)-1)*100,2)])
