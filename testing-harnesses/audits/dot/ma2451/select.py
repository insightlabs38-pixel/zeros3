from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) buildSnapshotPages(')
b=s.index('func (s *Store) decodeStoredSnapshot(',a)
q=Path(sys.argv[2]).read_text()
j=q.index('func (s *Store) ma2449BuildSnapshotPages(')
p.write_text(s[:a]+q[j:].replace('ma2449BuildSnapshotPages(', 'buildSnapshotPages(',1)+s[b:])
inner=s[a:b].replace('buildSnapshotPages(', 'ma2451StockSnapshotPages(',1)
header='package main\nimport ("bytes";"crypto/sha256";"encoding/hex";"fmt";"os";"path/filepath";"strings";"unicode/utf8")\n'
Path(sys.argv[3]).write_text(header+inner)
