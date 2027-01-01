#!/usr/bin/env python3
"""Makes graphs and traces of public data, and the oracle's view of them, without the engine.

  data.py ldbc DIR OUT      LDBC SNB Interactive v1, CsvBasic, LongDateFormatter: OUT/ldbc.jsonl (schema and elements), OUT/ldbc.updates (the update streams in order of time, a batch a line)
  data.py reddit TSV OUT    SNAP soc-redditHyperlinks-title: OUT/reddit.jsonl, a parallel multigraph with times and texts
Text of elements: lines that `zeros3 graph import` takes. Vertices have keys (Person:933), edges are in the order of the files.
"""
import glob, json, os, sys, datetime, random
kind, src, out = sys.argv[1:4]; os.makedirs(out, exist_ok=True)
def ts(ms): return (datetime.datetime(1970, 1, 1) + datetime.timedelta(milliseconds=int(ms))).isoformat() + "Z"
D = lambda o: json.dumps(o, ensure_ascii=False, separators=(",", ":"))
P = lambda n, t, null=False: {"name": n, "type": t, **({"nullable": True} if null else {})}

def ldbc():
    vp = [P("id", "uint64"), P("name", "text"), P("url", "text"), P("type", "text"), P("firstName", "text"), P("lastName", "text"), P("gender", "text"), P("birthday", "timestamp"), P("creationDate", "timestamp"), P("locationIP", "text"),
          P("browserUsed", "text"), P("title", "text"), P("imageFile", "text"), P("language", "text"), P("content", "text"), P("length", "int32"), P("email", "text"), P("speaks", "text")]
    labels = ["Person", "Post", "Comment", "Forum", "Tag", "TagClass", "Place", "Organisation"]
    T = lambda n, a, b, **k: {"name": n, "from": a, "to": b, **k}
    types = [T("knows", ["Person"], ["Person"], undirected=True, unique=True, no_loops=True, requires=["creationDate"]), T("likes", ["Person"], ["Post", "Comment"], unique=True), T("hasCreator", ["Post", "Comment"], ["Person"], unique=True), T("replyOf", ["Comment"], ["Post", "Comment"], unique=True),
             T("containerOf", ["Forum"], ["Post"], unique=True), T("hasMember", ["Forum"], ["Person"], unique=True), T("hasModerator", ["Forum"], ["Person"], unique=True), T("hasTag", ["Post", "Comment", "Forum"], ["Tag"], unique=True), T("hasInterest", ["Person"], ["Tag"], unique=True),
             T("isLocatedIn", ["Person", "Post", "Comment", "Organisation"], ["Place"], unique=True), T("isPartOf", ["Place"], ["Place"]), T("isSubclassOf", ["TagClass"], ["TagClass"]), T("hasType", ["Tag"], ["TagClass"]), T("studyAt", ["Person"], ["Organisation"]), T("workAt", ["Person"], ["Organisation"])]
    ep = [P("creationDate", "timestamp"), P("classYear", "int32"), P("workFrom", "int32")]
    w = open(out + "/ldbc.jsonl", "w"); w.write(D({"graph": 1, "vertex_properties": vp, "labels": [{"name": l, "requires": ["id"]} for l in labels], "edge_properties": ep, "types": types}) + "\n")
    def rows(n):
        for f in sorted(glob.glob(src + "/*/" + n + "_0_0.csv")):
            with open(f, encoding="utf-8") as h:
                head = h.readline().rstrip("\n").split("|")
                for l in h: yield head, l.rstrip("\n").split("|")
    multi = {}
    for n, p in (("person_email_emailaddress", "email"), ("person_speaks_language", "speaks")):
        for _, r in rows(n): multi.setdefault((p, r[0]), []).append(r[1])
    nv = ne = 0
    def vprops(head, r):
        d = {}
        for h, v in zip(head, r):
            if v == "" and h in ("imageFile", "content", "language"): continue  # what the files leave out
            d[h] = int(v) if h in ("id", "length") else ts(v) if h in ("birthday", "creationDate") else v
        return d
    for l in labels:
        for head, r in rows(l.lower()):
            d = vprops(head, r)
            if l == "Person":
                for p in ("email", "speaks"):
                    if (p, r[0]) in multi: d[p] = ";".join(multi[p, r[0]])
            w.write(D({"vertex": {"key": l + ":" + r[0], "labels": [l], "properties": d}}) + "\n"); nv += 1
    up = {x.lower(): x for x in labels}
    for f in sorted(glob.glob(src + "/*/*_*_*_0_0.csv")):
        a, rel, b = os.path.basename(f)[:-8].split("_")
        if b in ("emailaddress", "language"): continue
        for head, r in rows(a + "_" + rel + "_" + b):
            e = {"type": rel, "from": up[a] + ":" + r[0], "to": up[b] + ":" + r[1]}
            if len(r) > 2: e["properties"] = {"workFrom" if rel == "workAt" else "classYear" if rel == "studyAt" else "creationDate": int(r[2]) if rel in ("workAt", "studyAt") else ts(r[2])}
            w.write(D({"edge": e}) + "\n"); ne += 1
    print("ldbc", nv, ne)
    ev = []
    for f in glob.glob(src + "/updateStream_0_0_*.csv"):
        for i, l in enumerate(open(f, encoding="utf-8")):
            r = l.rstrip("\n").split("|"); ev.append((int(r[0]), f, i, int(r[2]), r[3:]))
    ev.sort(key=lambda x: x[:3]); u = open(out + "/ldbc.updates", "w"); nops = 0
    V = lambda key, lab, p: {"op": "insert", "vertex": {"key": key, "labels": [lab], "properties": p}}
    def E(t, a, b, **p): return {"op": "insert", "edge": {"type": t, "from": a, "to": b, **({"properties": p} if p else {})}}
    rnd = random.Random(260); gone = set(); live = []; batch = []
    for _, _, _, t, r in ev:
        if t == 1:
            k = "Person:" + r[0]; p = {"id": int(r[0]), "firstName": r[1], "lastName": r[2], "gender": r[3], "birthday": ts(r[4]), "creationDate": ts(r[5]), "locationIP": r[6], "browserUsed": r[7]}
            if r[9]: p["speaks"] = r[9]
            if r[10]: p["email"] = r[10]
            ops = [V(k, "Person", p), E("isLocatedIn", k, "Place:" + r[8])] + [E("hasInterest", k, "Tag:" + x) for x in r[11].split(";") if x]
            for s, ty, pn in ((r[12], "studyAt", "classYear"), (r[13], "workAt", "workFrom")): ops += [E(ty, k, "Organisation:" + x.split(",")[0], **{pn: int(x.split(",")[1])}) for x in s.split(";") if x]
        elif t in (2, 3): ops = [E("likes", "Person:" + r[0], ("Post:" if t == 2 else "Comment:") + r[1], creationDate=ts(r[2]))]
        elif t == 4: k = "Forum:" + r[0]; ops = [V(k, "Forum", {"id": int(r[0]), "title": r[1], "creationDate": ts(r[2])}), E("hasModerator", k, "Person:" + r[3])] + [E("hasTag", k, "Tag:" + x) for x in r[4].split(";") if x]
        elif t == 5: ops = [E("hasMember", "Forum:" + r[1], "Person:" + r[0], creationDate=ts(r[2]))]
        elif t == 6:
            k = "Post:" + r[0]; p = {"id": int(r[0]), "creationDate": ts(r[2]), "locationIP": r[3], "browserUsed": r[4], "length": int(r[7])}
            for n, x in (("imageFile", r[1]), ("language", r[5]), ("content", r[6])):
                if x: p[n] = x
            ops = [V(k, "Post", p), E("hasCreator", k, "Person:" + r[8]), E("containerOf", "Forum:" + r[9], k), E("isLocatedIn", k, "Place:" + r[10])] + [E("hasTag", k, "Tag:" + x) for x in r[11].split(";") if x]
        elif t == 7:
            k = "Comment:" + r[0]; to = "Post:" + r[8] if r[8] != "-1" else "Comment:" + r[9]; p = {"id": int(r[0]), "creationDate": ts(r[1]), "locationIP": r[2], "browserUsed": r[3], "length": int(r[5])}
            if r[4]: p["content"] = r[4]
            ops = [V(k, "Comment", p), E("hasCreator", k, "Person:" + r[6]), E("replyOf", k, to), E("isLocatedIn", k, "Place:" + r[7])] + [E("hasTag", k, "Tag:" + x) for x in r[10].split(";") if x]
        else: ops = [E("knows", "Person:" + r[0], "Person:" + r[1], creationDate=ts(r[2]))]
        ends = {x for o in ops if "edge" in o for x in (o["edge"]["from"], o["edge"]["to"])}
        if ends & gone:  # of a message that the trace deleted
            gone |= {o["vertex"]["key"] for o in ops if "vertex" in o}; continue
        if t in (6, 7): live.append(k)
        batch.append(ops); nops += len(ops)
        if len(batch) % 40 == 0 and len(live) > 50:  # the streams only insert: a message goes now and then, with its likes and replies' edges
            k = live.pop(rnd.randrange(len(live))); gone.add(k); batch.append([{"op": "delete", "vertex": {"key": k}, "cascade": True}]); nops += 1
    for b in batch: u.write(D(b) + "\n")
    print("updates", len(batch), nops, "deleted", sum(1 for b in batch if b[0]["op"] == "delete"))

def reddit():
    w = open(out + "/reddit.jsonl", "w"); seen = {}; es = []
    with open(src, encoding="utf-8") as h:
        h.readline()
        for l in h:
            a, b, post, at, s, _ = l.rstrip("\n").split("\t"); seen.setdefault(a, 0); seen.setdefault(b, 0)
            es.append({"type": "link", "from": a, "to": b, "properties": {"post": post, "at": at.replace(" ", "T") + "Z", "sentiment": int(s)}})
    w.write(D({"graph": 1, "vertex_properties": [], "labels": [], "edge_properties": [P("post", "text"), P("at", "timestamp"), P("sentiment", "int32")], "types": [{"name": "link"}]}) + "\n")
    for k in seen: w.write(D({"vertex": {"key": k}}) + "\n")
    for e in es: w.write(D({"edge": e}) + "\n")
    print("reddit", len(seen), len(es), "pairs", len({(e["from"], e["to"]) for e in es}), "loops", sum(e["from"] == e["to"] for e in es))
{"ldbc": ldbc, "reddit": reddit}[kind]()
