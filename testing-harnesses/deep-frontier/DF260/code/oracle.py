#!/usr/bin/env python3
"""The same graph and trace in NetworkX, compared with what the engine's text says.

  oracle.py ELEMENTS [UPDATES] TEXT [N]    ELEMENTS and UPDATES as data.py writes them, TEXT what `zeros3 graph export` or zgr.py gave; N batches of UPDATES

NetworkX keeps its own rules for parallel edges, loops and what goes with a vertex; IDs are compared too: both give them in order.
"""
import json, sys, networkx as nx
args = sys.argv[1:]; n = int(args.pop()) if args[-1].isdigit() else None; elements, text = args[0], args[-1]; updates = args[1] if len(args) == 3 else None
g = nx.MultiDiGraph(); key, nextid = {}, [0, 0]; und = set(); edges = {}
def vertex(v):
    i = nextid[0]; nextid[0] += 1; assert v["key"] not in key; key[v["key"]] = i; g.add_node(i, key=v["key"], labels=v.get("labels", []), p=v.get("properties", {}))
def edge(e):
    i = nextid[1]; nextid[1] += 1; a, b = key[e["from"]], key[e["to"]]; assert a in g and b in g; g.add_edge(a, b, key=i, type=e["type"], p=e.get("properties", {}))
for l in open(elements, encoding="utf-8"):
    o = json.loads(l)
    if "vertex" in o: vertex(o["vertex"])
    elif "edge" in o: edge(o["edge"])
    else: schema = o
if updates:
    for k, l in enumerate(open(updates, encoding="utf-8")):
        if k == n: break
        for o in json.loads(l):
            if o["op"] == "delete": g.remove_node(key.pop(o["vertex"]["key"]))  # with all its edges
            elif "vertex" in o: vertex(o["vertex"])
            else: edge(o["edge"])
types = {t["name"]: i for i, t in enumerate(schema["types"])}
def norm(p):  # what JSON writes in more than one way
    return {k: v.replace(".000Z", "Z").rstrip("Z").rstrip("0") if isinstance(v, str) and "T" in v and v.endswith("Z") and "." in v else v for k, v in p.items()}
nv = ne = 0; last = (-1,) * 4
for l in open(text, encoding="utf-8"):
    o = json.loads(l)
    if "vertex" in o:
        v = o["vertex"]; w = g.nodes[v["id"]]; nv += 1
        assert (v.get("key"), v.get("labels", []), norm(v.get("properties", {}))) == (w["key"], w["labels"], norm(w["p"])), (v, w)
    elif "edge" in o:
        e = o["edge"]; w = g.edges[e["from"], e["to"], e["id"]]; ne += 1; at = (e["from"], types[e["type"]], e["to"], e["id"])
        assert e["type"] == w["type"] and norm(e.get("properties", {})) == norm(w["p"]), (e, w); assert at > last, "order"; last = at
assert (nv, ne) == (g.number_of_nodes(), g.number_of_edges()), (nv, ne, g)
print("equal: %d vertices, %d edges, %d parallel, %d loops" % (nv, ne, ne - sum(1 for _ in nx.DiGraph(g).edges), nx.number_of_selfloops(g)))
