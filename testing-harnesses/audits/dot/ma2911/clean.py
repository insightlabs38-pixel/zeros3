from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old='func agScan(b []byte, seq uint64, from int64) (ents []agEnt, end int64, sealed bool, damaged []string) {'
assert s.count(old)==1
new='''func agScan(b []byte, seq uint64, from int64) (ents []agEnt, end int64, sealed bool, damaged []string) {
	return agScanInto(b, seq, from, nil)
}

// agScanInto may reuse typed capacity; returned rows are caller-owned until that scratch is reused.
func agScanInto(b []byte, seq uint64, from int64, scratch []agEnt) (ents []agEnt, end int64, sealed bool, damaged []string) {
	ents = scratch[:0]'''
s=s.replace(old,new,1)
a=s.index('func (s *Store) agRewrite(')
b=s.index('// agRegroupLocked',a)
x=s[a:b]
old='\tvar reusable []byte'
assert x.count(old)==1
x=x.replace(old,old+'\n\tvar scanScratch []agEnt',1)
old='\t\tents, _, _, dmg := agScan(b, g.seq, agHeaderLen)'
assert x.count(old)==1
x=x.replace(old,'''		var ents []agEnt
		var dmg []string
		if reuse {
			ents, _, _, dmg = agScanInto(b, g.seq, agHeaderLen, scanScratch)
			if cap(ents) <= 1<<16 {
				scanScratch = ents[:0]
			}
		} else {
			ents, _, _, dmg = agScan(b, g.seq, agHeaderLen)
		}''',1)
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
