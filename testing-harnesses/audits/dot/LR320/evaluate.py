import csv,collections,sys
path=sys.argv[1]
g=collections.defaultdict(dict)
for r in csv.DictReader(open(path),delimiter='\t'):
    g[(r['pin'],r['family'],r['disk'])][r['arm']]=r
print('pin\tfamily\tdisk\ttrigger\tmin_aa_bytes\tmax_aa_bytes\tcandidate_bytes\tmin_aa_writes\tcandidate_writes\tbudget_gate')
for (pin,fam,disk),v in sorted(g.items()):
    def num(a,k):return int(v[a][k])
    def traffic(a):return num(a,'proofBytes')+num(a,'warmBytes')
    b=[traffic('base'),traffic('alias')];c=traffic('candidate')
    wb=min(num(a,'writes') for a in ('base','alias'));wc=num('candidate','writes')
    trigger=v['candidate']['active']=='true'
    print(pin,fam,disk,trigger,min(b),max(b),c,wb,wc,(not trigger or wc*100<=wb*75) and c*100<=max(b)*102,sep='\t')
