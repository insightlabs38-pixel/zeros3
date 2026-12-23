#!/usr/bin/env python3
"""table.py holdout.jsonl: the rows as Markdown, both rounds in one cell."""
import json, sys, collections
R = [json.loads(l) for l in open(sys.argv[1])]
for fam in dict.fromkeys(r['family'] for r in R):
    q = [r for r in R if r['family'] == fam]
    print(f"\n## {fam}: " + ', '.join(f"{r['what']} {r['size']/1e6:.1f} MB" for r in q if 'wall' not in r))
    print('\n| step | arm | MB | wall s | CPU s | RSS MB | read MB |\n|---|---|---|---|---|---|---|')
    g = collections.OrderedDict()
    for r in q:
        if 'wall' in r: g.setdefault((r['what'], r['arm']), []).append(r)
    for (w, a), rs in sorted(g.items(), key=lambda x: list(dict.fromkeys(k[0] for k in g)).index(x[0][0])):
        c = lambda k, f: ' / '.join('-' if r[k] is None else f % (r[k] / (1e6 if k in ('size', 'read') else 1)) for r in rs)
        s = c('size', '%.2f') if rs[0]['size'] is not None else ''
        print(f"| {w} | {a} | {rs[0]['size']/1e6:.2f}" if s else f"| {w} | {a} | ", '|', c('wall', '%.2f'), '|', c('cpu', '%.2f'), '|', max(r['rss_mb'] for r in rs), '|', c('read', '%.2f'), '|')
