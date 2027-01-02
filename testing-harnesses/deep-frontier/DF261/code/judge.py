# Compares what an adjacency index said of generations of a graph (DF261_OUT of TestDF261LabRevisions) with NetworkX, which reads the same files itself:
# successors and predecessors of every vertex, with labels; then degrees. judge.py DUMP DIR
import collections, os, sys
import networkx as nx

said = collections.defaultdict(lambda: ({}, {}))
for line in open(sys.argv[1]):
    f, d, v, n, l = line.rstrip("\n").split(" ", 4)
    side = said[f][int(d)].setdefault(int(v), {})
    assert int(n) not in side, ("twice", line)
    side[int(n)] = l
bad = 0
for f, (out, into) in sorted(said.items()):
    g = nx.DiGraph()
    for line in open(os.path.join(sys.argv[2], f)):
        if line[0] != "#":
            a, b, l = line.split()
            g.add_edge(int(a), int(b), l=l)
    for v in g:
        a = {n: x["l"] for n, x in g.succ[v].items()}
        b = {n: x["l"] for n, x in g.pred[v].items()}
        bad += out.get(v, {}) != a or into.get(v, {}) != b or g.out_degree(v) != len(out.get(v, {})) or g.in_degree(v) != len(into.get(v, {}))
    bad += len(set(out) | set(into)) > len(g) or sum(map(len, out.values())) != g.size() or sum(map(len, into.values())) != g.size()
    print(f, g.number_of_nodes(), "vertices", g.size(), "edges", "most out", max(d for _, d in g.out_degree()), "different so far:", bad)
sys.exit(bad > 0)
