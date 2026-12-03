#!/usr/bin/env python3
"""F9 part A table from the Go and Python matched receipts (+ DF23 zstd/Brotli receipts where fingerprints match).
usage: python3 -I table_a.py codec_go.jsonl codec_ref.jsonl DF23_DIR OUT.tsv OUT.json
Charging rules, applied identically to every codec:
  min      per block min(coded, raw); no table (DF23 refcodecs rule)
  record   cdc64 only: per CDC record, 36 B header + 36 B per block + blocks (raw when not smaller); the record is
           stored raw unless that total is <= len - max(1, len/16) (engine codec-6 rule, encodeNative)
  pick     record rule, but per record the smaller of {record(LZRC), record(DEFLATE-6 64 KiB blocks)} (approximates the
           engine's DEFLATE-wins fallback; the engine codes the record as one DEFLATE stream, not 64 KiB blocks)"""
import json, sys
from collections import defaultdict
go, ref, df23, out_tsv, out_json = sys.argv[1:6]
objs, cells, whole = {}, {}, {}
for p in (go, ref):
    for l in open(p):
        r = json.loads(l)
        if r["kind"] == "object":
            objs[r["object"]] = r
        elif r["kind"] == "cell":
            cells[(r["object"], r["codec"], r["geom"])] = r
        elif r["kind"] == "whole":
            whole[(r["object"], r["codec"])] = r
d23 = defaultdict(dict)
for f in ("refcodecs-confirm.jsonl", "refcodecs-dev.jsonl"):
    for l in open(f"{df23}/raw/{f}"):
        r = json.loads(l)
        if r["block"] == 65536:
            d23[r["object"]][r["codec"]] = r["stored"]

def blocks_of(o, g):
    data_lens = []
    L = objs[o]["logical"]
    if g == "fixed64":
        return [min(65536, L - i) for i in range(0, L, 65536)]
    for n in objs[o]["cdc_chunks"]:
        data_lens += [min(65536, n - i) for i in range(0, n, 65536)]
    return data_lens

def minrule(o, c, g):
    k = (o, c, g)
    if k not in cells: return None
    return sum(b if b else raw for b, raw in zip(cells[k]["block_lens"], blocks_of(o, g)))

def recrule(o, c, pick=None):
    k = (o, c, "cdc64")
    if k not in cells: return None
    bl, raws = cells[k]["block_lens"], blocks_of(o, "cdc64")
    alt = cells.get((o, pick, "cdc64"), {}).get("block_lens") if pick else None
    tot, i = 0, 0
    for n, kb in zip(objs[o]["cdc_chunks"], objs[o]["cdc_record_blocks"]):
        seg = [b if b else r for b, r in zip(bl[i:i + kb], raws[i:i + kb])]
        native = 36 + 36 * kb + sum(seg)
        lim = n - max(1, n // 16)
        best = native if native <= lim else n
        if alt is not None:
            a = sum(b if b else r for b, r in zip(alt[i:i + kb], raws[i:i + kb]))
            if a <= lim: best = min(best, a)
        tot += best
        i += kb
    return tot

codecs = ["deflate6", "zlib6", "zlib9", "lzrc", "lzrc-d64n128", "lzrc-d256n273", "lzma6", "lzma9e"]
order = [o for o in ["loghub-apache-2k.log", "loghub-linux-2k.log", "caniuse-1.0.30001800.json", "sqlite3-3450000.c",
                     "zlib-1.3.1.tar", "yq-4.44.1", "rg-14.1.0", "northwind.db", "bert-tiny.bin", "ripgrep-14.1.0.tar.gz",
                     "random-4m.bin"] if o in objs]
rows, res = [], {}
for o in order:
    L = objs[o]["logical"]
    r = {"object": o, "logical": L, "cdc_records": len(objs[o]["cdc_chunks"]),
         "cdc_blocks": sum(objs[o]["cdc_record_blocks"]), "fixed_blocks": len(blocks_of(o, "fixed64"))}
    for c in codecs:
        r[f"{c}.fixed.min"] = minrule(o, c, "fixed64")
        r[f"{c}.cdc.min"] = minrule(o, c, "cdc64")
        r[f"{c}.cdc.record"] = recrule(o, c)
        k = (o, c, "fixed64")
        if k in cells:
            r[f"{c}.enc_s"] = cells[k].get("encode_s", cells[k].get("encode_cpu_s"))
            if "decode_s" in cells[k]: r[f"{c}.dec_s"] = cells[k]["decode_s"]
    r["lzrc.cdc.record+deflate"] = recrule(o, "lzrc", pick="deflate6")
    for c in ("lzrc-whole", "whole_lzma9e", "whole_zlib9"):
        r[c] = whole.get((o, c), {}).get("stored")
    r["lzrc-whole.enc_s"] = whole.get((o, "lzrc-whole"), {}).get("encode_s")
    for c in ("zstd19", "brotli11", "lzma6", "deflate6"):
        r[f"df23.{c}"] = d23.get(o, {}).get(c)
    # per-block selector oracle, fixed64: best of LZRC and lzma9e and deflate6 for every block
    bl = [cells.get((o, c, "fixed64"), {}).get("block_lens") for c in ("lzrc", "lzma9e", "deflate6", "lzrc-d256n273")]
    raws = blocks_of(o, "fixed64")
    if all(x is not None for x in bl):
        r["oracle_block_best"] = sum(min([(x[i] or raws[i]) for x in bl] + [raws[i]]) for i in range(len(raws)))
    res[o] = r
cols = ["object", "logical", "deflate6.fixed.min", "zlib6.fixed.min", "zlib9.fixed.min", "lzrc.fixed.min",
        "lzrc-d64n128.fixed.min", "lzrc-d256n273.fixed.min", "lzma6.fixed.min", "lzma9e.fixed.min", "df23.zstd19",
        "df23.brotli11", "oracle_block_best", "deflate6.cdc.record", "lzrc.cdc.record", "lzrc.cdc.record+deflate",
        "lzma9e.cdc.record", "lzrc-whole", "whole_lzma9e", "whole_zlib9"]
tot = defaultdict(int)
with open(out_tsv, "w") as w:
    w.write("\t".join(cols) + "\n")
    for o in order:
        w.write("\t".join(str(res[o].get(c, "")) for c in cols) + "\n")
        for c in cols[1:]:
            v = res[o].get(c)
            if isinstance(v, int): tot[c] += v
            else: tot[c + ".missing"] += 1
    w.write("\t".join(["TOTAL"] + [str(tot[c]) + ("*" if tot.get(c + ".missing") else "") for c in cols[1:]]) + "\n")
json.dump(res, open(out_json, "w"), indent=1)
print(open(out_tsv).read())
