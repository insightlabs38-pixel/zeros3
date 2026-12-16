from pathlib import Path
import sys
e,b=map(Path,sys.argv[1:]);s=e.read_text()
i=s.index('func (s *Store) ma4414PlaceClassesStock(')
j=s.index('\n}',i)+3
b.write_text('package main\nimport "log"\n'+s[i:j]+'\n')
s=s[:i]+s[j:]
s=s.replace('// The classifier\'s sole caller uses a stable unique selection roster.','''// The sole caller owns the sorted order and does not mutate a
	// returned class map. Reuse only a complete, identical quiet roster;
	// absent prior classes must still be retried.''')
e.write_text(s)
