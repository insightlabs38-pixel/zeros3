import json,sys,collections
# sum.py OUT.jsonl [BASEARM]: end rows by family and arm
rows=[json.loads(l) for l in open(sys.argv[1])]; d=collections.OrderedDict()
for r in rows:
    k=(r['fam'],r['arm']); e=d.setdefault(k,collections.defaultdict(list))
    if r['step']=='end':
        for x in('store','packs','mean','logical','maint_cpu','read_cpu'): e[x].append(r[x])
        e['src'].append(e.pop('_src',0)); e['wrote'].append(e.pop('_wrote',0)); e['probe'].append(e.pop('_p',0)); e['rchar'].append(e.pop('_r',0)); e['pw'].append(e.pop('_pw',0)); e['idle'].append(e.pop('_i',0))
    else:
        for a,b in(('_wrote','wrote'),('_src','src'),('_p','probe'),('_r','rchar'),('_pw','pw')): e[a]=(e.get(a) or 0)+r[b]
        if r['step']=='idle': e['_i']=r['wrote']
print(f"{'family':16}{'arm':8}{'logKB':>8}{'packKB':>8}{'store':>8}{'mean':>8}{'cpu s':>7}{'wroteKB':>9}{'packs w':>8}{'readMB':>8}{'read cpu ms':>12}{'idle w':>7}")
m=lambda v:sum(v)/len(v)
for (f,a),e in d.items():
    if 'store' in e: print(f"{f:16}{a:8}{m(e['logical'])/1e3:8.0f}{m(e['packs'])/1e3:8.0f}{m(e['store'])/1e3:8.0f}{m(e['mean'])/1e3:8.0f}{m(e['maint_cpu']):7.2f}{m(e['wrote'])/1e3:9.0f}{m(e['pw']):8.1f}{m(e['rchar'])/1e6:8.0f}{1e3*m(e['read_cpu']):12.0f}{m(e['idle']):7.0f}")
