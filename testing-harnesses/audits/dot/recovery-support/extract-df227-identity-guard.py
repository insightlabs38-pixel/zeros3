from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('\nvar df45Sem =')
prefix=s[:i]
for x in ('maps','math/rand/v2','path/filepath','time'):
 line='\t"'+x+'"\n'
 assert prefix.count(line)==1
 prefix=prefix.replace(line,'')
Path(sys.argv[2]).write_text(prefix)
