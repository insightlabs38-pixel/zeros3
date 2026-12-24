"""score.py LOOP LINK: the bars of HOLDOUT.md that the query runs decide."""
import json, sys, collections, statistics as S
def med(p):
    g = collections.defaultdict(list)
    for l in open(p): r = json.loads(l); g[r['stream'], r['kind'], r['mode']].append(r)
    return g
L, K = med(sys.argv[1]), med(sys.argv[2]); f = lambda r: r['data_bytes'] + r.get('index_bytes', 0) + r.get('catalog_bytes', 0)
m = lambda v, g: S.median(g(r) for r in v); w = lambda r: r['wall'] * 1e3
allr = [r for g in (L, K) for v in g.values() for r in v]; print('1 exact', sum(r['exact'] for r in allr), 'of', len(allr))
streams = list(dict.fromkeys(k[0] for k in L))
print('\nlink, auto: fetched % of the stream (KB), requests, ms (median of 6)\nstream | MB | time1pct | series | series10pct | absent | export ms: auto, raw, get, dense')
for s in streams:
    row = [s, f"{K[s,'export','auto'][0]['size']/1e6:.1f}"]
    for k in ('time1pct', 'series', 'series10pct', 'absent'):
        v = K[s, k, 'auto']; row.append(f"{100*m(v, lambda r: f(r)/r['size']):.2f}% ({m(v, f)/1e3:.0f}), {m(v, lambda r: r['requests']):.0f}, {m(v, w):.0f} (answer {m(v, lambda r: r['answer'])/1e3:.1f})")
    row.append(', '.join(f"{w(K[s,'export',a][0]):.0f}" for a in ('auto', 'raw', 'get', 'dense'))); print(' | '.join(row))
for n, g in (('loopback', L), ('link', K)):
    print('\nsum of medians, ms,', n, {a: round(sum(m(v, w) for k, v in g.items() if k[2] == a)) for a in ('auto', 'raw', 'deflate', 'get')}, 'without exports', {a: round(sum(m(v, w) for k, v in g.items() if k[2] == a and k[1] != 'export')) for a in ('auto', 'raw', 'deflate', 'get')})
    print('fetched MB in all', {a: round(sum(f(r) for k, v in g.items() if k[2] == a for r in v) / 1e6, 1) for a in ('auto', 'raw', 'deflate', 'get')})
print('\nloopback, ms: stream | time1pct series series10pct absent (auto) | export auto raw get dense | client CPU ms of export')
for s in streams: print(' | '.join([s, ' '.join(f"{m(L[s,k,'auto'], w):.0f}" for k in ('time1pct', 'series', 'series10pct', 'absent')), ' '.join(f"{w(L[s,'export',a][0]):.0f}" for a in ('auto', 'raw', 'get', 'dense')), f"{1e3*L[s,'export','auto'][0]['cpu']:.0f}"]))
print('\nshuffled, time1pct: fetched / stream', {a: round(m(L['shuffled','time1pct',a], lambda r: f(r)/r['size']), 3) for a in ('auto', 'raw', 'get')})
