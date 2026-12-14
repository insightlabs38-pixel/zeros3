from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func agScan(')
b=s.index('// agOpenGroup indexes',a)
x=s[a:b]
old='func agScan(b []byte, seq uint64, from int64) (ents []agEnt, end int64, sealed bool, damaged []string) {'
assert x.count(old)==1
x=x.replace(old,'''func agScan(b []byte, seq uint64, from int64) (ents []agEnt, end int64, sealed bool, damaged []string) {
	return agScanAt(b, seq, from, 0)
}

// agScanAt scans from a relative offset in b and reports absolute group offsets.
func agScanAt(b []byte, seq uint64, from, base int64) (ents []agEnt, end int64, sealed bool, damaged []string) {''',1)
for k,v in {
 'return ents, off, false, damaged':'return ents, off+base, false, damaged',
 'seq, off, next))':'seq, off+base, next+base))',
 'return ents, off + n, true, damaged':'return ents, off + n + base, true, damaged',
 'agLoc{seq, off, n, kind}':'agLoc{seq, off+base, n, kind}',
}.items():
 assert x.count(k)>0,k
 x=x.replace(k,v)
s=s[:a]+x+s[b:]
a=s.index('func (s *Store) agTailLocked()')
b=s.index('// agLookup returns',a)
x=s[a:b]
k='''			b, err := io.ReadAll(io.NewSectionReader(g.f, 0, fi.Size()))
			if err != nil {
				return err
			}
			g.size = fi.Size()
			ents, end, sealed, dmg := agScan(b, g.seq, g.end)'''
v='''			// Read from the last validated frame end, not the previous physical
			// size, which may include a torn frame. Preserve the full path when
			// a writer truncated the file or the saved boundary cannot be used.
			base := int64(0)
			if g.end >= agHeaderLen && g.end <= fi.Size() && fi.Size() >= g.size {
				base = g.end
			}
			b, err := io.ReadAll(io.NewSectionReader(g.f, base, fi.Size()-base))
			if err != nil {
				return err
			}
			g.size = fi.Size()
			ents, end, sealed, dmg := agScanAt(b, g.seq, g.end-base, base)'''
assert x.count(k)==1
Path(sys.argv[2]).write_text(s[:a]+x.replace(k,v,1)+s[b:])
