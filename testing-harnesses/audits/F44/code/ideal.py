#!/usr/bin/env python3
"""F44 ideal (FROZEN comparator: lineage = tokens not shared with the request's parent prefix; trie = stricter)
 unique KV bytes (post-freeze reporting helper): tokens in the prefix trie of all request token-id lists
(exact token-prefix sharing across every request, as a radix cache would hold them) x bytes per token.
usage: ideal.py SPEC.json CAPDIR"""
import json, sys
spec, cap = json.load(open(sys.argv[1])), json.load(open(sys.argv[2] + "/meta.json"))
r0 = next(iter(cap["requests"].values()))
bpt = r0["payload_bytes"] // r0["tokens"]
trie, n, tot, lin = {}, 0, 0, 0
ids_of = {r["rid"]: r["ids"] for r in spec["requests"]}
for r in spec["requests"]:
    ids = cap["requests"][r["rid"]].get("ids_used") or r["ids"]
    par = ids_of.get(r["parent"]) or []
    k = 0
    while k < min(len(par), len(ids)) and par[k] == ids[k]:
        k += 1
    lin += len(ids) - k
    node = trie
    for t in ids:
        tot += 1
        if t not in node:
            node[t] = {}; n += 1
        node = node[t]
print(f"IDEAL\tlineage_unique={lin}\tlineage_ideal_bytes={lin*bpt}\ttokens_total={tot}\ttokens_unique={n}\tshared_fraction={1-n/tot:.3f}\tbytes_per_token={bpt}\tideal_bytes={n*bpt}\ttotal_bytes={tot*bpt}")
