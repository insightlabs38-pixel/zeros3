"""Medians per consumers and arm of a bench.py file. usage: summary.py FILE.jsonl"""
import json, sys, statistics as st, collections
by = collections.defaultdict(list)
for l in open(sys.argv[1]):
    d = json.loads(l); by[(d["consumers"], d["arm"])].append(d)
print(f"{'consumers':8s} {'arm':10s} {'n':>2s} {'wall s':>7s} {'srv CPU s':>9s} {'rchar MB':>8s} {'peak RSS':>8s} {'last p50':>8s} {'first max':>9s} {'reread MB':>9s}")
for (c, a), v in sorted(by.items()):
    m = lambda f: st.median(f(x) for x in v)
    print(f"{c:8s} {a:10s} {len(v):2d} {m(lambda x: x['wall']):7.2f} {m(lambda x: x['server_cpu']):9.2f} {m(lambda x: x['rchar_MB']):8.0f} {m(lambda x: x['rss_hwm_MB']):8.0f} "
          f"{m(lambda x: sorted(y['last'] for y in x['per'])[len(x['per'])//2]):8.2f} {m(lambda x: x['first_max']):9.3f} {m(lambda x: x.get('group',{}).get('reread_bytes',0)/1e6):9.1f}")
