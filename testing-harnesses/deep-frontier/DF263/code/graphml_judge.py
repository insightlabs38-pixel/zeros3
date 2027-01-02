#!/usr/bin/env python3
"""A GraphML document of `zeros3 graph graphml`, read by NetworkX and igraph, against the text of `zeros3 graph export`. usage: graphml_judge.py DOC.graphml LINES"""
import sys, json, networkx as nx, igraph
g = nx.read_graphml(sys.argv[1], force_multigraph=True)
V, E = {}, {}
for l in open(sys.argv[2]):
    x = json.loads(l)
    if 'vertex' in x:
        v = x['vertex']; d = {k: y for k, y in v.get('properties', {}).items() if y is not None}
        if v.get('labels'): d['labels'] = ':'.join(v['labels'])
        if v.get('key'): d['_key'] = v['key']
        V[str(v['id'])] = d
    elif 'edge' in x:
        e = x['edge']; d = {k: y for k, y in e.get('properties', {}).items() if y is not None}
        d['type'] = e['type']
        if e.get('key'): d['_key'] = e['key']
        E[str(e['id'])] = (str(e['from']), str(e['to']), d)
bad = sum(1 for k, d in V.items() if g.nodes.get(k) != d) + abs(len(V) - g.number_of_nodes())
n = 0
for a, b, k, d in g.edges(keys=True, data=True):
    n += 1
    x = E[str(d.pop('id', k))]
    bad += (x[0], x[1]) != (a, b) or x[2] != d
i = igraph.Graph.Read_GraphML(sys.argv[1])
print(f'NetworkX {nx.__version__}: {len(V)} nodes, {n} of {len(E)} edges, {bad} different; igraph {igraph.__version__}: {i.vcount()} nodes, {i.ecount()} edges, directed {i.is_directed()}')
