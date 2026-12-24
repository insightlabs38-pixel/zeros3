# Summarise s3panel import rows: allocation after ingest, after convergence and after the quiet days; maintenance CPU;
# reads from a fresh process; verify -deep. Medians of the two runs per arm, and both runs.
# usage: e2e_summary.py DIR [candidate arm, default cand]
import json, sys, glob, os, statistics as S, collections
C = sys.argv[2] if len(sys.argv) > 2 else 'cand'
for f in sorted(glob.glob(sys.argv[1] + '/*.jsonl')):
    rows = collections.defaultdict(list); ver = collections.defaultdict(list)
    for l in open(f):
        r = json.loads(l)
        arm = r['arm'].split('-')[0]
        if r.get('phase'): ver[arm].append(r['ok']); continue
        rows[arm].append(r)
    name = os.path.basename(f)[:-6]
    if not rows[C]: continue
    def m(arm, fn): v = [fn(r) for r in rows[arm]]; return S.median(v), v
    L = rows['pin'][0]['logical']
    print(f"== {name}: {rows['pin'][0]['objects']} objects, logical {L/1e6:.2f} MB; verify -deep pin {ver['pin']} cand {ver[C]}")
    for label, fn, scale in [('alloc after quiet MB', lambda r: r['quiet']['alloc']['total'], 1e6), ('alloc converged MB', lambda r: r['alloc']['total'], 1e6),
                             ('packs after quiet MB', lambda r: r['quiet']['alloc'].get('packs', 0), 1e6),
                             ('maintenance CPU s', lambda r: r['maint_cpu'] + r['quiet']['cpu'], 1), ('put CPU s', lambda r: r['put_cpu'], 1),
                             ('server peak RSS MB', lambda r: max(r['hwm'], r['reads']['hwm']), 1 << 20),
                             ('first whole reads CPU s', lambda r: r['reads']['first_whole_cpu'], 1), ('first whole p50 ms', lambda r: r['reads']['first_p50_ms'], 1),
                             ('first whole p95 ms', lambda r: r['reads']['first_p95_ms'], 1), ('warm whole reads CPU s', lambda r: r['reads']['warm_whole_cpu'], 1),
                             ('4 KiB p50 ms', lambda r: r['reads']['r4k_p50_ms'], 1), ('4 KiB p95 ms', lambda r: r['reads']['r4k_p95_ms'], 1), ('4 KiB p99 ms', lambda r: r['reads']['r4k_p99_ms'], 1),
                             ('1 MiB p50 ms', lambda r: r['reads']['r1m_p50_ms'], 1), ('1 MiB p95 ms', lambda r: r['reads']['r1m_p95_ms'], 1)]:
        pm, pv = m('pin', fn); cm, cv = m(C, fn)
        print(f"  {label:26s} pin {pm/scale:9.3f} {[round(x/scale,3) for x in pv]}  cand {cm/scale:9.3f} {[round(x/scale,3) for x in cv]}  cand/pin {cm/pm if pm else float('nan'):.3f}")
