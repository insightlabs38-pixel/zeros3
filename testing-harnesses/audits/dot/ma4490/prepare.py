from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text().replace('MA4450','MA4490')
s=s.replace('TestMA4490ParquetActualRetention','TestMA4490CrossFormatActualRetention')
a='s, e = OpenStore(dir)\n\t\t\t\tok4450(t, e)'
assert s.count(a)==1
s=s.replace(a,a+'\n\t\t\t\ts.setRepMode(repModeOff)')
q.write_text(s)
