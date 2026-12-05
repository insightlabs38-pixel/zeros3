#!/usr/bin/env python3
"""F20 chronological lifecycle trace: a fetched manifest (fetch_f19.py / fetch_f20.py layout) becomes an ordered list
of put / delete / prune ops over E epochs (default 24). Deterministic (seeded). Maintenance and software events are not
in the trace: the lane driver (run_lane.py) schedules them per epoch, identically for every lane.

Phases (E = 24):
  0..13   arrivals: each V family's versions except its last spread evenly; collections arrive per package in
          seeded bursts; rnd/small unrelated-overwrite pairs and tgz spread
  14      idle (no ops)
  15      one collection package deleted (all its files); one V family's alias keys deleted (rel/ copies)
  16      keep-last-2 prune of every V key
  17      idle
  18      recurrence: the deleted package's exact files return under their old keys; the alias family's first
          version returns under a new key (exact content seen before, absent since 15)
  19      the held-back last version of each V family arrives (new content after the maintenance events)
  20      unrelated churn: half the rnd keys overwritten with the other half's content (recurrence of bytes)
  21..23  idle
Output columns: seq epoch op key family name size sha256 arg
usage: python3 -I make_trace_f20.py MANIFEST.tsv SPLIT OUT.tsv [EPOCHS=24]"""
import random, sys
from collections import defaultdict
MAN, SPLIT, OUT = sys.argv[1:4]
E = int(sys.argv[4]) if len(sys.argv) > 4 else 24
assert E == 24, "phase layout assumes 24 epochs"
CFG = {"dev": dict(alias="mime-json", seed=2001), "holdout": dict(alias=None, seed=2002)}
cfg = CFG[SPLIT]
rows = [l.rstrip("\n").split("\t") for l in open(MAN)][1:]
r = random.Random(cfg["seed"])
fams = defaultdict(list)
for fam, split, kind, name, size, sha in rows:
    fams[fam].append((kind, name, int(size), sha))
ep = defaultdict(list)
ARR = 14  # arrival epochs 0..13
def vkey(fam, name):
    return f"{fam}/{name.split('@')[0]}"
vfams = [f for f, o in fams.items() if o[0][0] == "V"]
alias = cfg["alias"] or (sorted(vfams, key=lambda f: sum(x[2] for x in fams[f]))[0] if vfams else None)
cfams = sorted(f for f, o in fams.items() if o[0][0] == "C" and f not in ("rnd", "small", "tgz"))
pkgs = {}
for fam in cfams:
    pk = defaultdict(list)
    for (k, name, size, sha) in fams[fam]:
        pk[name.split("/", 1)[0]].append(("put", f"{fam}/{name}", fam, name, size, sha, ""))
    pkgs[fam] = pk
gone_pkg = None
if cfams:
    fam0 = cfams[0]
    gone_pkg = (fam0, sorted(pkgs[fam0])[len(pkgs[fam0]) // 2])
for fam in vfams:
    objs = fams[fam]
    n = len(objs) - 1  # the last version is held back to epoch 19
    for i, (k, name, size, sha) in enumerate(objs[:-1]):
        e = round(i * (ARR - 1) / max(1, n - 1))
        g = [("put", vkey(fam, name), fam, name, size, sha, "")]
        if fam == alias:
            ver = name.split("@", 1)[1]
            g.append(("put", f"{fam}/rel/{ver}/{name.split('@')[0]}", fam, name, size, sha, ""))
        ep[e].append(g)
    k, name, size, sha = objs[-1][0], objs[-1][1], objs[-1][2], objs[-1][3]
    g = [("put", vkey(fam, name), fam, name, size, sha, "")]
    if fam == alias:
        ver = name.split("@", 1)[1]
        g.append(("put", f"{fam}/rel/{ver}/{name.split('@')[0]}", fam, name, size, sha, ""))
    ep[19].append(g)
    ep[16].append([("prune", vkey(fam, name), fam, "", 0, "", "2")])
for fam in ("rnd", "small"):
    for i, (k, name, size, sha) in enumerate(fams.get(fam, [])):
        ep[(i // 2) % ARR].append([("put", f"{fam}/key-{i // 2:03d}.bin", fam, name, size, sha, "")])
for (k, name, size, sha) in fams.get("tgz", []):
    ep[r.randrange(ARR)].append([("put", f"tgz/{name}", "tgz", name, size, sha, "")])
for fam in cfams:
    for p in sorted(pkgs[fam]):
        ep[r.randrange(ARR)].append(pkgs[fam][p])
if gone_pkg:
    fam, p = gone_pkg
    ep[15].append([("delete", o[1], fam, o[3], 0, "", "") for o in pkgs[fam][p]])
    ep[18].append([o[:6] + ("recur",) for o in pkgs[fam][p]])
if alias:
    objs = fams[alias]
    ep[15].append([("delete", f"{alias}/rel/{o[1].split('@', 1)[1]}/{o[1].split('@')[0]}", alias, o[1], 0, "", "")
                   for o in objs[:-1]])
    k, name, size, sha = objs[0]
    ep[18].append([("put", f"{alias}/back/{name.split('@')[0]}", alias, name, size, sha, "recur")])
rnd = fams.get("rnd", [])
if rnd:
    h = len(rnd) // 2
    ep[20].append([("put", f"rnd/key-{i // 2:03d}.bin", "rnd", rnd[(i + h) % len(rnd)][1], rnd[(i + h) % len(rnd)][2],
                    rnd[(i + h) % len(rnd)][3], "churn") for i in range(0, len(rnd), 2)])
ops = []
for e in range(E):
    groups = ep[e]
    r.shuffle(groups)
    for g in groups:
        for op in g:
            ops.append((e,) + op)
with open(OUT, "w") as f:
    f.write("seq\tepoch\top\tkey\tfamily\tname\tsize\tsha256\targ\n")
    for i, o in enumerate(ops):
        e, op, key, fam, name, size, sha, arg = o
        f.write(f"{i}\t{e}\t{op}\t{key}\t{fam}\t{name}\t{size}\t{sha}\t{arg}\n")
cnt = defaultdict(int)
for o in ops:
    cnt[(o[0], o[1])] += 1
print(len(ops), "ops;", " ".join(f"e{e}:{sum(v for (x, _), v in cnt.items() if x == e)}" for e in range(E)))
