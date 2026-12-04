#!/usr/bin/env python3
"""F19 exploratory arm: scope lists for the deferred pass. Families are DF27 optScopeOf prefixes (key up to its last
'/'). A family is settled-unrelated when it had at least one content-changing overwrite and the arrival gate scored
every one below GATE (resemblance from a cdc lane's PUT receipts, whole-store or per-family "group:cdc"). Writes DIR/all.txt (every family in the trace)
and DIR/excl.txt (all minus settled) and prints the settled families.
usage: python3 -I excl_scopes.py TRACE.tsv RECEIPTS.jsonl DIR [GATE]"""
import json, sys
tr, rc, d = sys.argv[1:4]; gate = float(sys.argv[4]) if len(sys.argv) > 4 else 0.05
fam = lambda k: k[:k.rfind("/") + 1]
hdr, *rows = [l.rstrip("\n").split("\t") for l in open(tr)]
fams = sorted({fam(r[hdr.index("key")]) for r in rows})
res = {}
for l in open(rc):
    r = json.loads(l)
    if r.get("kind") == "F19_PUT" and r.get("lane", "").split(":")[-1] == "cdc" and "resemblance" in r:
        res.setdefault(fam(r["key"]), []).append(r["resemblance"])
settled = sorted(f for f, v in res.items() if v and max(v) < gate)
open(f"{d}/all.txt", "w").write("".join(f + "\n" for f in fams))
open(f"{d}/excl.txt", "w").write("".join(f + "\n" for f in fams if f not in settled))
print(len(fams), "families;", "settled:", {f: (len(res[f]), round(max(res[f]), 3)) for f in settled})
print("not settled:", {f: (len(v), round(min(v), 3)) for f, v in res.items() if f not in settled})
