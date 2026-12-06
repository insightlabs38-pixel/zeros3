#!/usr/bin/env python3
"""Isolate the borrowed/cursor parser from the unmodified owning reader."""
from pathlib import Path
import sys
base=Path(sys.argv[1]).read_text()
candidate=Path(sys.argv[2]).read_text()
a=base.index("func parsePackBlocksCodec(");b=base.index("// decodeBlock decodes",a)
ordinary=base[a:b]
start=candidate.index("func parsePackBlocksCodec(")
end=candidate.index("// blockRange148 carries",start)
candidate=candidate[:start]+ordinary+candidate[end:]
a=candidate.index("func parseBlockRanges148("); b=candidate.index("// decodeBlock decodes",a)
x=candidate[a:b]
assert x.count("view bool")==1
x=x.replace("view bool, ", "",1)
x=x.replace("""	if !view {
		b.lens, b.sums, b.offs = make([]uint32, n), make([][32]byte, n), make([]int, n)
	}
""","",1)
x=x.replace("""		if !view {
			b.lens[i], b.sums[i], b.offs[i] = l, [32]byte(e[4:36]), off
		}
""","",1)
assert "!view" not in x
candidate=candidate[:a]+x+candidate[b:]
candidate=candidate.replace("e.data, int(loc.stored), loc.logical, true, &want)","e.data, int(loc.stored), loc.logical, &want)")
candidate=candidate.replace("stored, len(stored), logical, true, nil)","stored, len(stored), logical, nil)")
Path(sys.argv[3]).write_text(candidate)
