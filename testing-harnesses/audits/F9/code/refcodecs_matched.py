#!/usr/bin/env python3
"""F9 reference codecs on exactly the cuts the Go harness used (fixed64 and cdc64, read from its receipts).

Per block the receipt holds the coded length (0 = not smaller than the block, stored raw), as the Go side does.
Codecs (Python stdlib bindings to zlib and liblzma; measurement controls only, never engine runtime):
  zlib6 / zlib9      raw DEFLATE, wbits -15, memLevel 9 (DF23 refcodecs.py)
  lzma6 / lzma9e     raw LZMA1, lc3 lp0 pb2 (the LZRC format family), presets 6 and 9|EXTREME; raw LZMA1
                     streams carry an end marker (about 5 B/block) that LZRC does not need
  whole_lzma9e       the whole object as one raw LZMA2 9e stream, dictionary >= object (solid oracle)
  whole_zlib9        the whole object as one raw DEFLATE stream (32 KiB window)
usage: python3 -I refcodecs_matched.py CORPUS GO_RECEIPTS.jsonl OUT.jsonl
zstd and Brotli bindings are not installed in this session (install needs the owner's approval); their
DF23 receipts are reused where object fingerprints match."""
import json, lzma, sys, time, zlib
from pathlib import Path

corpus, go, out = Path(sys.argv[1]), Path(sys.argv[2]), Path(sys.argv[3])


def deflate(level):
    def f(b):
        c = zlib.compressobj(level, zlib.DEFLATED, -15, 9)
        return c.compress(b) + c.flush()
    return f


def lzma1(preset):
    filt = [{"id": lzma.FILTER_LZMA1, "preset": preset, "lc": 3, "lp": 0, "pb": 2}]
    return lambda b: lzma.compress(b, format=lzma.FORMAT_RAW, filters=filt)


CODECS = {"zlib6": deflate(6), "zlib9": deflate(9), "lzma6": lzma1(6), "lzma9e": lzma1(9 | lzma.PRESET_EXTREME)}

objs = [json.loads(l) for l in go.open() if '"kind": "object"' in l or '"kind":"object"' in l]
done = set()
if out.exists():
    for l in out.open():
        r = json.loads(l)
        done.add((r["object"], r["codec"], r.get("geom", "")))
with out.open("a") as w:
    for o in objs:
        name = o["object"]
        data = (corpus / name).read_bytes()
        assert len(data) == o["logical"], name
        geoms = {"fixed64": [data[i:i + (64 << 10)] for i in range(0, len(data), 64 << 10)], "cdc64": []}
        at = 0
        for n in o["cdc_chunks"]:
            ch = data[at:at + n]
            at += n
            geoms["cdc64"] += [ch[i:i + (64 << 10)] for i in range(0, len(ch), 64 << 10)]
        for cname, fn in CODECS.items():
            for g, blocks in geoms.items():
                if (name, cname, g) in done:
                    continue
                t0 = time.process_time()
                lens = []
                for b in blocks:
                    c = len(fn(b))
                    lens.append(c if c < len(b) else 0)
                cpu = time.process_time() - t0
                w.write(json.dumps({"kind": "cell", "object": name, "codec": cname, "geom": g, "block_lens": lens,
                                    "encode_cpu_s": round(cpu, 3)}) + "\n")
                w.flush()
                print(name, cname, g, round(cpu, 2), flush=True)
        for cname, fn in {"whole_lzma9e": lambda b: lzma.compress(b, format=lzma.FORMAT_RAW, filters=[
                {"id": lzma.FILTER_LZMA2, "preset": 9 | lzma.PRESET_EXTREME, "dict_size": max(1 << 20, 1 << (len(b) - 1).bit_length())}]),
                "whole_zlib9": deflate(9)}.items():
            if (name, cname, "") in done:
                continue
            t0 = time.process_time()
            n = len(fn(data))
            w.write(json.dumps({"kind": "whole", "object": name, "codec": cname, "stored": min(n, len(data)),
                                "encode_cpu_s": round(time.process_time() - t0, 3)}) + "\n")
            w.flush()
            print(name, cname, n, flush=True)
