#!/usr/bin/env python3
"""Replays a trace (trace.py) without the engine and says with NetworkX what is true after each of some batches at some instants, then compares.

  oracle.py TRACE.events.jsonl clip|ignore ANSWERS...     ANSWERS: files of the lab, each {"batches":N,"at":TEXT,"summary":{..},"vertices":{KEY:[out,in,neighbors,triangles,least key of its component]},"edges":[keys valid then]}
Of an element counts the event of the greatest revision among those that came, whatever their order. Exit 1 at the first difference.
"""
import sys, json, collections, networkx as nx
trace, ends, files = sys.argv[1], sys.argv[2], sys.argv[3:]
ask = collections.defaultdict(list)
for f in files: a = json.load(open(f)); ask[a["batches"]].append((f, a))
V, E, done = {}, {}, 0
def holds(iv, t): return iv is not None and (iv[0] is None or iv[0] <= t) and (iv[1] is None or t < iv[1])  # texts of one form order as times
types = {t["name"]: t.get("undirected", False) for t in json.load(open(trace.replace("events.jsonl", "schema.json")))["types"]}
def judge(name, a):
    t = a["at"]; out, inn, pairs = collections.Counter(), collections.Counter(), set(); keys = []
    for k, (rev, e, iv) in E.items():
        if not holds(iv, t): continue
        u, v = e["from"], e["to"]
        if ends == "clip" and not all(holds(V[x][2], t) if x in V else True for x in (u, v)): continue
        keys.append(k); out[u] += 1; inn[v] += 1
        if types[e["type"]] and u != v: out[v] += 1; inn[u] += 1
        if u != v: pairs.add((min(u, v), max(u, v)))
    G = nx.Graph(); G.add_nodes_from(out.keys() | inn.keys()); G.add_edges_from(pairs)
    tri, comp, n = nx.triangles(G), {}, 0
    for c in nx.connected_components(G):
        n += 1; m = min(c)
        for x in c: comp[x] = m
    want = {x: [out[x], inn[x], G.degree(x), tri[x], comp[x]] for x in G}
    wedges = sum(d * (d - 1) // 2 for _, d in G.degree())
    s = {"edges": len(keys), "pairs": len(pairs), "vertices": len(want), "triangles": sum(tri.values()) // 3, "components": n, "wedges": wedges}
    bad = [k for k in s if a["summary"].get(k, 0) != s[k]]
    if bad: sys.exit(f"{name}: summary {bad}: {a['summary']} and not {s}")
    if a["vertices"] != want: sys.exit(f"{name}: vertices {[(k, a['vertices'].get(k), want.get(k)) for k in a['vertices'].keys() | want.keys() if a['vertices'].get(k) != want.get(k)][:5]}")
    if a.get("edges") is not None and sorted(a["edges"]) != sorted(keys): sys.exit(f"{name}: edges {sorted(set(a['edges']) ^ set(keys))[:5]}")
    print("equal", name.split("/")[-1], "batches", a["batches"], "at", t, s, flush=True)
for l in open(trace):
    x = json.loads(l)
    if "batch" in x:
        done += 1
        for f, a in ask[done]: judge(f, a)
        if done >= max(ask): break
        continue
    side, el = (V, x["vertex"]) if "vertex" in x else (E, x["edge"])
    iv = None if x.get("retract") else x["valid"]
    if el["key"] not in side or side[el["key"]][0] < x["rev"]: side[el["key"]] = (x["rev"], el, iv)
