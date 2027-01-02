"""judge_rev.py REVISIONS OUT: NetworkX on each revision of as-caida against the generation of the result that holds for it. A vertex that was seen stays, without edges if it has none."""
import glob, os, sys, networkx as nx
V, bad = set(), 0
files = sorted(glob.glob(sys.argv[1] + '/*.txt'))
for f in files:
    g = nx.DiGraph(); g.add_edges_from(tuple(map(int, l.split()[:2])) for l in open(f) if l[0] != '#'); V |= set(g); g.add_nodes_from(V)
    rows = lambda a, t: {int(x[0]): t(x[1]) for x in map(str.split, open(f'{sys.argv[2]}/{os.path.basename(f)}.{a}'))}
    for a, c in (('weak', nx.weakly_connected_components), ('strong', nx.strongly_connected_components)):
        bad += rows(a, int) != {v: m for s in c(g) for m in [min(s)] for v in s}
    r, x = rows('pagerank', float), nx.pagerank(g, .85, tol=1e-15, max_iter=3000)
    bad += r.keys() != x.keys() or sum(abs(r[v] - x[v]) for v in x) > 1e-6
print(len(files), 'revisions,', len(V), 'vertices at the end,', bad, 'of', 3 * len(files), 'answers differ')
