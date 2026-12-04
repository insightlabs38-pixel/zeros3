#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
x="scratch = data // callback bytes below are valid for the call only"
assert s.count(x)==1
s=s.replace(x,"""// Reuse common records without holding an exceptional multi-megabyte
		// manifest throughout the remainder of the stream.
		scratch = nil
		if cap(data) <= 1<<20 {
			scratch = data
		}""")
Path(sys.argv[2]).write_text(s)
