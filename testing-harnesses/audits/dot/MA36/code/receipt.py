"""Retain normalized MA36 results without logging local machine paths."""
import re,pathlib,sys
for l in pathlib.Path(sys.argv[1]).read_text().splitlines():
    m=re.search(r'\b(?:MA36PERF|MA36EXACT|MA36QUAL|LR24IDENTITY) .*',l)
    if m: print(m[0].rstrip())
    elif l.startswith(('--- PASS:', '--- FAIL:', 'PASS', 'FAIL')): print(l)
