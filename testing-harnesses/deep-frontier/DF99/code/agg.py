# agg.py final-ab.jsonl: medians per (data, rtt, step) for base, cand and the A/A copy (aa).
import json, collections, statistics, sys
d = collections.defaultdict(list)
for l in open(sys.argv[1]):
    try: x = json.loads(l)
    except Exception: continue
    if 'label' not in x: continue
    rep, data, rtt, b, step = x['label'].split('-')
    d[(data, rtt, step, b)].append(x)
med = lambda xs, f: statistics.median([f(x) for x in xs])
print(f"{'data':6}{'rtt':6}{'step':11}{'base s':>9}{'cand s':>9}{'cand/base':>10}{'aa/cand':>8}{'B cpu b/c':>12}{'B up MB b/c':>16}{'req b/c':>11}{'cli MB b/c':>12}")
for data in ('gdev', 'ghold', 'py'):
    for rtt in ('0ms', '20ms', '50ms'):
        for step in ('fresh', 'freshrerun', 'update', 'rerun'):
            b, c, a = d[(data, rtt, step, 'base')], d[(data, rtt, step, 'cand')], d[(data, rtt, step, 'aa')]
            if not b or not c: continue
            bw, cw = med(b, lambda x: x['wall_s']), med(c, lambda x: x['wall_s'])
            aa = f"{med(a, lambda x: x['wall_s']) / cw:8.2f}" if a else f"{'-':>8}"
            print(f"{data:6}{rtt:6}{step:11}{bw:9.2f}{cw:9.2f}{cw / bw:10.2f}{aa}"
                  f"{med(b, lambda x: x['srvB_cpu_s']):6.2f}/{med(c, lambda x: x['srvB_cpu_s']):<5.2f}"
                  f"{med(b, lambda x: x['pb']['up_b']) / 1e6:8.2f}/{med(c, lambda x: x['pb']['up_b']) / 1e6:<7.2f}"
                  f"{med(b, lambda x: x['pa']['req'] + x['pb']['req']):5.0f}/{med(c, lambda x: x['pa']['req'] + x['pb']['req']):<5.0f}"
                  f"{med(b, lambda x: x['client_rss_kb']) / 1024:6.1f}/{med(c, lambda x: x['client_rss_kb']) / 1024:<5.1f}")
