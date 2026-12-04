#!/usr/bin/env python3
"""Per-family lane table from run_matrix output: final authoritative allocation, saving vs the family's CDC lane,
optimize CPU, encodes, current/history read medians (F18_READ_REPEAT), exactness. usage: fam_summary.py matrix.jsonl"""
import json, sys, collections
L = collections.OrderedDict()
for line in open(sys.argv[1]):
    d = json.loads(line)
    lab = d.get("label")
    if not lab: continue
    e = L.setdefault(lab, {"read": {}})
    ph = d.get("phase")
    if ph == "authority:optimize":
        e["cpu"], e["wall"], e["rss"] = d["cpu_s"], d["wall_s"], d["maxrss_kb"] // 1024
        e["enc"] = d.get("report", {}).get("encodes")
    elif ph == "verify":
        e["final"], e["verify"] = d["alloc_auth"], d.get("verify_tail", ["?"])[-1].split()[-1]
    elif d.get("kind") == "F18_READ":
        e["read"][d["set"]] = d
print(f"{'label':16}{'final B':>12}{'vs cdc':>8}{'cpu s':>7}{'enc':>6}{'cur med ms':>11}{'hist med ms':>12}{'bad':>5} verify")
cdc = {}
for lab, e in L.items():
    fam = lab.split(":")[0]
    if lab.endswith(":cdc"): cdc[fam] = e.get("final")
    c, h = e["read"].get("current", {}), e["read"].get("history", {})
    bad = sum(x.get("mismatch", 0) + x.get("read_errors", 0) for x in e["read"].values())
    base = cdc.get(fam)
    sv = f"{100*(1-e['final']/base):6.1f}%" if base and e.get("final") else "-"
    print(f"{lab:16}{e.get('final',0):>12,}{sv:>8}{e.get('cpu',0):7.1f}{str(e.get('enc','-')):>6}"
          f"{1000*c.get('wall_med_s',0):11.1f}{1000*h.get('wall_med_s',0):12.1f}{bad:5} {e.get('verify','-')}")
