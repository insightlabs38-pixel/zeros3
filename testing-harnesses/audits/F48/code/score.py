#!/usr/bin/env python3
"""Score F48 held-out receipts against FROZEN.md. usage: score.py raw/ho/handoff-ho.jsonl raw/ho/ship-ho.jsonl"""
import json, statistics, sys, collections
hand = [json.loads(l) for l in open(sys.argv[1])]
ship = [json.loads(l) for l in open(sys.argv[2])]
by = collections.defaultdict(list)
for r in hand:
    by[(r['gen'], r['arm'])].append(r)
gens = sorted({r['gen'] for r in hand})
med = lambda xs: statistics.median(xs)
print('handoff medians (3 rounds): wall s [min..max] | cpu s | device writes MB | extra space MB | peak RSS MB')
for g in gens:
    for a in ('cp', 'cpdeep', 'managed', 'seal', 'sealmove', 'logical'):
        rs = by.get((g, a), [])
        if not rs:
            continue
        w = [r['wall_s'] for r in rs]
        print(f"  {g:9} {a:9} {med(w):6.3f} [{min(w):.3f}..{max(w):.3f}] | {med([r['cpu_s'] for r in rs]):5.2f} | "
              f"{med([r['write_bytes'] for r in rs])/1e6:7.1f} | {med([r['extra_alloc'] for r in rs])/1e6:6.1f} | {med([r['peak_rss'] for r in rs])/1e6:5.0f}")
# H1
h1 = all(r['deep_ok'] and r['oracle_ok'] and (r['journal_equal'] or r['arm'] == 'logical') for r in hand)
print('H1 exactness (every trial deep-clean and oracle-exact; physical arms journal-identical):', 'PASS' if h1 else 'FAIL',
      sum(1 for r in hand), 'trials')
# H2
seals = [r for r in hand if r['arm'] in ('seal', 'sealmove')]
print('H2 pin binary refuses every sealed source:', 'PASS' if all(r.get('old_binary_refuses_source') for r in seals) else 'FAIL', len(seals), 'trials')
# H3 on the largest store
size = {g: med([r['S_alloc'] for r in hand if r['gen'] == g]) for g in gens}
big = max(gens, key=lambda g: size[g])
m = {a: med([r['wall_s'] for r in by[(big, a)]]) for a in ('cpdeep', 'managed', 'seal', 'sealmove')}
wr = {a: med([r['write_bytes'] for r in by[(big, a)]]) for a in ('managed', 'sealmove')}
c1, c2, c3, c4 = m['sealmove'] / m['managed'], m['sealmove'] / m['cpdeep'], m['seal'] / m['managed'], wr['sealmove'] / wr['managed']
ok3 = c1 <= 0.6 and c2 <= 0.6 and c3 <= 0.75 and c4 <= 0.55
print(f"H3 cost on {big} ({size[big]/1e6:.0f} MB): sealmove/managed {c1:.2f} (<=0.6), sealmove/cpdeep {c2:.2f} (<=0.6), "
      f"seal/managed {c3:.2f} (<=0.75), writes sealmove/managed {c4:.2f} (<=0.55): {'PASS' if ok3 else 'FAIL'}")
for g in gens:
    mm = {a: med([r['wall_s'] for r in by[(g, a)]]) for a in ('cpdeep', 'managed', 'seal', 'sealmove')}
    print(f"   {g}: sealmove/managed {mm['sealmove']/mm['managed']:.2f}, sealmove/cpdeep {mm['sealmove']/mm['cpdeep']:.2f}, seal/managed {mm['seal']/mm['managed']:.2f}")
# H4
sb = collections.defaultdict(list)
fin = {}
for r in ship:
    if 'final_verify_deep' in r:
        fin[(r['gen'], r['arm'])] = r['final_verify_deep']
    else:
        sb[(r['gen'], r['arm'])].append(r)
ok4 = all(r['check']['ok'] for rs in sb.values() for r in rs) and all(fin.values())
art = {k: sum(r.get('artifact_bytes', 0) for r in rs if r['step'] > 0) for k, rs in sb.items()}
cmp_ = {g: art[(g, 'changes')] <= art[(g, 'delta')] for g in {k[0] for k in sb}}
print('H4 shipping exact at every step and deep-clean:', 'PASS' if ok4 else 'FAIL', '; changes <= delta:', cmp_, 'PASS' if ok4 and all(cmp_.values()) else 'FAIL')
# H5
rep = [r for r in hand if r['arm'] == 'sealmove' and 'repair_after_ok' in r]
print('H5 repair from the sealed source exact:', 'PASS' if rep and all(r['repair_after_ok'] for r in rep) else 'FAIL', len(rep), 'trials')
for g in gens:
    rs = [r for r in rep if r['gen'] == g]
    if rs:
        print(f"   {g}: lost pack {rs[0]['repair_lost_pack_bytes']/1e6:.1f} MB, repair wall {med([r['repair_wall_s'] for r in rs]):.2f} s cpu {med([r['repair_cpu_s'] for r in rs]):.2f}, {rs[0]['repair']}")
