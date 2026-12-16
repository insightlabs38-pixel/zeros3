#!/usr/bin/env python3
"""Generate real RocksDB block tables for the SST metadata-demand audit."""
from pathlib import Path
from hashlib import sha256
import os
import sys
from rocksdict import (
    BlockBasedIndexType, BlockBasedOptions, ChecksumType, DBCompressionType,
    Options, SstFileWriter,
)

ROOT = Path(sys.argv[1])
ROOT.mkdir(parents=True, exist_ok=True)
SHAPES = (
    ("small-flat", 2048, 4096, False, False),
    ("wide-flat", 131072, 4096, False, False),
    ("wide-index", 131072, 4096, True, False),
    ("wide-paired", 131072, 4096, True, True),
    ("narrow-index", 131072, 16384, True, False),
)
for name, count, block, two, split in SHAPES:
    p = ROOT / (name + ".sst")
    if not p.exists():
        tmp = p.with_suffix(".partial")
        tmp.unlink(missing_ok=True)
        t = BlockBasedOptions()
        t.set_format_version(5)
        t.set_checksum_type(ChecksumType.crc32c())
        t.set_block_size(block)
        t.set_bloom_filter(10, False)
        t.set_index_type(BlockBasedIndexType.two_level_index_search() if two else BlockBasedIndexType.binary_search())
        t.set_metadata_block_size(4096)
        t.set_partition_filters(split)
        o = Options(raw_mode=True)
        o.set_compression_type(DBCompressionType.lz4())
        o.set_block_based_table_factory(t)
        w = SstFileWriter(o)
        w.open(os.fspath(tmp))
        for i in range(count):
            k = ("%012d/" % i).encode() + sha256(i.to_bytes(8, "big")).hexdigest()[:16].encode()
            v = (("fixed-schema/attribute/%03d/" % (i % 96)).encode() * 8 +
                 sha256(k).digest())
            w[k] = v
        w.finish()
        tmp.replace(p)
    print(name, count, block, two, split, p.stat().st_size, sha256(p.read_bytes()).hexdigest())
