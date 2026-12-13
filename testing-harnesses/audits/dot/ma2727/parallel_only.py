from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) runWhole(')
b=s.index('\n}\n',a)+3
f=s[a:b]
gate='noReuse := len(p.reads) == len(p.seqR)'
assert f.count(gate)==1
f=f.replace(gate,'noReuse := workers > 1 && len(p.reads) == len(p.seqR)')
i=f.index('\n\t\tif noReuse {')
j=f.index('\n\t\tnext := int32(0)',i)
assert 'fire(r)' in f[i:j] and 'return' in f[i:j]
f=f[:i]+f[j:]
f=f.replace('// A serial caller needs no table; a parallel reader only needs slots\n\t// for the bounded claimed-but-not-consumed window.', '''// Only switch to the bounded window with parallel readers. Preserve
	// the incumbent serial execution path.''')
Path(sys.argv[2]).write_text(s[:a]+f+s[b:])
