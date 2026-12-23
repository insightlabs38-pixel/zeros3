import json,sys,collections
# sum.py OUT.jsonl: end rows by family and arm (KB = 10^3 allocated)
d=collections.OrderedDict(); w=collections.Counter(); n=collections.Counter()
for l in open(sys.argv[1]):
    r=json.loads(l); k=(r['fam'],r['arm'])
    if r['step']!='end': w[k]+=r['wrote']; continue
    n[k]+=1; e=d.setdefault(k,collections.defaultdict(list))
    for x in('store','packs','sets','setw','mean','maint_cpu','read_cpu'): e[x].append(r[x])
    e['sizes']=r['sizes']
m=lambda v:sum(v)/len(v)
print(f"{'family':15}{'arm':7}{'packs':>7}{'sets':>7}{'ovh':>6}{'total':>7}{'mean':>7}{'wrote':>7}{'setwr':>7}{'cpu s':>7}{'rd s':>6}  pack sizes KiB")
for k,e in d.items():
    p,s=m(e['packs']),m(e['sets']); print(f"{k[0]:15}{k[1]:7}{p/1e3:7.0f}{s/1e3:7.0f}{s/max(p,1):6.2f}{(m(e['store'])+s)/1e3:7.0f}{m(e['mean'])/1e3:7.0f}{w[k]/n[k]/1e3:7.0f}{m(e['setw'])/1e3:7.0f}{m(e['maint_cpu']):7.1f}{m(e['read_cpu']):6.2f}  {' '.join(map(str,e['sizes']))}")
