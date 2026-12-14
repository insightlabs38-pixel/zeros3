#!/usr/bin/env python3
"""summ.py W TAG...: one JSON line per step of each tag: the step's receipt plus the remote
(proxy.jsonl) and peer (peerproxy.jsonl) traffic labelled with the step's name."""
import collections, glob, json, os, sys
w = sys.argv[1]
def trace(path):
    t = collections.defaultdict(lambda: collections.Counter())
    if os.path.exists(path):
        for line in open(path):
            try: r = json.loads(line)
            except ValueError: continue
            c = t[r.get("label", "")]
            c[r["m"]] += 1; c["req_b"] += r.get("req_b", 0); c["resp_b"] += r.get("resp_b", 0)
    return t
for tag in sys.argv[2:]:
    o = os.path.join(w, "out", tag)
    rt, pt = trace(os.path.join(o, "proxy.jsonl")), trace(os.path.join(o, "peerproxy.jsonl"))
    for p in sorted(glob.glob(os.path.join(o, "*"))):
        n = os.path.basename(p)
        if "." in n or not os.path.isfile(p): continue
        try: r = json.load(open(p))
        except ValueError: continue
        r = {"tag": tag, "step": n, **r}
        if n in rt: r["remote"] = dict(rt[n])
        if n in pt: r["peer"] = dict(pt[n])
        print(json.dumps(r))
