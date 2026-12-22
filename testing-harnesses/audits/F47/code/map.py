#!/usr/bin/env python3
"""F47 protection/closure map over one store's inventories (zeros3_f47lab_test.go output).

map.py <store-out-dir> [label]  -> one JSON line on stdout
Final inventory (highest NN): physical classes, roots, closures, fan-in, per-unit blast radius (a unit is a
pack, an authority log group, a manifest file, or a loose chunk: losing it makes a root unreadable when the
root needs a digest no other unit holds). Inventory series: pack births/deaths, bytes born, churn, ages.
Measured inventories, no model; no probabilities.
"""
import gzip, json, os, sys, statistics
from collections import defaultdict

d = sys.argv[1]
label = sys.argv[2] if len(sys.argv) > 2 else os.path.basename(d.rstrip('/'))
invd = os.path.join(d, 'inv')
names = sorted(f for f in os.listdir(invd) if f.endswith('.json.gz'))
invs = [json.load(gzip.open(os.path.join(invd, f))) for f in names]
fin = invs[-1]
D = fin['digests']

# --- physical units and where each digest lives
units = {}          # unit -> bytes
holders = defaultdict(set)
stored = {}         # digest -> stored bytes (first location)
for p in fin['packs']:
    u = ('pack', p['id'], p['tier'] + ('/remote' if p.get('remote') else ''))
    units[u] = p['size']
    for di, off, st, lg in p['recs']:
        holders[di].add(u)
        stored.setdefault(di, st)
for di in fin['loose'] or []:
    u = ('loose', str(di), 'hot')
    units[u] = 0
    holders[di].add(u)
for di, n in fin['man_files'].items():
    u = ('manfile', di, 'hot')
    units[u] = n
    holders[int(di)].add(u)
for di, seq in fin['ag_recs'].items():
    u = ('ag', seq, 'hot')
    units.setdefault(u, fin['ag_groups'].get(seq, 0))
    holders[int(di)].add(u)

roots = fin['roots']
kinds = defaultdict(int)
for r in roots:
    kinds[r['s'].split(':')[0]] += 1
fanin = defaultdict(int)
need = []
for r in roots:
    ds = set(r['c'] or []) | set(r.get('a') or []) | {r['m']}
    need.append(ds)
    for x in ds:
        fanin[x] += 1
unheld = sum(1 for ds in need for x in ds if not holders.get(x))
# manifest digests that sit inline in a pack (no manifest file and no other holder)
man_digests = {r['m'] for r in roots}
man_in_pack = {m for m in man_digests if any(u[0] == 'pack' for u in holders.get(m, ()))}
man_file = {m for m in man_digests if any(u[0] == 'manfile' for u in holders.get(m, ()))}
auth_digests = {a for r in roots for a in (r.get('a') or [])}

# blast radius per unit: roots that need a digest held only by that unit
only = defaultdict(set)
for x, hs in holders.items():
    if len(hs) == 1:
        only[next(iter(hs))].add(x)
blast = {}
for u in units:
    lost_roots, lost_bytes, man_only = 0, 0, 0
    sole = only.get(u, set())
    if sole:
        for r, ds in zip(roots, need):
            hit = ds & sole
            if hit:
                lost_roots += 1
                lost_bytes += r['n']
                if hit == {r['m']}:
                    man_only += 1
    blast[u] = (lost_roots, lost_bytes, man_only)
multi = sum(1 for x, hs in holders.items() if len(hs) > 1)

def q(v, p):
    v = sorted(v)
    return v[min(len(v) - 1, int(p * (len(v) - 1) + 0.5))] if v else 0

packs = [u for u in units if u[0] == 'pack']
pack_blast = [blast[u][0] for u in packs]
fan_chunks = [fanin[x] for x in set().union(*need) if x not in man_digests and x not in auth_digests] if need else []
# stored-bytes-weighted fan-in of chunk digests
wf = defaultdict(int)
for x in set().union(*need) if need else []:
    if x in man_digests or x in auth_digests:
        continue
    f = fanin[x]
    b = 1 if f == 1 else (2 if f <= 3 else (3 if f <= 10 else 4))
    wf[b] += stored.get(x, 0)
