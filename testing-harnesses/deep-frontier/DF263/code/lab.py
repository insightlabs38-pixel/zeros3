#!/usr/bin/env python3
"""Seconds of questions across models: the pin's SQL over typed collections (joins written out), the same text on this build, GRAPH_TABLE over these collections as a declared graph, over the graph of the
store, and over that with an adjacency index. A new process each, page cache warm, ways in turns; medians of N. Answers are compared.
usage: lab.py N PIN NEW TYPEDSTORE Tv Te Tpop Tcve GRAPHSTORE G pop cve ADJSTORE"""
import sys, subprocess, json, time, statistics, resource, re
n, pin, new, ts, tv, te, tpop, tcve, gs, g, pop, cve, adj = sys.argv[1:14]; n = int(n)
T = {'v': tv, 'e': te, 'pop': tpop, 'cve': tcve}; G = {'g': g, 'pop': pop, 'cve': cve}
decl = {'graph': {'vertices': [{'from': 'v', 'label': 'P'}], 'edges': [{'from': 'e', 'label': 'E', 'source': {'vertices': 'P', 'fields': ['src']}, 'target': {'vertices': 'P', 'fields': ['dst']}}]}}
def serve(binary, store, port):
    p = subprocess.Popen([binary, 'sql', '-h'], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL); p.wait()
def run(binary, store, sql, names, graph=False):
    spec = [x for k, i in names.items() for x in ('-from', f'{k}={i}')]
    a = resource.getrusage(resource.RUSAGE_CHILDREN); t = time.time()
    r = subprocess.run([binary, 'sql', '-store', store, '-format', 'arrays', '-v', *spec, *(['-graph', '/tmp/decl.json'] if graph else []), sql], capture_output=True, text=True)
    t = time.time() - t; b = resource.getrusage(resource.RUSAGE_CHILDREN)
    if r.returncode: raise SystemExit(f'{sql}\n{r.stderr[-600:]}')
    end = json.loads(r.stderr.strip().split('\n')[-1]); read = sum(s.get('rows_read', 0) for s in end['stats']['scans'])
    def hops(p): return (p.get('rows_read', 0) if p['op'] == 'hop' else 0) + sum(hops(x) for x in p.get('inputs', []))
    return sorted(r.stdout.split('\n')), t, b.ru_utime + b.ru_stime - a.ru_utime - a.ru_stime, read + hops(end['stats']['plan'])
json.dump({'name': 'g', **decl}, open('/tmp/decl.json', 'w'))
def q(pattern, cols, rest, types):
    D = pattern.replace('KEY', 'name'); N = pattern.replace('KEY', '_key')
    d = re.sub(r' IS ([A-Z|]+)\]', lambda m: ' WHERE e.type IN (' + ','.join(f"'{x}'" for x in m[1].split('|')) + ')]', D)
    f = lambda p, k: rest.replace('GT', f'GRAPH_TABLE (g MATCH {p} COLUMNS ({cols.replace("KEY", k)}))')
    return f(d, 'name'), f(N, '_key')
J = lambda d: f"SELECT 1 AS len, e1.src AS id FROM v a JOIN e e1 ON e1.dst = a.id AND e1.type = 'DEPENDS' WHERE a.name = 'libssl3'" + ''.join(
    f" UNION ALL SELECT {k}, e{k}.src FROM v a JOIN e e1 ON e1.dst = a.id AND e1.type = 'DEPENDS'" + ''.join(f" JOIN e e{i} ON e{i}.dst = e{i-1}.src AND e{i}.type = 'DEPENDS'" for i in range(2, k + 1)) + " WHERE a.name = 'libssl3'" for k in range(2, d + 1))
