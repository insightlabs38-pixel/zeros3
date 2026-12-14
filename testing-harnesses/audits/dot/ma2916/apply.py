from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func agScan(')
b=s.index('// agOpenGroup indexes',a)
x=s[a:b]
old='func agScan(b []byte, seq uint64, from int64) (ents []agEnt, end int64, sealed bool, damaged []string) {'
assert x.count(old)==1
y=x.replace(old,'func ma2916ScanWindow(b []byte, seq uint64, base int64) (ents []agEnt, end int64, sealed bool, damaged []string) {',1)
for k,v in {
 '\toff := from':'\toff := int64(0)',
 'return ents, off, false, damaged':'return ents, off+base, false, damaged',
 'seq, off, next))':'seq, off+base, next+base))',
 'return ents, off + n, true, damaged':'return ents, off + n + base, true, damaged',
 'agLoc{seq, off, n, kind}':'agLoc{seq, off+base, n, kind}',
}.items():
 assert y.count(k)>0,k
 y=y.replace(k,v)
s=s[:b]+y+s[b:]
a=s.index('func (s *Store) agTailLocked()')
b=s.index('// agLookup returns',a)
x=s[a:b]
old='''			b, err := io.ReadAll(io.NewSectionReader(g.f, 0, fi.Size()))
			if err != nil {
				return err
			}
			g.size = fi.Size()
			ents, end, sealed, dmg := agScan(b, g.seq, g.end)'''
new='''			from:=int64(0)
			if ma2916Suffix.Load() && g.end>=agHeaderLen && g.end<=fi.Size() && fi.Size()>=g.size {
				from=g.end
			}
			b, err := io.ReadAll(io.NewSectionReader(g.f, from, fi.Size()-from))
			if err != nil {
				return err
			}
			ma2916TailBytes.Add(int64(len(b)))
			g.size = fi.Size()
			var ents []agEnt
			var end int64
			var sealed bool
			var dmg []string
			if from>0 {
				ents,end,sealed,dmg=ma2916ScanWindow(b,g.seq,from)
			}else{
				ents,end,sealed,dmg=agScan(b,g.seq,g.end)
			}'''
assert x.count(old)==1
x=x.replace(old,new,1)
s=s[:a]+'var ma2916Suffix atomic.Bool\nvar ma2916TailBytes atomic.Int64\n\n'+x+s[b:]
Path(sys.argv[2]).write_text(s)
