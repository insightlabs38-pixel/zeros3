from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text().replace('MA690','MA698')
s=s[:s.index('func newTestPlanPack690(')]
for name in ('encoding/binary','encoding/hex','io','path/filepath','sync/atomic','syscall'):s=s.replace('\n\t"'+name+'"','')
a=s.index('\tread, counts, closePack')
b=s.index('\n\tfirst :=',a)
s=s[:a]+'''    testPlanPath698 = os.Getenv("MA698_MODE") == "candidate"
    defer func(){testPlanPath698=false}()
'''+s[b:]
s=s.replace('\n\tcounts.Store(0)','').replace(' packed_reads=%d loose_bytes=%d packed_bytes=%d exact=true',' exact=true').replace(', counts.Load(), looseBytes, packBytes','')
Path(argv[2]).write_text(s)
