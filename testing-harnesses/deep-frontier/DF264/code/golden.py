"""golden.py ROUTES OUT: what NetworkX says of the routes of testdata/df262 (OpenFlights, a fifth of the airlines; parallel edges are airlines): components, levels, distances in km, ranks."""
import hashlib, json, sys, duckdb, networkx as nx
E = duckdb.sql(f"select src, dst, km from '{sys.argv[1]}' order by src, dst, airline").fetchall()
g = nx.MultiDiGraph()
g.add_nodes_from([0, 9999])  # without an edge
for a, b, km in E: g.add_edge(a, b, km=km)
V = sorted(g)
def digest(d): return hashlib.sha256(''.join(f'{v} {d[v]:g}\n' if isinstance(d[v], float) else f'{v} {d[v]}\n' for v in sorted(d)).encode()).hexdigest()
def parts(l): return digest({v: min(c) for c in l for v in c})
rank = lambda w, **k: [float(f'{x:.11e}') for _, x in sorted(nx.pagerank(g, .85, tol=1e-16 / len(V), max_iter=5000, weight=w, **k).items())[::5]]
out = {'edges': len(E), 'vertices': len(V), 'weak': parts(nx.weakly_connected_components(g)), 'strong': parts(nx.strongly_connected_components(g)),
       'levels': digest(nx.single_source_shortest_path_length(g, 340)), 'distances': {str(v): d for v, d in sorted(nx.single_source_dijkstra_path_length(g, 340, weight='km').items())[::12]},
       'rank': rank(None), 'rank_km': rank('km'), 'rank_340': rank(None, personalization={340: 1})}
json.dump(out, open(sys.argv[2], 'w'), separators=(',', ':'))
print({k: v for k, v in out.items() if isinstance(v, (int, str))}, nx.__version__)
