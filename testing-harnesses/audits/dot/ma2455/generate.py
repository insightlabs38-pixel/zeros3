from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old=Path(sys.argv[2]).read_text()
q=old[old.index('func (s *Store) ma2452StockDeepRepresentations('):]
q=q.replace('ma2452StockDeepRepresentations','ma2455StockDeepRepresentations',1)
a=s.index('func (s *Store) verifyRepresentationsDeep(')
b=s.index('{',a)+1
insert='''
	started:=time.Now()
	defer func(){ma2455Phase.Store(time.Since(started).Nanoseconds())}()
	if ma2455Old.Load(){s.ma2455StockDeepRepresentations(rr,res);return}
'''
s=s[:b]+insert+s[b:]
prefix='var ma2455Old atomic.Bool\nvar ma2455Phase atomic.Int64\n\n'
s=s[:a]+prefix+q+'\n'+s[a:]
p.write_text(s)
