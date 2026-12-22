#!/usr/bin/env python3
"""Score H6 from placement rows: fanin+1 vs random+1 (3 seeds), largest+1, density+1; repair orders."""
import json, sys
for f in sys.argv[1:]:
    rows = [json.loads(l) for l in open(f) if l.startswith('{')]
    lab = rows[0]['label']
    summ = [r for r in rows if r.get('exp') == 'summary'][0]
    out = [f"{lab} (packs {summ['packs']}, roots {summ['roots']})"]
    for (n, k, m) in [(8, 4, 2), (12, 4, 2), (10, 6, 3)]:
        g = {r['policy']: r for r in rows if r.get('n') == n and r.get('k') == k and r.get('m') == m and r.get('f') == m + 1 and 'fail_sets' in r}
        if 'fanin+1' not in g:
            continue
        rnd = [g[p]['mean_roots_lost'] for p in g if p.startswith('random+1')]
        out.append(f"  n{n}k{k}m{m} f={m+1}: rot {g['rot']['mean_roots_lost']} fanin+1 {g['fanin+1']['mean_roots_lost']} density+1 {g.get('density+1',{}).get('mean_roots_lost')} random+1 {min(rnd)}..{max(rnd)} largest+1 {g['largest+1']['mean_roots_lost']} (+budget {g['fanin+1']['budget']-g['rot']['budget']:.3f})"
                   + (f" copyset {g['copyset']['mean_roots_lost']} max {g['copyset']['max_roots_lost']} vs rot max {g['rot']['max_roots_lost']}, closure {g['closure']['mean_roots_lost']} max {g['closure']['max_roots_lost']}, sets losing rot {g['rot']['sets_losing_roots']} copyset {g['copyset']['sets_losing_roots']}/{g['rot']['fail_sets']}" if 'copyset' in g else ''))
    ro = {r['policy']: r['mean_exposed_root_share_x_bytes'] for r in rows if r.get('exp') == 'repair-order'}
    out.append('  repair order exposure: ' + ', '.join(f'{k} {v}' for k, v in ro.items()))
    print('\n'.join(out))
