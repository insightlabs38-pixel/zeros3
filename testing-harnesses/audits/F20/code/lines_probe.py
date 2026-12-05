#!/usr/bin/env python3
"""F20 -> F21 gate probe (metadata only): how often would a keep-last-N prune by key have removed a new release's
natural delta base? Packages: every npm package the F18-F20 corpora fetched (chosen by earlier audits for other
reasons, not for this question). For each package, stable versions (no prerelease tag) are ordered by registry
publish time. An arrival's natural base is the highest stable version below it in semver order that was published
before it. Under keep-last-N of the key in publish order, the base is live at arrival iff it is among the N most
recently published stable versions. Output: lines.tsv (package, stable versions, arrivals with a base, base pruned at
N=1,2,3) and lines-arrivals.tsv (per arrival). Only versions and publish times are kept from the registry documents.
usage: python3 -I lines_probe.py OUT_DIR"""
import json, os, re, subprocess, sys
OUT = sys.argv[1]; os.makedirs(OUT, exist_ok=True)
PKGS = ["typescript", "@esbuild/linux-x64", "mime-db", "express", "react", "axios", "commander", "zod", "preact", "immer",
        "yaml", "semver", "sass", "echarts", "@tailwindcss/oxide-linux-x64-gnu", "emoji-datasource", "highlight.js",
        "mathjs", "socket.io", "terser", "cheerio", "postcss", "protobufjs"]
STABLE = re.compile(r"^(\d+)\.(\d+)\.(\d+)$")

def times(pkg):
    cache = os.path.join(OUT, "_times", pkg.replace("/", "_") + ".json")
    if os.path.exists(cache):
        return json.load(open(cache))
    raw = subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "600",
                          f"https://registry.npmjs.org/{pkg.replace('/', '%2f')}"], stdout=subprocess.PIPE, check=True).stdout
    t = {v: ts for v, ts in json.loads(raw).get("time", {}).items() if STABLE.match(v)}
    os.makedirs(os.path.dirname(cache), exist_ok=True)
    json.dump(t, open(cache, "w"))
    return t

rows, arr = [], []
for p in PKGS:
    try:
        t = times(p)
    except Exception as e:
        print("skip", p, e, file=sys.stderr)
        continue
    ver = lambda v: tuple(int(x) for x in STABLE.match(v).groups())
    order = sorted(t, key=lambda v: t[v])
    pruned = {1: 0, 2: 0, 3: 0}; based = 0; cross_major = 0
    for i, v in enumerate(order):
        earlier = order[:i]
        lower = [u for u in earlier if ver(u) < ver(v)]
        if not lower:
            continue
        base = max(lower, key=ver)
        based += 1
        rank = len(earlier) - earlier.index(base)  # 1 = most recently published before v
        for n in pruned:
            if rank > n:
                pruned[n] += 1
        arr.append((p, v, base, rank, ver(v)[0] != ver(base)[0]))
    rows.append((p, len(order), based, pruned[1], pruned[2], pruned[3]))
with open(os.path.join(OUT, "lines.tsv"), "w") as f:
    f.write("package\tstable_versions\tarrivals_with_base\tbase_pruned_keep1\tbase_pruned_keep2\tbase_pruned_keep3\n")
    for r in rows:
        f.write("\t".join(map(str, r)) + "\n")
    tot = [sum(r[i] for r in rows) for i in range(1, 6)]
    f.write(f"ALL\t{tot[0]}\t{tot[1]}\t{tot[2]}\t{tot[3]}\t{tot[4]}\n")
with open(os.path.join(OUT, "lines-arrivals.tsv"), "w") as f:
    f.write("package\tversion\tbase\tbase_publish_rank\tcross_major\n")
    for a in arr:
        f.write("\t".join(map(str, a)) + "\n")
print(open(os.path.join(OUT, "lines.tsv")).read())
