"""Retain only accounting, exactness and test status lines."""
import pathlib,re,sys
for l in pathlib.Path(sys.argv[1]).read_text().splitlines():
    m=re.search(r'\b(?:MA37PLAN|MA37EXACT|MA37PEAK|MA37EXISTING|MA37ARCHIVE|MA37CAPTURE|LR26OPEN|LR26META|LR26SIGNED|LR26PROBE) .*',l)
    if m: print(m[0].rstrip())
    elif l.startswith(('--- PASS:', '--- FAIL:', 'PASS', 'FAIL')): print(l)
