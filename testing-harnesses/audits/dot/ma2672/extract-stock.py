from pathlib import Path
import sys,re
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) scanSnapshotCatalog(')
b=s.index('// decodeSnapshotCatalogEntry',a)
c=s.index('func (s *Store) snapshotPagesIntact(')
d=s.index('// hashFileInto',c)
body=s[a:b]+s[c:d]
for x in ['scanSnapshotCatalog','readSnapshotCatalogEntry','snapshotPagesIntact']:
    body=re.sub(r"\b"+x+r"\b","ma2672Stock"+x,body)
Path(sys.argv[2]).write_text('package main\nimport("encoding/hex";"os";"path/filepath";"slices";"sort";"strings")\n'+body)
