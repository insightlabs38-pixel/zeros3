from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func agScanInto(')
b=s.index('// agOpenGroup indexes',a)
x=s[a:b]
k='func agScanInto(b []byte, seq uint64, from int64, scratch []agEnt) (ents []agEnt, end int64, sealed bool, damaged []string) {'
assert x.count(k)==1
x=x.replace(k,k+'''
	return agScanWithOrigin(b, seq, from, 0, scratch)
}

// agScanAt is for a borrowed physical suffix, never borrowed output rows.
func agScanAt(b []byte, seq uint64, from, base int64) (ents []agEnt, end int64, sealed bool, damaged []string) {
	return agScanWithOrigin(b, seq, from, base, nil)
}

// agScanWithOrigin reads relative indices and emits absolute frame locations and damage bounds.
func agScanWithOrigin(b []byte, seq uint64, from, base int64, scratch []agEnt) (ents []agEnt, end int64, sealed bool, damaged []string) {''',1)
for k,v in {
 'return ents, off, false, damaged':'return ents, off+base, false, damaged',
 'seq, off, next))':'seq, off+base, next+base))',
 'return ents, off + n, true, damaged':'return ents, off + n + base, true, damaged',
 'agLoc{seq, off, n, kind}':'agLoc{seq, off+base, n, kind}',
}.items():
 assert k in x,k
 x=x.replace(k,v)
s=s[:a]+x+s[b:]
a=s.index('func (s *Store) agTailLocked()')
b=s.index('// agLookup returns',a)
clean=Path(sys.argv[3]).read_text()
u=clean.index('func (s *Store) agTailLocked()')
v=clean.index('// agLookup returns',u)
one=clean[u:v]
assert 'agScanAt(b, g.seq, g.end-base, base)' in one
Path(sys.argv[2]).write_text(s[:a]+one+s[b:])
