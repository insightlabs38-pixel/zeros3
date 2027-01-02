#!/usr/bin/env python3
"""Makes traces of temporal graphs from public data, without the engine: DIR/NAME.schema.json and DIR/NAME.events.jsonl, an event a line, {"batch":true} where one ends.

  trace.py caida  as-caida/        OUT   122 maps of the internet's autonomous systems, 2004-2007: links come, go and come back; a batch a map
  trace.py hepph  cit-HepPh dates  OUT   citations from the citing paper's date on, papers from theirs on; a batch a month of dates
  trace.py math   sx-mathoverflow  OUT   answers and comments, each valid for 90 days; batches of 2000
  trace.py mess   EVENTS SEED      OUT   a trace as a bad network brings it: 5% late by up to 20 batches, 3% twice, 2% corrected later, 1% taken back, a third of those said again
"""
import sys, json, glob, os, random, re
from datetime import datetime, timezone, timedelta
D = lambda o: json.dumps(o, separators=(",", ":"))
def day(s): return datetime.strptime(s, "%Y-%m-%d").strftime("%Y-%m-%dT00:00:00Z")
def sec(n): return datetime.fromtimestamp(n, timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
P = [{"name": "valid_from", "type": "timestamp"}, {"name": "valid_to", "type": "timestamp"}, {"name": "rev", "type": "int64"}]
def schema(out, name, types, more=[]):
    open(f"{out}/{name}.schema.json", "w").write(D({"vertex_properties": P, "labels": [], "edge_properties": P + more, "types": types}) + "\n")
def edge(k, t, a, b, rev, f, to): return D({"edge": {"key": k, "type": t, "from": a, "to": b}, "rev": rev, "valid": [f, to]}) + "\n"
END = D({"batch": True}) + "\n"
kind = sys.argv[1]; out = sys.argv[-1]; os.makedirs(out, exist_ok=True)
if kind == "caida":
    schema(out, "caida", [{"name": "customer"}, {"name": "peer", "undirected": True}, {"name": "sibling", "undirected": True}])
    w = open(f"{out}/caida.events.jsonl", "w"); live = {}; times = {}; n = 0
    for f in sorted(glob.glob(sys.argv[2] + "/as-caida*.txt")):
        d = re.search(r"caida(\d{4})(\d\d)(\d\d)", f).groups(); at = "-".join(d) + "T00:00:00Z"; now = set()
        for l in open(f):
            if l[0] == "#": continue
            a, b, r = l.split()
            if r == "1": continue  # the other side says it as -1
            if r == "-1": now.add(("customer", a, b))
            elif int(a) < int(b): now.add(("peer" if r == "0" else "sibling", a, b))
        for e in sorted(live.keys() - now):
            k, since = live.pop(e); w.write(edge(k, *e, 2, since, at)); n += 1
        for e in sorted(now - live.keys()):
            times[e] = times.get(e, 0) + 1; k = "-".join(e) + "#%d" % times[e]; live[e] = (k, at); w.write(edge(k, *e, 1, at, None)); n += 1
        w.write(END)
    print("caida", n, "events,", len(times), "links,", sum(1 for x in times.values() if x > 1), "came back")
elif kind == "hepph":
    schema(out, "hepph", [{"name": "cites"}])
    date = {}
    for l in open(sys.argv[3]):
        if l[0] != "#":
            p, d = l.split(); p = p[2:] if p.startswith("11") and len(p) > 7 else p; p = str(int(p)); date[p] = min(date.get(p, d), d)
    by = {}
    for l in open(sys.argv[2]):
        if l[0] != "#":
            a, b = l.split()
            if a in date: by.setdefault(date[a][:7], []).append((date[a], a, b))
    papers = {}
    for p, d in date.items(): papers.setdefault(d[:7], []).append((d, p))
    w = open(f"{out}/hepph.events.jsonl", "w"); n = 0
    for m in sorted(set(by) | set(papers)):
        for d, p in sorted(papers.get(m, [])): w.write(D({"vertex": {"key": p}, "rev": 1, "valid": [day(d), None]}) + "\n"); n += 1
        for d, a, b in sorted(by.get(m, [])): w.write(edge(a + ">" + b, "cites", a, b, 1, day(d), None)); n += 1
        w.write(END)
    print("hepph", n, "events")
elif kind == "math":
    schema(out, "math", [{"name": "wrote"}]); w = open(f"{out}/math.events.jsonl", "w"); n = 0
    rows = sorted((int(l.split()[2]), i, *l.split()[:2]) for i, l in enumerate(open(sys.argv[2])))
    for t, i, a, b in rows:
        w.write(edge("m%d" % i, "wrote", a, b, 1, sec(t), sec(t + 90 * 86400))); n += 1
        if n % 2000 == 0: w.write(END)
    w.write(END); print("math", n, "events")
elif kind == "mess":
    src, rnd = sys.argv[2], random.Random(int(sys.argv[3])); name = os.path.basename(src).split(".")[0] + "-mess"
    batches = [[]]
    for l in open(src):
        if l == END: batches.append([])
        else: batches[-1].append(json.loads(l))
    if not batches[-1]: batches.pop()
    last = len(batches) - 1; put = [[] for _ in batches]; revs = {}
    def shift(s, days): return (datetime.strptime(s, "%Y-%m-%dT%H:%M:%SZ") + timedelta(days=days)).strftime("%Y-%m-%dT%H:%M:%SZ")
    for i, b in enumerate(batches):  # revisions of the source go on in steps of 10, what is made here stands between them
        for e in b:
            e = {**e, "rev": e["rev"] * 10}; at = i
            if rnd.random() < .05: at = min(last, i + rnd.randint(1, 20))
            put[at].append(e)
            if rnd.random() < .03: put[min(last, at + rnd.choice([0, 0, 1, 7]))].append(e)
            x = rnd.random()
            if "edge" not in e: continue
            if x < .02 and e["valid"][0]:
                put[min(last, i + rnd.randint(0, 9))].append({**e, "rev": e["rev"] + 3, "valid": [shift(e["valid"][0], -rnd.randint(1, 40)), e["valid"][1]]})
            elif x < .03:
                put[min(last, i + rnd.randint(0, 9))].append({"edge": e["edge"], "rev": e["rev"] + 5, "retract": True})
                if x < .0233: put[min(last, i + rnd.randint(0, 30))].append({**e, "rev": e["rev"] + 7})
    w = open(f"{out}/{name}.events.jsonl", "w"); n = 0
    for b in put:
        rnd.shuffle(b)
        for e in b: w.write(D(e) + "\n"); n += 1
        w.write(END)
    open(f"{out}/{name}.schema.json", "w").write(open(src.replace("events.jsonl", "schema.json")).read()); print(name, n, "events", len(put), "batches")
