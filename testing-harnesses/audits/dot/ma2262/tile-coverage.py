#!/usr/bin/env python3
"""Offline file-aligned diagnostic. Native ReaderAt blocks have different alignment."""
from pathlib import Path
import re
import sys
root = Path(sys.argv[1])
for lane in ('sqlite_sparse', 'sqlite_dense'):
    longest = 0
    eligible = dict.fromkeys((4096, 1024, 256), 0)
    windows = 0
    inputs = sorted(root.glob(lane+'-*.db'))
    assert len(inputs) == 3, (lane, len(inputs))
    for p in inputs:
        b = p.read_bytes()
        windows += len(b) - 15
        longest = max(longest, max((len(m[0]) for m in re.finditer(b'\0{256,}', b)), default=0))
        for tile in eligible:
            zero = bytes(tile+15)
            for off in range(0, len(b)-15-tile+1, tile):
                if b[off:off+tile+15] == zero:
                    eligible[tile] += tile
    print(lane, 'maximum_zero_run', longest, 'windows', windows, 'eligible', eligible)
