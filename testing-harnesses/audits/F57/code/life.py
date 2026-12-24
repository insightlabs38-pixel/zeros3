#!/usr/bin/env python3
"""life.py EVENTS LIFE: lifetimes of the files a protected store keeps in its domains (F57 lab events).
Prints per kind: files, bytes born, byte-days lived, share of born bytes (and files) that died before 30/90/180/365 days,
and byte-days of the store's own packs. Kinds: packset (pack set columns), meta (metadata pack sets), genroot (generation
roots), pack (the store's packs, dom -1). A file whose size changed is a death and a birth."""
import json, sys, collections
def kind(p, dom):
    if dom < 0: return 'pack'
    if p.endswith('.zpg'): return 'genroot'
    if '/meta/' in p: return 'meta'
    if p.endswith('.zps'): return 'packset'
    return 'other'
def lifetimes(evpath, end):
    born, out = {}, []
    for l in open(evpath):
        e = json.loads(l); k = (e['dom'], e['path'])
        if e['ev'] == 'born':
            if k in born: out.append((born[k][0], e['t'], born[k][1], k))
            born[k] = (e['t'], e['bytes'])
        else:
            b = born.pop(k); out.append((b[0], e['t'], b[1], k))
    for k, (t, n) in born.items(): out.append((t, None, n, k))
    return out, end
def main():
    rows = [json.loads(l) for l in open(sys.argv[2])]
    end = rows[-1]['t']
    life, end = lifetimes(sys.argv[1], end)
    st = collections.defaultdict(lambda: collections.Counter())
    for t0, t1, n, (dom, p) in life:
        kd = kind(p, dom); d = ((t1 or end) - t0) / 86400; s = st[kd]
        s['files'] += 1; s['bytes'] += n; s['bytedays'] += n * d
        for D in (30, 90, 180, 365):
            if t1 is not None and d < D: s[f'b<{D}'] += n; s[f'f<{D}'] += 1
    span = (end - rows[0]['t']) / 86400
    print(f"span {span:.0f} days, releases {len(rows)-1}, final domain MB {rows[-1]['dom_bytes']/1e6:.2f}, store MB {rows[-1]['store']/1e6:.2f}")
    for kd in ('pack', 'packset', 'meta', 'genroot'):
        s = st[kd]
        if not s['files']: continue
        print(f"{kd:8s} files {s['files']:6d} MB born {s['bytes']/1e6:8.2f} GB-days {s['bytedays']/1e9:7.2f} died<30/90/180/365: bytes " +
              " ".join(f"{s[f'b<{D}']/s['bytes']:.2f}" for D in (30,90,180,365)) + "  files " + " ".join(f"{s[f'f<{D}']/s['files']:.2f}" for D in (30,90,180,365)))
if __name__ == '__main__': main()
