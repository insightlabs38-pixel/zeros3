#!/usr/bin/env python3
"""Adapt existing tests to use the same logical private-cache reset."""
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:3])
s=src.read_text()
a="remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = map[remoteReadIndexKey]*remoteReadIndex{}, nil, 0"
b="remoteReadIndexes.m = map[remoteReadIndexKey]*remoteIndexNode149{}\n\tremoteReadIndexes.oldest, remoteReadIndexes.newest, remoteReadIndexes.used = nil, nil, 0"
assert s.count(a)>0
dst.write_text(s.replace(a,b))