Q = [
 ('who depends on libssl3, with popcon', "SELECT b.name, b.version, e.constr, pop.inst FROM v a JOIN e ON e.dst = a.id AND e.type = 'DEPENDS' JOIN v b ON b.id = e.src LEFT JOIN pop ON pop.name = b.name WHERE a.name = 'libssl3'",
  q("(a WHERE a.KEY = 'libssl3')<-[e IS DEPENDS]-(b)", "b.KEY AS name, b.version, CC AS c", "SELECT t.name, t.version, t.c, pop.inst FROM GT t LEFT JOIN pop ON pop.name = t.name", 1)),
 ('within 3 steps, by distance, installs', f"SELECT t.len, count(*), sum(pop.inst) FROM (SELECT min(len) AS len, id FROM ({J(3)}) u GROUP BY id) t JOIN v ON v.id = t.id LEFT JOIN pop ON pop.name = v.name GROUP BY t.len",
  q("p = ANY SHORTEST (a WHERE a.KEY = 'libssl3')<-[e IS DEPENDS]-{1,3}(b)", "b.KEY AS name, path_length(p) AS len", "SELECT t.len, count(*), sum(pop.inst) FROM GT t LEFT JOIN pop ON pop.name = t.name GROUP BY t.len", 1)),
 ('any number of steps', None, q("p = ANY SHORTEST (a WHERE a.KEY = 'libssl3')<-[e IS DEPENDS]-+(b)", "b.KEY AS name, path_length(p) AS len", "SELECT t.len, count(*), sum(pop.inst) FROM GT t LEFT JOIN pop ON pop.name = t.name GROUP BY t.len", 1)),
 ('open advisories below firefox-esr, each step of the way', None, q("p = ANY SHORTEST (a WHERE a.KEY = 'firefox-esr')-[e IS DEPENDS|PREDEPENDS]->{1,6}(b) ONE ROW PER STEP (x, y, z)", "b.KEY AS name, b.source AS source, element_number(y) AS n, x.KEY AS x, CCY AS c, z.version AS zv",
  "SELECT c.cve, t.name, t.n, t.x, t.c, t.zv FROM GT t JOIN cve c ON c.source = t.source AND c.status = 'open' AND c.urgency = 'unimportant'", 1)),
 ('triangles of the whole graph, by section', "SELECT a.section, count(*) FROM e x JOIN e y ON y.src = x.dst JOIN e z ON z.src = x.src AND z.dst = y.dst JOIN v a ON a.id = x.src WHERE x.type = 'DEPENDS' AND y.type = 'DEPENDS' AND z.type = 'DEPENDS' GROUP BY a.section",
  None),
]
tri = ("SELECT s, count(*) FROM GRAPH_TABLE (g MATCH (a)-[x{0}]->(b)-[y{0}]->(c), (a)-[z{0}]->(c){1} COLUMNS (a.section AS s)) GROUP BY s")
for name, old, two in Q:
    ways = {}
    if old: ways['pin, joins'] = (pin, ts, old, T, False); ways['the same text'] = (new, ts, old, T, False)
    if two is None: two = (tri.format('', " WHERE x.type = 'DEPENDS' AND y.type = 'DEPENDS' AND z.type = 'DEPENDS'"), tri.format(' IS DEPENDS', ''))
    two = (two[0].replace('CCY', 'y.constr').replace('CC', 'e.constr'), two[1].replace('CCY', 'y.constraint').replace('CC', 'e.constraint'))
    ways['declared graph'] = (new, ts, two[0], T, True); ways['graph'] = (new, gs, two[1], G, False); ways['graph, adjacency'] = (new, adj, two[1], G, False)
    got = {w: [] for w in ways}
    for i in range(n):
        for w in (list(ways) if i % 2 == 0 else list(ways)[::-1]): got[w].append(run(*ways[w]))
    first = next(iter(got.values()))[0][0]
    print(name, f'({len(first) - 1} rows)')
    for w, l in got.items():
        print(f'  {w:18} {statistics.median(x[1] for x in l) * 1000:7.0f} ms  CPU {statistics.median(x[2] for x in l) * 1000:6.0f}  rows and edges read {l[0][3]:8}  {"" if l[0][0] == first else "ANOTHER ANSWER"}')