tot_chunk_bytes = sum(wf.values()) or 1

# --- lifecycle over the series
born, died, born_bytes, prev = {}, {}, 0, {}
ages_final = []
for t, inv in enumerate(invs):
    cur = {p['id']: p['size'] for p in inv['packs']}
    for pid, sz in cur.items():
        if pid not in born:
            born[pid] = t
            born_bytes += sz
    for pid in prev:
        if pid not in cur:
            died[pid] = t
    prev = cur
final_bytes = sum(p['size'] for p in fin['packs'])
for p in fin['packs']:
    ages_final.append((len(invs) - 1 - born[p['id']], p['size']))
lifetimes = [died[p] - born[p] for p in died]
age_ge = lambda a: sum(s for g, s in ages_final if g >= a) / max(1, final_bytes)

meta_cls = {k: v for k, v in fin['files'].items() if k not in ('packs', 'chunks')}
out = {
    'label': label, 'steps': len(invs),
    'pack_count': len(packs), 'pack_bytes': final_bytes,
    'pack_size_min_med_max': [min((units[u] for u in packs), default=0), int(statistics.median([units[u] for u in packs])) if packs else 0, max((units[u] for u in packs), default=0)],
    'remote_packs': sum(1 for u in packs if u[2].endswith('/remote')),
    'loose_files': len(fin['loose'] or []), 'loose_bytes': fin['files'].get('chunks', 0),
    'metadata_bytes_by_class': meta_cls, 'metadata_bytes': sum(meta_cls.values()),
    'metadata_share': sum(meta_cls.values()) / max(1, sum(fin['files'].values())),
    'roots_by_kind': dict(kinds), 'roots': len(roots), 'logical_bytes': sum(r['n'] for r in roots),
    'closure_digests_med_p95': [q([len(x) for x in need], .5), q([len(x) for x in need], .95)],
    'closure_auth_records_med_max': [q([len(r.get('a') or []) for r in roots], .5), max((len(r.get('a') or []) for r in roots), default=0)],
    'closure_units_med_p95_max': [q([len({u for x in ds for u in holders.get(x, ())}) for ds in need], p) for p in (.5, .95, 1.0)],
    'unheld_refs': unheld,
    'manifests': len(man_digests), 'manifests_inline_in_pack': len(man_in_pack), 'manifests_as_files': len(man_file),
    'packs_holding_manifests': len({u for m in man_in_pack for u in holders[m] if u[0] == 'pack'}),
    'digests_multi_located': multi,
    'chunk_fanin_med_p95_max': [q(fan_chunks, .5), q(fan_chunks, .95), max(fan_chunks, default=0)],
    'chunk_stored_share_by_fanin': {k: round(wf[i] / tot_chunk_bytes, 4) for i, k in ((1, '1'), (2, '2-3'), (3, '4-10'), (4, '>10'))},
    'pack_blast_roots_med_max': [q(pack_blast, .5), max(pack_blast, default=0)],
    'pack_blast_share_med_max': [q(pack_blast, .5) / max(1, len(roots)), max(pack_blast, default=0) / max(1, len(roots))],
    'pack_manifest_only_share': sum(blast[u][2] for u in packs) / max(1, sum(pack_blast)),
    'ag_groups': len([u for u in units if u[0] == 'ag']),
    'ag_blast_roots_max': max((blast[u][0] for u in units if u[0] == 'ag'), default=0),
    'manfile_blast_roots_max': max((blast[u][0] for u in units if u[0] == 'manfile'), default=0),
    'packs_born': len(born), 'packs_died': len(died), 'pack_bytes_born': born_bytes,
    'churn_born_over_final': born_bytes / max(1, final_bytes),
    'dead_pack_lifetime_med': q(lifetimes, .5),
    'final_bytes_age_ge_1_3_5_10': [round(age_ge(a), 3) for a in (1, 3, 5, 10)],
}
print(json.dumps(out))
