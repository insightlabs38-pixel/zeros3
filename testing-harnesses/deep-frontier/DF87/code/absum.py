# absum.py FILE: medians per store/arm from ab.sh output; B/A and A2/A ratios.
import sys, statistics as S, collections
d = collections.defaultdict(lambda: collections.defaultdict(list)); digs = collections.defaultdict(set)
for l in open(sys.argv[1]):
    f = l.split()
    if len(f) < 4: continue
    kv = dict(x.split('=') for x in f[3:])
    for k in ('cpu', 'wall', 'hwm_kib', 'rchar'):
        d[(f[0], f[2])][k].append(float(kv[k]))
    digs[f[0]].add(kv['dig'] + '/' + kv['issues'])
stores = list(dict.fromkeys(k[0] for k in d))
print('%-8s %21s %21s %21s %21s  %s' % ('store', 'cpu s A|B (B/A, A2/A)', 'wall s', 'hwm MiB', 'read MB', 'issue digests'))
for s in stores:
    row = []
    for k, sc in (('cpu', 1), ('wall', 1), ('hwm_kib', 1/1024), ('rchar', 1e-6)):
        a, b, a2 = (S.median(d[(s, x)][k]) for x in ('A', 'B', 'A2'))
        row.append('%.3g|%.3g (%.2f,%.2f)' % (a*sc, b*sc, b/a, a2/a))
    print('%-8s %21s %21s %21s %21s  %s' % (s, *row, ','.join(sorted(digs[s]))))
