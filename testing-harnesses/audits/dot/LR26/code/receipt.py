"""Extract LR26 work counters and qualification, without local host paths."""
import pathlib,re,sys
for line in pathlib.Path(sys.argv[1]).read_text().splitlines():
    m=re.search(r'\b(?:LR26OPEN|LR26META|LR26HEAP|LR26PROBE|LR26INGEST|LR26MAINT|LR26SIGNED|LR26PEAK|LR26SCAN) .*',line)
    if m: print(m[0].rstrip())
    elif line.startswith(('--- PASS:', '--- FAIL:', 'PASS', 'FAIL')): print(line)
