#!/usr/bin/env python3
"""Reference-codec controls: each object is cut into independent fixed blocks
(no shared context, no dictionary) and every block is compressed alone, as a
restartable record block would be. A block is charged min(compressed, raw):
the same raw fallback the engine has. Format/frame headers are stripped where
the library allows (raw DEFLATE, raw LZMA1, zstd without checksum/size), so
the numbers are payload bytes only. Measurement controls, never runtime code.

usage: refcodecs.py CORPUS_DIR SET [BLOCK_KIB,...] > receipts.jsonl
"""
import csv, json, lzma, sys, time, zlib
from pathlib import Path
import brotli, lz4.block, zstandard

HERE = Path(__file__).resolve().parent.parent


def deflate(level):
    def f(b):
        c = zlib.compressobj(level, zlib.DEFLATED, -15, 9)
        return c.compress(b) + c.flush()
    return f


def xz(preset):
    filt = [{"id": lzma.FILTER_LZMA1, "preset": preset}]
    return lambda b: lzma.compress(b, format=lzma.FORMAT_RAW, filters=filt)


def zstd(level):
    c = zstandard.ZstdCompressor(level=level, write_checksum=False, write_content_size=False, write_dict_id=False)
    return lambda b: c.compress(b)


CODECS = {
    "deflate6": deflate(6), "deflate9": deflate(9),
    "lz4": lambda b: lz4.block.compress(b, store_size=False),
    "zstd3": zstd(3), "zstd19": zstd(19),
    "brotli5": lambda b: brotli.compress(b, quality=5, lgwin=22),
    "brotli11": lambda b: brotli.compress(b, quality=11, lgwin=22),
    "lzma6": xz(6),
}


def main():
    corpus, want = Path(sys.argv[1]), sys.argv[2]
    sizes = [int(x) << 10 for x in (sys.argv[3] if len(sys.argv) > 3 else "4,16,64").split(",")]
    with (HERE / "corpus.tsv").open() as f:
        rows = [r for r in csv.DictReader(f, delimiter="\t") if r["set"] == want]
    for r in rows:
        data = (corpus / r["object"]).read_bytes()
        for bs in sizes:
            for name, fn in CODECS.items():
                stored, t0 = 0, time.process_time()
                for i in range(0, len(data), bs):
                    blk = data[i:i + bs]
                    stored += min(len(fn(blk)), len(blk))
                cpu = time.process_time() - t0
                print(json.dumps({"object": r["object"], "category": r["category"], "set": want, "block": bs,
                                  "codec": name, "logical": len(data), "stored": stored,
                                  "encode_cpu_s": round(cpu, 3)}), flush=True)


if __name__ == "__main__":
    main()
