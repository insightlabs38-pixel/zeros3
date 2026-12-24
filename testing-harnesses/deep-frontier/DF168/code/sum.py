import json,sys,collections
# sum.py OUT.jsonl: means by mix and arm
d=collections.OrderedDict()
for l in open(sys.argv[1]):
    r=json.loads(l); d.setdefault((r['mix'],r['arm']),[]).append(r)
print(f"{'mix':8}{'arm':9}{'n':>2}{'logKB':>8}{'end':>7}{'mean':>7}{'dead':>6}{'retired':>8}{'delay d':>8}{'peak':>7}{'cpu s':>7}{'wroteMB':>8}{'packs':>6}{'rd s':>6}  kind: passes, read MB, written MB, CPU s")
for (m,a),v in sorted(d.items(),key=lambda x:x[0][0]):
    f=lambda k,s=1e3:sum(x[k] for x in v)/len(v)/s
    print(f"{m:8}{a:9}{len(v):2}{f('logical'):8.0f}{f('end'):7.0f}{f('mean'):7.0f}{f('dead_mean'):6.0f}{f('retired'):8.0f}{f('delay_days',1):8.2f}{f('peak'):7.0f}{f('cpu',1):7.1f}{f('wrote',1e6):8.1f}{f('packs',1):6.1f}{f('read_cpu',1):6.2f}  "+"; ".join(f"{k} {x[0]:.0f}, {x[1]:.1f}, {x[2]:.1f}, {x[3]:.1f}" for k,x in sorted(v[0]['kinds'].items())))
