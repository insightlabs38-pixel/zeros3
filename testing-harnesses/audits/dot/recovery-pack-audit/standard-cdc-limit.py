#!/usr/bin/env python3
"""Upper bound on record count for ordinary non-holding CDC direct pack sinks."""
from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text()
for required in ("cdcMinChunkSize    = 16 * 1024", "defaultPackTargetBytes = 64 << 20",
                 "packRecordHeaderSize = 44","packRecordHeaderSizeV2 = 16",
                 "return b.logical + int64(len(b.entries))*packRecHdr(b.v2)",
                 "if !p.hold && p.cur.LogicalBytes() >= directPackTarget {",
                 "pack.hold = opt.expected != nil"):
    assert required in s, required
target,shortest=64<<20,16<<10
for version,header in ((1,44),(2,16)):
    step=shortest+header
    bound=(target+step-1)//step
    assert (bound-1)*step < target <= bound*step
    print(f"V{version}: at most {bound} records in a size-triggered ordinary CDC direct pack")
