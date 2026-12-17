import re,glob,os,statistics as S,sys
d=sys.argv[1]; rows={}
for f in sorted(glob.glob(d+'/*.log')):
    n=os.path.basename(f)[:-4]; m=re.match(r'(base|c4|c5)-(.+)-(\d)$',n)
    if not m: continue
    v,fam,r=m.groups(); s=open(f).read()
    o=re.search(r'DF84STAGE\to-optimize\t(.*)',s); w=re.search(r'DF84STAGE\tw-optimize\t(.*)',s)
    if not o: continue
    kv=dict(x.split('=',1) for x in o.group(1).split('\t') if '=' in x)
    wk=dict(x.split('=',1) for x in w.group(1).split('\t') if '=' in x) if w else {}
    dg=re.findall(r'digest=([0-9a-f]+)',s)
    rows.setdefault((fam,v),[]).append((float(kv['cpu']),float(kv['wall']),int(kv['rss_peak_mib']),int(kv['rchar'])/1e9,float(wk.get('cpu','nan')),dg[0] if dg else '-'))
print("family\tvariant\tn\tcpu_s\twall_s\trss_mib\tread_GB\twarm_cpu_s\tdigest")
for (fam,v),xs in sorted(rows.items()):
    med=lambda i:S.median(x[i] for x in xs)
    print(f"{fam}\t{v}\t{len(xs)}\t{med(0):.1f}\t{med(1):.1f}\t{med(2):.0f}\t{med(3):.2f}\t{med(4):.2f}\t{','.join(sorted(set(x[5] for x in xs)))}")
