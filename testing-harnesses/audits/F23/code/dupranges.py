# dupranges.py PROXY_JSONL LABEL: per remote object, total ranged bytes fetched
# vs the size of their union (unique intervals), and how many fetched bytes
# overlapped a range already fetched earlier in the same label.
import json, sys, collections
log, label = sys.argv[1], sys.argv[2]
per = collections.defaultdict(list)
for l in open(log):
    d = json.loads(l)
    if d.get("label") != label or d.get("m") != "GET" or not d.get("range"):
        continue
    a, z = d["range"].split("=")[1].split("-")
    per[d["path"]].append((float(d["t0"]), int(a), int(z) + 1, d.get("infl", 0)))
tot = uniq = again = 0
for path, rs in per.items():
    rs.sort()
    seen = []  # union kept as sorted, merged list
    for t, a, z, _ in rs:
        tot += z - a
        ov = 0
        for s, e in seen:
            ov += max(0, min(z, e) - max(a, s))
        again += ov
        seen.append((a, z)); seen.sort()
        m = []
        for s, e in seen:
            if m and s <= m[-1][1]:
                m[-1] = (m[-1][0], max(m[-1][1], e))
            else:
                m.append((s, e))
        seen = m
    uniq += sum(e - s for s, e in seen)
print(json.dumps({"label": label, "objects": len(per), "fetched": tot, "unique": uniq, "refetched": again, "ratio": round(tot / max(uniq, 1), 3)}))
