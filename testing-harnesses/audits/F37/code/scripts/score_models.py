#!/usr/bin/env python3
"""Scores H1 and H4 to H7 (FROZEN.md) from the scored JSON lines in DIR."""
import json, sys, os, collections, gzip
D = sys.argv[1]
def rows(f):
    p = os.path.join(D, f)
    return [json.loads(l) for l in open(p)] if os.path.exists(p) else []
v = {}
# H4: sizeaware-rs2 vs best replication arm per class, budget 0.25, offload 0
fail = [r for r in rows('fail.jsonl') if r['offload'] == 0 and r['budget'] == 0.25]
static = rows('static.jsonl')
for st in sorted({r['store'] for r in fail}):
    def p(arm, cls):
        x = [r['p_any_root_lost'] for r in fail if r['store'] == st and r['arm'] == arm and r['class'] == cls]
        return x[0] if x else None
    out = {}
    for cls in ('single', 'multi2'):
        rep = min(p(a, cls) for a in ('rep-age', 'rep-fanout', 'rep-live') if p(a, cls) is not None)
        out[cls] = {'sizeaware-rs2': p('sizeaware-rs2', cls), 'best_rep': rep, 'gap': rep - p('sizeaware-rs2', cls)}
    v[f'H4 {st}'] = out
# largest pack share per store (from the final inventory)
for st in ('redis', 'curl', 'syn'):
    inv = sorted(os.listdir(f'/home/user/data/ho-{st}/inv'))[-1]
    d = json.load(gzip.open(f'/home/user/data/ho-{st}/inv/{inv}'))
    sizes = [pk['size'] for pk in d['packs']]
    v[f'largest pack share ho-{st}'] = max(sizes) / sum(sizes)
    v[f'packs ho-{st}'] = len(sizes)
    v[f'pack bytes ho-{st}'] = sum(sizes)
# H5: physical agreement
ph = rows('phys.jsonl')
agree = [(r['predicted_unrecovered_bytes'] == 0) == (r['rebuilt_differ'] == 0) and (r['predicted_unrecovered_bytes'] == 0) == r['pin_deep_verify_ok'] for r in ph]
v['H5 cases'] = len(ph); v['H5 agree'] = sum(agree)
v['H5 recovered cases'] = sum(1 for r in ph if r['predicted_unrecovered_bytes'] == 0)
# H6: lifecycle
life = rows('life.jsonl')
for st in sorted({r['store'] for r in life}):
    g = {r['policy']: r for r in life if r['store'] == st}
    v[f'H6 {st}'] = {'pack_eager_over_rep_pack': g['rs2x8-pack-eager']['io_per_final_byte'] / g['rep-pack']['io_per_final_byte'],
                     'chunk_lazy_saving_vs_pack_eager': 1 - g['rs2x8-chunk-lazy']['io_per_final_byte'] / g['rs2x8-pack-eager']['io_per_final_byte'],
                     'chunk_lazy_pinned_dead_frac': g['rs2x8-chunk-lazy']['pinned_dead_bytes'] / g['rs2x8-chunk-lazy']['final_bytes']}
# H7: second domain vs best local at budget 0.5
mc = rows('mc.jsonl')
for st in sorted({r['store'] for r in mc}):
    for risk in ('low', 'mid', 'high'):
        g = [r for r in mc if r['store'] == st and r['risk'] == risk]
        none = [r for r in g if r['arm'] == 'none'][0]['lost_logical_per_year']
        dom = [r for r in g if r['arm'] == 'domain-xor'][0]['lost_logical_per_year']
        loc = min(r['lost_logical_per_year'] for r in g if r['budget'] == 0.5 and r['arm'] not in ('none', 'domain-xor'))
        v[f'H7 {st} {risk}'] = {'none': none, 'best_local_0.5': loc, 'domain': dom,
                                'cut_local': none / loc if loc else float('inf'), 'cut_domain': none / dom if dom else float('inf')}
# H1: CLI sweep
sw = rows('cli-sweep.jsonl')
by = collections.defaultdict(lambda: collections.Counter())
for r in sw:
    ok = r['repair_rc'] == 0 and bool(r['post_repair_ok']) and r['pin_deep_verify_ok'] is not False
    if r['bin'] == 'zeros3-p1':
        ok = ok and r['pin_deep_verify_ok'] is True
    by[(r['store'], r['bin'])][ok] += 1
v['H1'] = {f'{k[0]} {k[1]}': dict(c) for k, c in by.items()}
print(json.dumps(v, indent=1, default=str))
