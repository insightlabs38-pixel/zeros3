#!/usr/bin/env python3
"""DF41 chronological trace (adapted from F19 make_trace.py, audit/df-f7-f14 4e8644d; adds split h41 with several
window families): turns a fetched manifest into an ordered operation list (put / delete / prune) with
epochs, so a store sees objects as they would arrive online. Deterministic (seeded); no future information is
encoded in the ops themselves (lanes only see the prefix they have executed).
usage: python3 -I make_trace.py MANIFEST.tsv SPLIT OUT.tsv [EPOCHS]
Patterns (per split config below):
  controls     unrelated overwrites (rnd and small files paired on one key), one identical same-key re-PUT
  V families   one key per family (fam/<file>), overwritten version by version (history retained), versions spread
               evenly over the epochs; one family also publishes each version under fam/rel/<ver>/<file> (identical
               content under a second key); one family rolls back once (an earlier version re-PUT as current);
               one family keeps a sliding window of 2 historical versions (prune after every epoch from epoch 3)
  C families   collections arrive in per-package bursts at seeded epochs; tgz, rnd and small spread over epochs
  deletes      late in the trace: the second version's rel/ key and two collection objects
Output columns: seq epoch op key family name size sha256 arg"""
import random, sys
from collections import defaultdict
MAN, SPLIT, OUT = sys.argv[1:4]
E = int(sys.argv[4]) if len(sys.argv) > 4 else 8
CFG = {"dev": dict(alias="mime-json", rollback="ts-js", window="esb-elf", seed=1901),
       "holdout": dict(alias="e2c-json", rollback="ng-mjs", window="pdfw-js", seed=1902),
       "h41": dict(alias="mdi-json", rollback="sass-js", window=["rsp-node", "esw-wasm", "sass-js", "mdi-json"], seed=4102)}
cfg = CFG[SPLIT]
rows = [l.rstrip("\n").split("\t") for l in open(MAN)][1:]
r = random.Random(cfg["seed"])
fams = defaultdict(list)
for fam, split, kind, name, size, sha in rows:
    fams[fam].append((kind, name, int(size), sha))
ep = defaultdict(list)  # epoch -> list of groups (each group: list of ops kept contiguous)
def vkey(fam, name):
    return f"{fam}/{name.split('@')[0]}"
for fam, objs in fams.items():
    kind = objs[0][0]
    if kind == "V":
        n = len(objs)
        for i, (k, name, size, sha) in enumerate(objs):
            e = round(i * (E - 1) / max(1, n - 1))
            g = [("put", vkey(fam, name), fam, name, size, sha, "")]
            if fam == cfg["alias"]:
                ver = name.split("@", 1)[1]
                g.append(("put", f"{fam}/rel/{ver}/{name.split('@')[0]}", fam, name, size, sha, ""))
            if fam == cfg["alias"] and i == 4:  # identical-overwrite control: the same content PUT twice in a row
                g.append(g[0][:6] + ("identical",))
            ep[e].append(g)
            if fam == cfg["rollback"] and i == 3:
                pk, pname, psize, psha = objs[2]
                ep[min(E - 1, e + 1)].insert(0, [("put", vkey(fam, pname), fam, pname, psize, psha, "rollback")])
    elif fam in ("rnd", "small"):
        # unrelated-overwrite control: consecutive files share a key (key-NN), the second overwrites the first
        for i, (k, name, size, sha) in enumerate(objs):
            ep[(i // 2) % E].append([("put", f"{fam}/key-{i // 2:03d}.bin", fam, name, size, sha, "")])
    elif fam == "tgz":
        for (k, name, size, sha) in objs:
            ep[r.randrange(E)].append([("put", f"{fam}/{name}", fam, name, size, sha, "")])
    else:  # collections: one burst per package
        pk = defaultdict(list)
        for (k, name, size, sha) in objs:
            pk[name.split("/", 1)[0]].append(("put", f"{fam}/{name}", fam, name, size, sha, ""))
        for p in sorted(pk):
            ep[r.randrange(E)].append(pk[p])
ops = []
for e in range(E):
    groups = ep[e]
    head = [g for g in groups if g[0][6] == "rollback"]
    rest = [g for g in groups if g[0][6] != "rollback"]
    r.shuffle(rest)
    for g in head + rest:
        ops += [(e,) + o for o in g]
    if cfg["window"] and e >= 3:
        for wf in ([cfg["window"]] if isinstance(cfg["window"], str) else cfg["window"]):
            ops.append((e, "prune", vkey(wf, fams[wf][0][1]), wf, "", 0, "", "keep_last=2"))
# deletes in the last epoch, after its puts: the second version's rel/ key and two collection objects
last = E - 1
if cfg["alias"]:
    v1 = fams[cfg["alias"]][1][1]
    ops.append((last, "delete", f"{cfg['alias']}/rel/{v1.split('@',1)[1]}/{v1.split('@')[0]}", cfg["alias"], v1, 0, "", ""))
colls = [o for o in ops if o[1] == "put" and fams[o[3]][0][0] == "C" and o[3] not in ("rnd", "small", "tgz")]
for o in r.sample(colls, min(2, len(colls))):
    ops.append((last, "delete", o[2], o[3], o[4], 0, "", ""))
with open(OUT, "w") as f:
    f.write("seq\tepoch\top\tkey\tfamily\tname\tsize\tsha256\targ\n")
    for i, o in enumerate(ops):
        f.write("\t".join(map(str, (i,) + o)) + "\n")
print(len(ops), "ops,", sum(1 for o in ops if o[1] == "put"), "puts")
