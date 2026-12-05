"""Normalize measured LR25 results without copying ephemeral host paths."""
import re,pathlib,sys
src=pathlib.Path(sys.argv[1])
for l in src.read_text().splitlines():
    m=re.search(r'\b(?:LR25IO|LR25PROD|LR25MEM|LR25GATE|LR25QUAL|LR25WORK|LR25RUNS|LR24IDENTITY) .*',l)
    if m: print(m[0].rstrip())
    elif l.startswith(('--- PASS:', '--- FAIL:', 'PASS', 'FAIL')): print(l)
