from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();q=Path(sys.argv[2]).read_text()
a=s.index('func (s *Store) writeJournalPartPages(')
b=s.index('func (s *Store) multipartPageRefs(',a)
j=q.index('func (s *Store) ma2441WriteCompare(')
c=q[j:].replace('ma2441WriteCompare(', 'writeJournalPartPages(',1)
assert c.count('writeFileDurable(')==1 and c.count('syncDir(dir)')==1
p.write_text(s[:a]+c+s[b:])
Path(sys.argv[3]).write_text('package main\nimport("bytes";"crypto/sha256";"encoding/binary";"encoding/hex";"errors";"os";"path/filepath";"slices")\n'+s[a:b].replace('writeJournalPartPages(', 'ma2446StockPages(',1))
