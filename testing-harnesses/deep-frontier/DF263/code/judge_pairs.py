#!/usr/bin/env python3
"""Patterns over a graph of pairs (SNAP lines "from to") against DuckDB's recursive queries over the same file, and its GraphML against NetworkX and the pairs.
usage: judge_pairs.py ZEROS3 PAIRS WORK"""
import sys, subprocess, json, random, duckdb, os, networkx as nx
z, pairs, work = sys.argv[1:]
store = work + '/s'
def run(*a):
    r = subprocess.run([z, *a, '-store', store], capture_output=True, text=True)
    if r.returncode: raise SystemExit(f'{a}: {r.stderr}')
    return r.stdout
os.makedirs(work, exist_ok=True)
json.dump({'vertex_properties': [], 'labels': [], 'edge_properties': [], 'types': [{'name': 'T'}]}, open(work + '/schema', 'w'))
g = json.loads(run('graph', 'create', work + '/schema'))['id']
run('graph', 'load', g, pairs, '-format', 'pairs', '-type', 'T')
run('records', 'adjacency', 'create', g, '-format', 'graph.edges')
db = duckdb.connect(); db.execute(f"create table e as select row_number() over () id, column0 a, column1 b from read_csv('{pairs}', delim=' ', header=false)")
def ask(q): return sorted(tuple(x) for x in map(json.loads, run('sql', '-from', 'g=' + g, '-format', 'arrays', q).splitlines()) if isinstance(x, list))
rnd = random.Random(263); vs = [x for x, in db.execute('select distinct a from e order by 1').fetchall()]; n = bad = rows = 0
def same(a, q, what):
    global n, bad, rows
    b = sorted(db.execute(q).fetchall()); n += 1; rows += len(b)
    if a != b: bad += 1; print('DIFFERS', what, len(a), len(b), a[:3], b[:3])
for v in rnd.sample(vs, 12):
    for l, r in ((1, 3), (2, 2)):
        for start, arrow, col, to in ((v, '->', 'a', 'b'), (v, '<-', 'b', 'a')):
            m = f'(x WHERE x._id = {start})' + (f'-[e]->{{{l},{r}}}(y)' if arrow == '->' else f'<-[e]-{{{l},{r}}}(y)')
            same(ask(f'SELECT y, n, COUNT(*) FROM GRAPH_TABLE (g MATCH p = {m} COLUMNS (y._id AS y, path_length(p) AS n)) GROUP BY y, n'),
                 f'with recursive w(y, n) as (select {to}, 1 from e where {col} = {start} union all select e.{to}, n + 1 from w join e on e.{col} = w.y where n < {r}) select y, n, count(*) from w where n >= {l} group by 1, 2', (v, l, r, arrow))
            m = f'(x WHERE x._id = {start})' + ('-[e]->+(y)' if arrow == '->' else '<-[e]-+(y)')
            same(ask(f'SELECT y, n FROM GRAPH_TABLE (g MATCH p = ANY SHORTEST {m} COLUMNS (y._id AS y, path_length(p) AS n))'),
                 f'with recursive w(y, n) as (select {to}, 1 from e where {col} = {start} union select e.{to}, n + 1 from w join e on e.{col} = w.y where n < 64) select y, min(n) from w group by 1', (v, 'shortest', arrow))
same(ask('SELECT COUNT(*) FROM GRAPH_TABLE (g MATCH (a)-[e]->(b), (a)-[f]->(c), (b)-[h]->(c) COLUMNS (e._id AS e))'), 'select count(*) from e x join e y on x.a = y.a join e z on z.a = x.b and z.b = y.b', 'triangles')
same(ask('SELECT COUNT(*) FROM GRAPH_TABLE (g MATCH (a)-[e]->(b)-[f]->(c) COLUMNS (e._id AS e))'), 'select count(*) from e x join e y on y.a = x.b', 'pairs of edges')
print(n, 'questions,', rows, 'rows,', bad, 'different from DuckDB', duckdb.__version__)
run('graph', 'graphml', g, '-out', work + '/g.graphml')
x = nx.read_graphml(work + '/g.graphml', force_multigraph=True)
want = sorted(db.execute('select a, b from e').fetchall())
import re; num = lambda s: int(re.sub(r'\D', '', s))
print('GraphML by NetworkX', nx.__version__, x.number_of_nodes(), 'nodes', x.number_of_edges(), 'edges, equal:', sorted((num(a), num(b)) for a, b in x.edges()) == want)
