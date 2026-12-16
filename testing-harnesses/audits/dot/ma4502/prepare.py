from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace('TestMA4490CrossFormatActualRetention','TestMA4502PhysicalTailLayout').replace('MA4490 fs','MA4502 fs')
q='if len(q) != 6'
assert s.count(q)==1
s=s.replace(q,'if len(q) != 2')
b.write_text(s)
