#!/usr/bin/env python3
"""F29 confirmation corpus fetcher (families frozen in FROZEN.md). Reuses fetch25.py / fetch25b.py unchanged: it
only adds their family table entries and calls their run(). usage: python3 -I fetch29.py OUT family..."""
import os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
ARGS = sys.argv[2:]
sys.argv = sys.argv[:2]
import fetch25b as B
F = B.F
F.FAM.update({
    "c-fastglob": ("files", "fast-glob", ("pick", "3.", 1, 6), 1 << 10, ""),
    "c-picomatch": ("files", "picomatch", ("pick", "2.", 1, 6), 1 << 10, ""),
    "c-oxlint": ("files", "@oxlint/linux-x64-gnu", ("pick", "0.", 4, 5), 1 << 20, ""),
})
B.FAM["c-anyhow"] = ("crate_files", "anyhow", ("1.0.", 10, 8), 1 << 10)
for n in ARGS:
    B.run(n) if n in B.FAM else F.run(n)
