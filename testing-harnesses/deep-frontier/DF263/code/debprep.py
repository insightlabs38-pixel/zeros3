#!/usr/bin/env python3
"""Debian's sid (Packages.xz of several dates) as a graph: packages and names that some provide; DEPENDS, RECOMMENDS, PROVIDES.
usage: debprep.py DATADIR OUTDIR DATE...   Writes the first date as lines of `graph import`, changes of the others as batches, every date as CSV for the judge, and tables of installs and advisories."""
import sys, re, json, lzma, gzip, csv, os
data, out, dates = sys.argv[1], sys.argv[2], sys.argv[3:]
os.makedirs(out, exist_ok=True)
def read(d):
    V, E, P = {}, {}, {}
    for para in lzma.open(f'{data}/sid-{d}.xz', 'rt').read().split('\n\n'):
        f = dict(re.findall(r'^([A-Za-z-]+): (.*)$', para, re.M))
        if 'Package' in f: P[f['Package']] = f
    for n, f in P.items():
        V[n] = (['Package'], dict(version=f['Version'], section=f.get('Section', ''), source=f.get('Source', n).split(' ')[0], size=int(f.get('Installed-Size', 0))))
    def rel(n, field, typ):
        for g, group in enumerate(f.get(field, '').split(', ')):
            for a, alt in enumerate(group.split(' | ')):
                m = re.match(r'([a-z0-9][a-z0-9+.-]*)(?::\w+)?(?: \(([^)]*)\))?', alt.strip())
                if not m: continue
                t = m.group(1)
                if t not in V: V[t] = (['Virtual'], {})
                E[f'{n}>{typ}>{g}.{a}'] = (typ, n, t, dict(group=g, alt=a, **({'constraint': m.group(2)} if m.group(2) else {})))
    for n, f in P.items():
        rel(n, 'Pre-Depends', 'PREDEPENDS'); rel(n, 'Depends', 'DEPENDS'); rel(n, 'Recommends', 'RECOMMENDS'); rel(n, 'Provides', 'PROVIDES')
    return V, E
schema = {"graph": 1, **{"vertex_properties": [{"name": "version", "type": "text", "optional": True}, {"name": "section", "type": "text", "optional": True}, {"name": "source", "type": "text", "optional": True}, {"name": "size", "type": "int64", "optional": True}],
  "labels": [{"name": "Package", "requires": ["version", "source"]}, {"name": "Virtual"}],
  "edge_properties": [{"name": "group", "type": "int32"}, {"name": "alt", "type": "int32"}, {"name": "constraint", "type": "text", "optional": True}],
  "types": [{"name": t, "from": ["Package"]} for t in ("DEPENDS", "PREDEPENDS", "RECOMMENDS", "PROVIDES")]}}
old = None; ever = set(); vid = {}; eid = {}; nv = ne = 1
for d in dates:
    V, E = read(d)
    for n in V:
        if n not in vid: vid[n] = nv; nv += 1
    with open(f'{out}/v-{d}.csv', 'w') as f:
        w = csv.writer(f); w.writerow(['id', 'name', 'label', 'version', 'section', 'source', 'size'])
        for n, (l, p) in V.items(): w.writerow([vid[n], n, l[0], p.get('version'), p.get('section'), p.get('source'), p.get('size')])
    if old is None:
        json.dump({k: v for k, v in schema.items() if k != "graph"}, open(f'{out}/schema.json', 'w'))
        with open(f'{out}/first.jsonl', 'w') as f:
            f.write(json.dumps(schema) + '\n')
            for n, (l, p) in V.items(): f.write(json.dumps({"vertex": {"id": vid[n], "key": n, "labels": l, "properties": p}}) + '\n')
            for k, (t, a, b, p) in E.items():
                eid[k] = ne; ne += 1
                f.write(json.dumps({"edge": {"id": eid[k], "type": t, "from": vid[a], "to": vid[b], "properties": p}}) + '\n')
        cur = {k: eid[k] for k in E}
    else:
        OV, OE, cur = old; ops = []
        for n, (l, p) in V.items():
            if n not in OV: ops.append({"op": "insert", **({"again": True} if n in ever else {}), "vertex": {"id": vid[n], "key": n, "labels": l, "properties": p}})
        gone = [k for k in OE if k not in E or OE[k][:3] != E[k][:3]]
        for k in gone: ops.append({"op": "delete", "edge": {"id": cur.pop(k)}})
        for n, (l, p) in V.items():
            if n in OV and OV[n] != (l, p):
                ops.append({"op": "update", "vertex": {"id": vid[n], "labels": l, "properties": p, "unset": [x for x in OV[n][1] if x not in p]}})
        for n in OV:
            if n not in V: ops.append({"op": "delete", "vertex": {"id": vid[n]}})
        for k, (t, a, b, p) in E.items():
            if k in cur:
                if OE[k] != E[k]: ops.append({"op": "update", "edge": {"id": cur[k], "properties": p, "unset": [x for x in OE[k][3] if x not in p]}})
            else:
                cur[k] = ne; ne += 1
                ops.append({"op": "insert", "edge": {"id": cur[k], "type": t, "from": vid[a], "to": vid[b], "properties": p}})
        for i in range(0, len(ops), 120000): open(f'{out}/batch-{d}-{i // 120000}.jsonl', 'w').writelines(json.dumps(o) + '\n' for o in ops[i:i + 120000])
        print(d, len(ops), 'operations')
    with open(f'{out}/e-{d}.csv', 'w') as f:
        w = csv.writer(f); w.writerow(['id', 'type', 'src', 'dst', 'grp', 'alt', 'constr'])
        for k, (t, a, b, p) in E.items(): w.writerow([cur[k], t, vid[a], vid[b], p['group'], p['alt'], p.get('constraint')])
    ever |= set(V); old = (V, E, cur); print(d, len(V), 'vertices', len(E), 'edges')
with open(f'{out}/popcon.csv', 'w') as f:
    w = csv.writer(f); w.writerow(['name', 'inst', 'vote'])
    for l in gzip.open(f'{data}/popcon.gz', 'rt', errors='replace'):
        x = l.split()
        if len(x) > 6 and x[0].isdigit() and re.fullmatch('[a-z0-9][a-z0-9+.-]*', x[1]): w.writerow([x[1], x[2], x[3]])
with open(f'{out}/cve.csv', 'w') as f:
    w = csv.writer(f); w.writerow(['source', 'cve', 'urgency', 'fixed', 'status'])
    for src, l in json.load(open(f'{data}/cve.json')).items():
        for c, x in l.items():
            r = x.get('releases', {}).get('sid')
            if r and c.startswith('CVE-202'): w.writerow([src, c, r.get('urgency', ''), r.get('fixed_version', ''), r['status']])
