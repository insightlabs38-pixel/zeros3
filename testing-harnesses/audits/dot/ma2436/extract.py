from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) ma2423StockProvenMultipart(')
b=s.index('func (s *Store) provenMultipart(',a)
Path(sys.argv[2]).write_text('package main\nimport "math"\n'+s[a:b])
p.write_text(s[:a]+s[b:])
