from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
s=s.replace('func (s *Store) agRewrite(', 'var ma2907UseTyped atomic.Bool\n\nfunc (s *Store) agRewrite(',1)
a=s.index('func (s *Store) agRewrite('); b=s.index('// agRegroupLocked',a)
x=s[a:b]
k='\tvar reusable []byte'
assert x.count(k)==1
x=x.replace(k,k+'\n\tvar typed []agEnt',1)
k='\t\tents, _, _, dmg := agScan(b, g.seq, agHeaderLen)'
assert x.count(k)==1
x=x.replace(k,'''		var ents []agEnt
		var dmg []string
		if reuse && ma2907UseTyped.Load() {
			ents, _, _, dmg = ma2901Scan(b, g.seq, agHeaderLen, typed)
			if cap(ents) <= 1<<16 {
				typed = ents[:0]
			}
		} else {
			ents, _, _, dmg = agScan(b, g.seq, agHeaderLen)
		}''',1)
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
