"""judge.py LAB NAME..: what the lab found between pairs of ends against NetworkX on the same edges: lengths, costs, whether there is a path, and that each witness is one (every
edge exists, joins the vertices beside it, and the weights sum to the cost)."""
import json, sys, networkx as nx
L = sys.argv[1]
for name in sys.argv[2:]:
    edge, g = [], nx.MultiDiGraph()
    for n, line in enumerate(open(f'{L}/{name}.edges')):
        a, b, w, _ = line.split(); edge.append((int(a), int(b), int(w))); g.add_edge(int(a), int(b), key=n, w=int(w))
    for kind, weight in (('edges', None), ('cost', 'w')):
        ok = none = 0
        for line in open(f'{L}/{name}.{kind}.found'):
            a, b, row = line.split(' ', 2); a, b = int(a), int(b)
            try: want = nx.bidirectional_dijkstra(g, a, b, weight='w')[0] if weight else nx.shortest_path_length(g, a, b)
            except nx.NetworkXNoPath: want = None
            if want is None:
                assert row.strip() == 'none', (a, b, row); none += 1; continue
            p = json.loads(row); v, e = p['vertices'], p['edges']
            assert v[0] == a and v[-1] == b and len(e) == len(v) - 1 == p['length'], row
            for i, (x, y, n) in enumerate(e): assert edge[n][:2] == (x, y) == (v[i], v[i + 1]), row
            got = sum(edge[n][2] for *_, n in e) if weight else len(e)
            assert got == want and (not weight or p['cost'] == got), (row, want); ok += 1
        print(f'{name} {kind}: {ok} paths and {none} times none, as NetworkX {nx.__version__} says')
