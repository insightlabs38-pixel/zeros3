from pathlib import Path
import subprocess,sys
p,out=map(Path,sys.argv[1:])
stock=p.read_text()
start=stock.index('func (s *Store) maintDeadFiles(')
end=stock.index('\n// maintSelectPacks',start)
out.write_text('package main\nimport ("fmt";"io/fs";"os";"path/filepath";"strings")\n'+stock[start:end].replace('func (s *Store) maintDeadFiles(','func (s *Store) ma2278StockDeadFiles(',1))
subprocess.run([sys.executable,'ma2273/generate.py',str(p)],check=True)
s=p.read_text()
at=s.index('func (s *Store) ma2273CandidateDeadFiles(')
end=s.index('\n// maintSelectPacks',at)
candidate=s[at:end].replace('func (s *Store) ma2273CandidateDeadFiles(','func (s *Store) maintDeadFiles(',1)
p.write_text(s[:start]+candidate+s[end:])
