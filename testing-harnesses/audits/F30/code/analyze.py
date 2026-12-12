#!/usr/bin/env python3
"""F30 scoring, written from the frozen rules (FROZEN.md). Usage:
analyze.py block <block_*.jsonl> | policy <policy_dev.jsonl> <policy_confirm.jsonl> <block_dev.jsonl>
| crash <crash_*.jsonl> | fs <fs_*.jsonl>"""
import json, sys, math, collections, statistics as st

def rows(p): return [json.loads(l) for l in open(p) if l.strip()]
def gm(xs): return math.exp(sum(math.log(x) for x in xs) / len(xs))

def block(p):
    g = collections.defaultdict(list)
    for r in rows(p): g[(r['Workload'], r['Variant'])].append(r)
    print("workload variant n wa dev/flush meta/flush cpu_us/flush(med,AAspread) flush_p50 read_p50(med,AAspread) recs/read open_us openB residentB ok AA_bytes_rel")
    for (w, v), rs in sorted(g.items()):
        f = lambda k: [r[k] for r in rs]
        db = f('DevBytes'); aa = (max(db) - min(db)) / max(1, min(db))
        cpu, rd = f('CPUusPerFlush'), f('ReadP50us')
        print(f"{w} {v} {len(rs)} {st.median(f('WriteAmp')):.2f} {st.median(f('DevBytesPerFlush')):.0f} {st.median(f('MetaBytesPerFlush')):.0f} "
              f"{st.median(cpu):.0f},{max(cpu)-min(cpu):.0f} {st.median(f('FlushP50us')):.0f} {st.median(rd):.1f},{max(rd)-min(rd):.1f} "
              f"{st.median(f('ReadRecsPerRead')):.2f} {st.median(f('OpenUs')):.0f} {st.median(f('OpenBytes')):.0f} {st.median(f('ResidentLogBytes')):.0f} "
              f"{all(f('DigestOK'))} {aa:.2e}")

def policy(dev, conf, blockdev):
    d = rows(dev)
    vs = sorted(d[0]['full_wa'])
    # frozen: single best fixed = lowest dev geomean WA among variants whose dev geomean
    # read p50 (block dev set) is <= 1.5x the fastest variant's
    g = collections.defaultdict(list)
    for r in rows(blockdev): g[r['Variant']].append(max(r['ReadP50us'], 1e-3))
    grd = {v: gm(x) for v, x in g.items()}
    fast = min(grd.values())
    legal = [v for v in vs if grd[v] <= 1.5 * fast]
    gwa = {v: gm([max(r['full_wa'][v], 1e-9) for r in d]) for v in vs}
    fixed = min(legal, key=lambda v: gwa[v])
    print("dev geomean WA:", {v: round(x, 3) for v, x in gwa.items()})
    print("dev geomean read p50 us:", {v: round(x, 1) for v, x in grd.items()}, "legal:", legal, "-> fixed", fixed)
    c = rows(conf)
    pk = gm([r['picked_wa'] for r in c]); fx = gm([r['full_wa'][fixed] for r in c])
    be = gm([r['best_wa'] for r in c]); de = gm([r['default_wa'] for r in c])
    for r in c:
        print(f"  {r['workload']}: picked {r['picked']} {r['picked_wa']:.2f} | best {r['best_fixed']} {r['best_wa']:.2f} | fixed {r['full_wa'][fixed]:.2f} | default {r['default_wa']:.2f} | digests {r['all_digests_ok']}")
    print(f"confirm geomean WA: chooser {pk:.3f} fixed({fixed}) {fx:.3f} hindsight {be:.3f} default {de:.3f}; chooser/fixed {pk/fx:.3f} (H3 needs <= 0.9)")

def crash(p):
    c = collections.Counter()
    for r in rows(p):
        a = r['case'].split('/'); c[(a[0], a[1], r['class'] or 'wrong-state')] += 1
    for k in sorted(c): print(*k, c[k])

def fs(p):
    g = collections.defaultdict(list)
    for r in rows(p): g[(r['Workload'], r['Variant'])].append(r)
    for (w, v), rs in sorted(g.items()):
        f = lambda k: [r[k] for r in rs]
        print(w, v, rs[0]['Ops'], rs[0]['Syncs'], f"{st.median(f('DevBytesPerSync')):.0f} {st.median(f('MetaBytesPerSync')):.0f}",
              rs[0]['RootsPublished'], st.median(f('Barriers')), f"{st.median(f('SyncP50us')):.0f} {st.median(f('SyncP99us')):.0f}",
              rs[0]['ModeledJournalB'], all(f('DumpOK')))

if __name__ == '__main__':
    k = sys.argv[1]
    {'block': lambda: block(sys.argv[2]), 'policy': lambda: policy(sys.argv[2], sys.argv[3], sys.argv[4]),
     'crash': lambda: crash(sys.argv[2]), 'fs': lambda: fs(sys.argv[2])}[k]()
