"""golden.py DATA OUT: testdata/df262: routes of a fifth of the airlines of OpenFlights (openflights.org, Open Database License) as a Parquet file, and what NetworkX says of them.
An edge is a route of one airline, so airports have parallel edges. stops, 0 for nearly all, is a weight with many zeros."""
import csv, json, math, random, sys, duckdb, networkx as nx
from collections import Counter
D, O = sys.argv[1], sys.argv[2]
at = {r[0]: (math.radians(float(r[6])), math.radians(float(r[7])), r[3]) for r in csv.reader(open(D + '/airports.dat', encoding='utf8'))}
def km(a, b):
    (p, q, _), (x, y, _) = at[a], at[b]
    return 2 * 6371 * math.asin(math.sqrt(math.sin((x - p) / 2) ** 2 + math.cos(p) * math.cos(x) * math.sin((y - q) / 2) ** 2))
E = sorted((int(r[3]), int(r[5]), r[0], r[6] == 'Y', int(r[7]), round(km(r[3], r[5]) * 8) / 8) for r in csv.reader(open(D + '/routes.dat', encoding='utf8'))
           if r[3] in at and r[5] in at and r[1] != '\\N' and int(r[1]) % 5 == 2)
c = duckdb.connect()
c.sql('create table e(src int, dst int, airline varchar, share boolean, stops int, km double)')
c.executemany('insert into e values (?,?,?,?,?,?)', E)
c.sql(f"copy (select * from e order by src, dst, airline) to '{O}/routes.parquet' (format parquet, compression zstd)")
V = sorted({x for e in E for x in e[:2]})
c.sql('create table v(id int, country varchar)')
c.executemany('insert into v values (?,?)', [(v, at[str(v)][2]) for v in V])
c.sql(f"copy (select * from v order by id) to '{O}/airports.parquet' (format parquet, compression zstd)")
def graph(l):
    g = nx.MultiDiGraph(); g.add_nodes_from(V)
    for a, b, *_, stops, k in l: g.add_edge(a, b, km=k, stops=stops)
    return g
g, r = graph(E), random.Random(262)
own = graph([e for e in E if not e[3]])
many, out = Counter(e[:2] for e in E), {'edges': len(E), 'vertices': len(V), 'pairs': [], 'reach': [], 'walks': []}
def count(a, b): return sum(math.prod(many[x] for x in zip(p, p[1:])) for p in nx.all_shortest_paths(g, a, b))
for i in range(60):
    a, b = (r.choice(V), r.choice(V)) if i % 3 else r.choice(E)[:2]
    x = {'from': a, 'to': b}
    if nx.has_path(g, a, b):
        x |= {'edges': nx.shortest_path_length(g, a, b), 'count': count(a, b), 'km': nx.dijkstra_path_length(g, a, b, 'km'), 'stops': nx.dijkstra_path_length(g, a, b, 'stops')}
    if nx.has_path(own, a, b): x['own'] = nx.shortest_path_length(own, a, b)
    out['pairs'].append(x)
for v in r.sample(V, 8):
    d = nx.single_source_shortest_path_length(g, v)
    back = nx.single_source_shortest_path_length(g.reverse(), v); both = nx.single_source_shortest_path_length(g.to_undirected(), v)
    far = nx.single_source_dijkstra_path_length(g, v, 9000, 'km')
    hist = lambda d: [n for _, n in sorted(Counter(d.values()).items())]
    out['reach'].append({'from': v, 'out': hist(d), 'in': hist(back), 'both': hist(both), 'within': len(far), 'far': max(far.values())})
low = [v for v in V if 2 <= g.out_degree(v) <= 12]
for _ in range(10):
    a, b = r.choice(low), r.choice(E)[1]
    if a == b: continue
    out['walks'].append({'from': a, 'to': b, 'simple': sum(1 for _ in nx.all_simple_edge_paths(g, a, b, 3))})
json.dump(out, open(O + '/golden.json', 'w'), separators=(',', ':'))
print(len(E), len(V), sum('edges' in p for p in out['pairs']), [w['simple'] for w in out['walks']], max(many.values()))
