from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) writeSealSegment(');b=s.index('\nfunc ',a+1)
q=s[a:b]
old='if int64(block.Len()) > 0 && int64(block.Len())+journalHeaderSize+plen+4 > sealBlockTarget {'
assert q.count(old)==1
q=q.replace(old,'''target:=lr680BlockSize.Load()
 if target==0 {target=sealBlockTarget}
 if int64(block.Len()) > 0 && int64(block.Len())+journalHeaderSize+plen+4 > target {''')
p.write_text(s[:a]+'var lr680BlockSize atomic.Int64\n\n'+q+s[b:])
