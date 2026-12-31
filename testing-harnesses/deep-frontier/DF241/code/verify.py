#!/usr/bin/env python3
"""DF241 lab check, independent of the engine's planner: which generations the rules end (a model of the rules from the
release times the lab used), which are on disk (the store directory), and whether every generation left of P, S and V is
the release it was made from (an export by the binary against Python's tarfile / gzip).

usage: verify.py ZEROS3 STORE IDS.json DATA NOW(RFC3339) [--export]   prints JSON
"""
import datetime as dt
import gzip
import io
import json
import os
import subprocess
import sys
import tarfile
import tempfile

DAY = dt.timedelta(days=1)
RULES = {"tree": (90, 2), "ci": (30, 1), "volume": (60, 0)}  # noncurrent days, newer kept (the lab's rules)


def ts(s):
    return dt.datetime.fromisoformat(s.replace("Z", "+00:00"))


def midnight(t, days):  # the midnight after t's day, and days more
    d = dt.datetime(t.year, t.month, t.day, tzinfo=dt.timezone.utc)
    return d + (days + 1) * DAY


def model(ids, rel, now):
    """{root: (ends, held)} by the rules, from the times the lab gave each generation."""
    pip = [r for r in rel if r["family"] == "pip"]
    st = [r for r in rel if r["family"] != "pip"]
    created = {
        ids["P"]: [ts(r["uploaded"]) for r in pip],
        ids["S"]: [ts(r["uploaded"]) for r in st],
        ids["B"]: [ts(pip[6]["uploaded"]) + dt.timedelta(minutes=1)] + [ts(r["uploaded"]) + dt.timedelta(hours=1) for r in pip[7:10]],
        ids["V"]: [ts(pip[0]["uploaded"]) - dt.timedelta(hours=1)] + [ts(r["uploaded"]) for r in pip],
    }
    rule = {ids["P"]: RULES["tree"], ids["B"]: RULES["tree"], ids["S"]: RULES["ci"], ids["V"]: RULES["volume"]}
    holds = {ids["S"]: {ids["Captured"]}, ids["P"]: {ids["ForkGen"]}}
    out = {}
    for root, times in created.items():
        days, newer = rule[root]
        ends, held = set(), set()
        n = len(times)
        for i in range(n - 1):  # generation i+1, replaced by i+2
            nth = n - 1 - i
            if nth <= newer or midnight(times[i + 1], days) > now:
                continue
            (held if i + 1 in holds.get(root, ()) else ends).add(i + 1)
        out[root] = (ends, held, n)
    return out


def on_disk(store, root):
    for sub, ext in (("filetrees", ".zft"), ("volumes", ".zvr")):
        d = os.path.join(store, sub, root)
        if os.path.isdir(d):
            return {int(f[:16], 16) for f in os.listdir(d) if f.endswith(ext)}
    return set()


def tar_files(path):
    """{relative path: bytes} of the regular files of an sdist, below its top directory."""
    out = {}
    with tarfile.open(path, "r:gz") as tf:
        for m in tf.getmembers():
            if m.isreg():
                out[m.name.split("/", 1)[1]] = tf.extractfile(m).read()
    return out


def tree_files(d):
    out = {}
    for base, _, files in os.walk(d):
        for f in files:
            p = os.path.join(base, f)
            with open(p, "rb") as fh:
                out[os.path.relpath(p, d)] = fh.read()
    return out


def main():
    z, store, idsf, data, now = sys.argv[1:6]
    export = "--export" in sys.argv
    ids = json.load(open(idsf))
    rel = json.load(open(os.path.join(data, "releases.json")))
    now = ts(now)
    want = model(ids, rel, now)
    res = {"roots": {}, "e1": True, "e5": True, "exports": 0, "mismatches": []}
    for root, (ends, held, n) in want.items():
        disk = on_disk(store, root)
        expect = set(range(1, n + 1)) - ends
        ok = disk == expect
        res["e1"] &= ok
        res["roots"][root] = {"generations": n, "model_ends": sorted(ends), "model_held": sorted(held), "on_disk": sorted(disk), "agree": ok}
    if export:
        gens = ids["Gens"]
        with tempfile.TemporaryDirectory() as tmp:
            for root in (ids["P"], ids["S"]):
                for g in sorted(on_disk(store, root)):
                    want_files = tar_files(os.path.join(data, gens[root][str(g)]))
                    out = os.path.join(tmp, f"{root}-{g}")
                    subprocess.run([z, "tree", "export", "-store", store, "-gen", str(g), "-out", out, root], check=True, capture_output=True)
                    got = tree_files(out)
                    res["exports"] += 1
                    if got != want_files:
                        res["e5"] = False
                        res["mismatches"].append(f"tree {root} gen {g}")
            for g in sorted(on_disk(store, ids["V"])):
                if str(g) not in gens[ids["V"]]:
                    continue  # the empty first generation
                raw = gzip.decompress(open(os.path.join(data, gens[ids["V"]][str(g)]), "rb").read())
                got = subprocess.run([z, "volume", "read", "-store", store, "-gen", str(g), "-offset", "0", "-length", str(len(raw)), ids["V"]],
                                     check=True, capture_output=True).stdout
                res["exports"] += 1
                if got != raw:
                    res["e5"] = False
                    res["mismatches"].append(f"volume gen {g}")
    print(json.dumps(res))


if __name__ == "__main__":
    main()
