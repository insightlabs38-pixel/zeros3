#!/usr/bin/env python3
"""F51 pricing comparison over a churn timeline (output of churn.sh). For every step, every owner and
every charging method: the charge, and for owners that did not act in the step the change caused by
others (a charge that moves on another owner's action both leaks that action and can flip a quota).
usage: pricing.py OUTDIR 'step:actors,...'  e.g. '2-b-ingests:team-b'"""
import json, sys, os, glob
out = sys.argv[1]
actors = {}
for a in sys.argv[2].split(','):
    st, who = a.split(':'); actors[st] = set(who.split('+'))
steps = sorted(os.path.basename(p)[5:-5] for p in glob.glob(out + '/step-*.json') if '-scoped-' not in p)
M = {
 'logical':    lambda u: u['logical_current_bytes'] + u['logical_history_bytes'] + u['logical_snapshot_bytes'] + u['logical_multipart_bytes'],
 'standalone': lambda u: u['standalone_chunk_bytes'] + u['standalone_manifest_stored_bytes'],
 'exclusive':  lambda u: u['exclusive_chunk_bytes'] + u['exclusive_manifest_stored_bytes'],
 'amortized':  lambda u: u['amortized_chunk_bytes'] + u['amortized_manifest_stored_bytes'],
 'scoped-cur': None,  # current baseline: per-bucket stats scope_unique (current objects only)
}
rows = {}
for st in steps:
    r = json.load(open(f'{out}/step-{st}.json'))
    for u in r['owners']:
        for m, f in M.items():
            if f is None:
                p = f'{out}/step-{st}-scoped-{u["owner"]}.json'
                v = json.load(open(p))['scope_unique_chunk_bytes'] if os.path.exists(p) and os.path.getsize(p) else 0
            else:
                v = f(u)
            rows[(st, u['owner'], m)] = v
    rows[(st, '*', 'live')] = r['live_chunk_bytes'] + r['live_manifest_stored_bytes']
    rows[(st, '*', 'store')] = r['actual_store_file_bytes']
owners = sorted({o for (_, o, m) in rows if o != '*'})
MB = 1 << 20
print('| step | ' + ' | '.join(f'{o} L / S / X / Sh / cur' for o in owners) + ' | live / store MiB |')
print('|---|' + '---|' * (len(owners) + 1))
for st in steps:
    cells = []
    for o in owners:
        cells.append(' / '.join(f"{rows.get((st, o, m), 0)/MB:.1f}" for m in ['logical', 'standalone', 'exclusive', 'amortized', 'scoped-cur']))
    print(f'| {st} | ' + ' | '.join(cells) + f" | {rows[(st,'*','live')]/MB:.1f} / {rows[(st,'*','store')]/MB:.1f} |")
print()
print('Charge moved by other owners only (owner absent from the step\'s actors); |relative change| per method:')
tot = {m: [] for m in M}
for i in range(1, len(steps)):
    a, b = steps[i - 1], steps[i]
    for o in owners:
        if o in actors.get(b, set()) or (a, o, 'logical') not in rows or rows[(a, o, 'standalone')] == 0:
            continue
        line = []
        for m in M:
            x, y = rows[(a, o, m)], rows.get((b, o, m), 0)
            d = (y - x) / x if x else 0.0
            tot[m].append(abs(d))
            line.append(f'{m} {d:+.1%}')
        print(f'  {b} {o}: ' + ', '.join(line))
print('max |change| by others: ' + ', '.join(f'{m} {max(v) if v else 0:.1%}' for m, v in tot.items()))
# Quota decisions: an owner's quota is set to 1.05x its charge at some step s (every s with a charge is tried);
# count the later steps where the owner did not act but its over/under decision changed: decided by another owner.
print()
print('Quota decisions flipped by other owners (quota = 1.05x the charge at each possible setting step):')
for m in [k for k in M if k != 'scoped-cur']:
    flips = []
    for o in owners:
        for i0, s0 in enumerate(steps):
            v0 = rows.get((s0, o, m), 0)
            if v0 <= 0:
                continue
            q, prev = 1.05 * v0, False
            for st in steps[i0 + 1:]:
                if rows.get((st, o, 'standalone'), 0) == 0:
                    break
                over = rows.get((st, o, m), 0) > q
                if over != prev and o not in actors.get(st, set()):
                    flips.append(f'set@{s0}:{st}:{o}->{"over" if over else "under"}')
                prev = over
    print(f'  {m}: {len(flips)} {flips}')
